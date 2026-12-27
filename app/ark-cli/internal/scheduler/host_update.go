package scheduler

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"ark-cli/internal/core"

	"pkg/ark"
	"pkg/ark/filelock"
	"pkg/ark/schedule"
)

// UpdateToNewestImage moves a scheduler on the published image of ark-cli's major to the newest one. While a
// schedule runs it leaves the container in place, says so and returns nil.
func UpdateToNewestImage(d *core.AppDeps, composeFile string) error {
	version, err := ark.ParseVersion(d.Version)
	if err != nil {
		return nil // no scheduler image is published for a dev build
	}
	if _, err := os.Stat(composeFile); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	project, err := d.ComposeService.LoadProject(d.Context(), composeFile)
	if err != nil {
		return fmt.Errorf("Error: could not load the project: %w", err)
	}
	if project.Project.Services[ark.SchedulerService].Image != schedule.ImageRef(version) {
		return nil
	}
	if _, err := pullSchedulerImage(d); err != nil {
		return err
	}
	release, err := lockSchedules(d, composeFile)
	if errors.Is(err, filelock.ErrHeld) {
		core.Infoln("A schedule is running, so the scheduler was not recreated. Run 'ark-cli update cli' again when it has finished.")
		return nil
	}
	if err != nil {
		return err
	}
	defer release()
	return recreateScheduler(d, composeFile)
}

// lockSchedules takes every schedule lock of the project, or none when it fails.
func lockSchedules(d *core.AppDeps, composeFile string) (release func(), err error) {
	service := d.ScheduleService.ForComposeFile(composeFile)
	names, err := lockNames(d, service, composeFile)
	if err != nil {
		return nil, err
	}
	var releases []func()
	releaseAll := func() {
		for _, release := range releases {
			release()
		}
	}
	for _, name := range names {
		release, err := service.AcquireLock(name)
		if err != nil {
			releaseAll()
			return nil, fmt.Errorf("Error: could not lock schedule %s: %w", name, err)
		}
		releases = append(releases, release)
	}
	return releaseAll, nil
}

// lockNames includes the schedules that have only a lock file: one removed from the compose file may still run.
// Each name is listed once, because a second lock on the same file counts as held.
func lockNames(d *core.AppDeps, service *schedule.Service, composeFile string) ([]string, error) {
	file, err := service.LoadScheduleFile(d.Context(), d.ComposeService, composeFile)
	if err != nil {
		return nil, fmt.Errorf("Error: could not load the schedules: %w", err)
	}
	entries, err := os.ReadDir(filepath.Dir(service.LockPath("")))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("Error: could not list the schedule locks: %w", err)
	}
	var names []string
	for _, s := range file.Schedules {
		names = append(names, s.Name)
	}
	for _, entry := range entries {
		base, isLock := strings.CutSuffix(entry.Name(), ".lock")
		name, isSchedule := strings.CutPrefix(base, "schedule-")
		if isLock && isSchedule {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}
