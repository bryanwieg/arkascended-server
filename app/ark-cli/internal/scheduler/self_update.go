package scheduler

import (
	"context"
	"crypto/rand"
	"fmt"
	"sync/atomic"
	"time"

	"ark-cli/internal/core"

	"pkg/ark"
	"pkg/ark/cliupdate"
	"pkg/ark/health"
	"pkg/ark/schedule"
	"pkg/ark/update"
)

var (
	selfUpdateInterval = time.Hour
	// handoffTimeout is how long a launched helper may take to stop this scheduler before schedules go on.
	handoffTimeout = 5 * time.Minute
)

// selfUpdater replaces the scheduler when its major's published image has another version than its own.
type selfUpdater struct {
	d           *core.AppDeps
	composeFile string
	whenIdle    func(fn func()) bool // schedule.Runner.WhenIdle
	resubscribe func()               // from notifyStop
	last        atomic.Pointer[health.SelfUpdate]
}

func (u *selfUpdater) run(ctx context.Context) {
	own, err := ark.ParseVersion(u.d.Version)
	if err != nil {
		return
	}
	ticker := time.NewTicker(selfUpdateInterval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		u.check(ctx, own)
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
}

func (u *selfUpdater) check(ctx context.Context, own ark.Version) {
	autoUpdate, err := cliupdate.LoadAutoUpdate(update.StateDir(u.composeFile))
	if err != nil {
		core.Warnf("Warning: auto-update is off: %v\n", err)
	}
	if !autoUpdate {
		u.last.Store(nil)
		return
	}
	pulled := health.SelfUpdate{Image: schedule.ImageRef(own)}
	project, err := u.d.ComposeService.LoadProject(ctx, u.composeFile)
	if err != nil {
		u.record(pulled, health.CheckFail, fmt.Sprintf("could not load %s: %v", u.composeFile, err))
		return
	}
	if project.Project.Services[ark.SchedulerService].Image != pulled.Image {
		u.last.Store(nil)
		return
	}
	version, err := u.pullVersion(ctx, pulled.Image)
	if err != nil {
		u.record(pulled, health.CheckFail, err.Error())
		return
	}
	pulled.Version = version.String()
	switch {
	case version == own:
		u.record(pulled, "current", "")
	case version.Major != own.Major:
		u.record(pulled, health.CheckFail, fmt.Sprintf("the image's version %s is not of major %d", version, own.Major))
	case !u.whenIdle(func() { u.handOff(ctx, pulled) }):
		u.record(pulled, "waiting", "a schedule is running")
	}
}

func (u *selfUpdater) pullVersion(ctx context.Context, ref string) (ark.Version, error) {
	if err := u.d.Engine.PullImage(ctx, ref); err != nil {
		return ark.Version{}, err
	}
	labels, err := u.d.Engine.ImageLabels(ctx, ref)
	if err != nil {
		return ark.Version{}, fmt.Errorf("could not read the image's labels: %w", err)
	}
	version, err := ark.ParseVersion(labels[update.LabelOCIImageVersion])
	if err != nil {
		return ark.Version{}, fmt.Errorf("image label %s: %w", update.LabelOCIImageVersion, err)
	}
	return version, nil
}

// handOff starts a one-off that recreates the scheduler service on the pulled image, then waits to be stopped by it.
func (u *selfUpdater) handOff(ctx context.Context, pulled health.SelfUpdate) {
	core.Infof("Self-update: recreating the scheduler on %s (version %s)\n", pulled.Image, pulled.Version)
	u.record(pulled, "updating", "")
	err := u.d.ComposeService.RunOneOffDetached(ctx, u.composeFile, ark.SchedulerService, ark.SchedulerService+"-recreate-"+rand.Text(),
		[]string{"run", "scheduler", "--recreate"}, ark.RunOptions{Remove: true, NoDeps: true})
	u.resubscribe()
	if err != nil {
		u.record(pulled, health.CheckFail, fmt.Sprintf("could not start the update container: %v", err))
		return
	}
	select {
	case <-ctx.Done():
	case <-time.After(handoffTimeout):
		u.record(pulled, health.CheckFail, fmt.Sprintf("the update container did not stop this scheduler within %s", handoffTimeout))
	}
}

// record publishes a new value each time: the health monitor's reports share the ones it was given.
func (u *selfUpdater) record(pulled health.SelfUpdate, result, detail string) {
	u.last.Store(&health.SelfUpdate{Time: time.Now(), Result: result, Image: pulled.Image, Version: pulled.Version, Detail: detail})
}

// recreateScheduler brings the scheduler service up on the image its tag now names.
func recreateScheduler(d *core.AppDeps, composeFile string) error {
	// The scheduler that launched this container forwards its stop signals here until the launch returns, and a
	// recreate stopped halfway would leave no scheduler running.
	ctx := context.WithoutCancel(d.Context())
	if err := d.ComposeService.Up(ctx, composeFile, []string{ark.SchedulerService}, ark.UpOptions{Detach: true}); err != nil {
		return fmt.Errorf("Error: could not recreate the scheduler: %w", err)
	}
	return nil
}
