package scheduler

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"ark-cli/internal/compose"
	"ark-cli/internal/core"

	"pkg/ark"
	"pkg/ark/cliupdate"
	"pkg/ark/lifecycle"
	"pkg/ark/runtime"
	"pkg/ark/schedule"
	"pkg/ark/update"
)

// RunEnableScheduler writes the ark-scheduler service into the compose file (replacing an existing one) and
// starts it, on the image --image names or else the published one of this ark-cli's major.
func RunEnableScheduler(d *core.AppDeps, args []string) error {
	fs := core.NewCommandFlagSet("enable scheduler", []string{"enable scheduler [--health-port <port>] [--image <ref>] [--auto-update=<true|false>]"}, "Add, refresh and start the ark-scheduler service on the published image of this ark-cli's major, or on the one --image names.")
	composeFileFlag := fs.String("compose-file", "", "Path to docker-compose.yaml (default: ./docker-compose.yaml or COMPOSE_FILE).")
	healthPort := fs.Int("health-port", HealthContainerPort, "Host port publishing the health endpoint (0 = not published; default: the current one, else 8099).")
	fs.String("image", "", "Scheduler image to run, not kept for later runs (default: pull "+schedule.ImageRepo+":<major of this ark-cli>; a dev build needs --image).")
	fs.Bool("auto-update", false, "Save whether ark-cli and the scheduler update themselves (default: leave the project's saved setting as it is).")
	if err := core.ParseNoPositionalArgs(fs, args); err != nil {
		return err
	}
	if *healthPort < 0 || *healthPort > 65535 {
		return errors.New("Error: --health-port must be between 0 and 65535")
	}
	composeFile := compose.ResolveComposeFile(*composeFileFlag)
	composeDir, err := schedulerComposeDir(composeFile)
	if err != nil {
		return err
	}
	ref, err := schedulerImage(d, fs)
	if err != nil {
		return err
	}
	project, err := d.RuntimeHelper.LoadComposeProject(composeFile)
	if err != nil {
		return err
	}
	settings, err := DetectServiceSettings(d, composeFile, project)
	if err != nil {
		return err
	}
	settings.Image = ref
	settings.HealthPort = chosenHealthPort(fs, project, *healthPort)
	if err := writeSchedulerService(d, project, settings); err != nil {
		return err
	}
	if err := saveGivenAutoUpdate(fs, composeFile); err != nil {
		return err
	}
	return startScheduler(d, composeFile, composeDir, ref, settings.HealthPort)
}

// chosenHealthPort returns port, or the current scheduler's when --health-port was not given.
func chosenHealthPort(fs *flag.FlagSet, project *ark.ComposeProject, port int) int {
	if flagGiven(fs, "health-port") || !project.HasScheduler() {
		return port
	}
	return publishedHealthPort(project)
}

func saveGivenAutoUpdate(fs *flag.FlagSet, composeFile string) error {
	if !flagGiven(fs, "auto-update") {
		return nil
	}
	enabled := fs.Lookup("auto-update").Value.String() == "true"
	if err := cliupdate.SaveAutoUpdate(update.StateDir(composeFile), enabled); err != nil {
		return fmt.Errorf("Error: could not save the auto-update setting: %w", err)
	}
	return nil
}

// RunDisableScheduler stops and removes the ark-scheduler service and its block in the compose file.
func RunDisableScheduler(d *core.AppDeps, args []string) error {
	fs := core.NewCommandFlagSet("disable scheduler", []string{"disable scheduler"}, "Stop and remove the ark-scheduler service (its images stay).")
	composeFileFlag := fs.String("compose-file", "", "Path to docker-compose.yaml (default: ./docker-compose.yaml or COMPOSE_FILE).")
	if err := core.ParseNoPositionalArgs(fs, args); err != nil {
		return err
	}
	composeFile := compose.ResolveComposeFile(*composeFileFlag)
	if err := compose.RequireComposeFile(composeFile); err != nil {
		return err
	}
	project, err := d.RuntimeHelper.LoadComposeProject(composeFile)
	if err != nil {
		return err
	}
	if !project.HasScheduler() {
		core.Infoln("Scheduler is not enabled")
		return nil
	}
	// Timeout -1 = the service's stop_grace_period, so a running backup can finish.
	if err := d.Lifecycle.Down(d.Context(), lifecycle.DownRequest{ComposeFile: composeFile, Service: ark.SchedulerService, Timeout: -1}); err != nil {
		return err
	}
	text, err := os.ReadFile(composeFile)
	if err != nil {
		return err
	}
	without, _ := runtime.RemoveServiceBlock(string(text), ark.SchedulerService)
	if err := replaceComposeChecked(d, composeFile, without, false); err != nil {
		return err
	}
	core.Infoln("Scheduler removed")
	return nil
}

// schedulerComposeDir returns the absolute compose dir, failing when the compose file is missing or a symlink to a
// file outside it (the scheduler mounts only the compose dir).
func schedulerComposeDir(composeFile string) (string, error) {
	if err := compose.RequireComposeFile(composeFile); err != nil {
		return "", err
	}
	abs, err := filepath.Abs(composeFile)
	if err != nil {
		return "", err
	}
	composeDir := filepath.Dir(abs)
	if target, err := filepath.EvalSymlinks(abs); err == nil {
		realDir, dirErr := filepath.EvalSymlinks(composeDir)
		if dirErr == nil && filepath.Dir(target) != realDir {
			return "", fmt.Errorf("Error: %s links to %s, outside %s; the scheduler mounts only the compose dir. Move the file into %s",
				composeFile, target, composeDir, composeDir)
		}
	}
	return composeDir, nil
}

func schedulerImage(d *core.AppDeps, fs *flag.FlagSet) (string, error) {
	if !flagGiven(fs, "image") {
		return pullSchedulerImage(d)
	}
	prebuilt := fs.Lookup("image").Value.String()
	if prebuilt == "" {
		return "", errors.New("Error: --image must not be empty")
	}
	return prebuilt, nil
}

func pullSchedulerImage(d *core.AppDeps) (string, error) {
	version, err := ark.ParseVersion(d.Version)
	if err != nil {
		return "", fmt.Errorf("Error: no scheduler image is published for ark-cli version %q; name one with --image", d.Version)
	}
	ref := schedule.ImageRef(version)
	core.Infof("Pulling scheduler image %s\n", ref)
	if err := d.Engine.PullImage(d.Context(), ref); err != nil {
		return "", fmt.Errorf("Error: could not pull the scheduler image: %w", err)
	}
	return ref, nil
}

func flagGiven(fs *flag.FlagSet, name string) bool {
	given := false
	fs.Visit(func(f *flag.Flag) { given = given || f.Name == name })
	return given
}

// publishedHealthPort returns the host port the current scheduler publishes for the health endpoint, or 0.
func publishedHealthPort(project *ark.ComposeProject) int {
	for _, p := range project.Project.Services[ark.SchedulerService].Ports {
		if p.Target == HealthContainerPort {
			if port, err := strconv.Atoi(p.Published); err == nil {
				return port
			}
		}
	}
	return 0
}

// writeSchedulerService replaces any ark-scheduler block in s.ComposeFile with the rendered one and, on Docker,
// adds the log cap to the project's instances that have no logging, in the same checked write.
func writeSchedulerService(d *core.AppDeps, project *ark.ComposeProject, s ServiceSettings) error {
	block, err := runtime.ExtractServiceBlock(RenderService(s))
	if err != nil {
		return err
	}
	text, err := os.ReadFile(s.ComposeFile)
	if err != nil {
		return err
	}
	without, _ := runtime.RemoveServiceBlock(string(text), ark.SchedulerService)
	capped := without
	if s.Runtime == string(runtime.RuntimeDocker) {
		capped = runtime.EnsureServiceLogging(without, uncappedInstances(project), compose.LoggingCap)
	}
	return replaceComposeChecked(d, s.ComposeFile, runtime.InsertService(capped, block), true)
}

// uncappedInstances returns the instances whose loaded service has no logging; the loaded project resolves
// logging a service gets through a merge key or extends, which its own text does not show.
func uncappedInstances(project *ark.ComposeProject) []string {
	var names []string
	for _, name := range project.ServiceNames() {
		if project.Project.Services[name].Logging == nil {
			names = append(names, name)
		}
	}
	return names
}

// replaceComposeChecked writes text over composeFile only when it loads and has (or lacks) the scheduler as
// wanted, and leaves the file unchanged otherwise.
func replaceComposeChecked(d *core.AppDeps, composeFile, text string, wantScheduler bool) error {
	err := compose.WriteComposeText(d, composeFile, text, func(project *ark.ComposeProject) error {
		if project.HasScheduler() != wantScheduler {
			return fmt.Errorf("scheduler service present = %v after the edit", !wantScheduler)
		}
		return nil
	})
	if err == nil {
		return nil
	}
	if wantScheduler {
		return fmt.Errorf("Error: the scheduler service did not load, %s left unchanged: %w", composeFile, err)
	}
	return fmt.Errorf("Error: %s did not load without the scheduler service, left unchanged: %w", composeFile, err)
}

// startScheduler creates the dirs the scratch image cannot, ups the service, then removes old images and
// ark-cli's old crontab block (both only warn on failure).
func startScheduler(d *core.AppDeps, composeFile, composeDir, ref string, healthPort int) error {
	for _, dir := range []string{".ark-manage", ".ark-tmp"} {
		if err := os.MkdirAll(filepath.Join(composeDir, dir), 0o755); err != nil {
			return err
		}
	}
	if err := d.ComposeService.Up(d.Context(), composeFile, []string{ark.SchedulerService}, ark.UpOptions{Detach: true}); err != nil {
		return err
	}
	core.Infof("Scheduler running (service %s)\n", ark.SchedulerService)
	if healthPort > 0 {
		hostname, _ := os.Hostname()
		core.Infof("Health endpoint: http://%s:%d/health\n", hostname, healthPort)
	}
	keep := ref
	if ref == schedule.LegacyImageRepo {
		keep += ":latest" // RemoveOldImages compares full repo:tag refs
	}
	if _, err := schedule.RemoveOldImages(d.Context(), d.Engine, keep); err != nil {
		core.Warnf("Warning: could not remove old scheduler images: %v\n", err)
	}
	if err := RemoveManagedCrontab(d); err != nil {
		core.Warnf("Warning: could not remove ark-cli schedules from your crontab: %v\n", err)
	}
	if _, err := os.Stat(filepath.Join(composeDir, ".ark-manage", "schedules.yaml")); err == nil {
		core.Warnf("Warning: .ark-manage/schedules.yaml is no longer read; schedules live in docker-compose.yaml under x-ark-schedules. Recreate them with 'ark-cli create schedule' and delete the file.\n")
	}
	return nil
}
