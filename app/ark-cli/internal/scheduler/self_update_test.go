package scheduler

// Tests: the self-update check hands a newer same-major image over to a recreate container, and waits while a
// schedule runs.

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ark-cli/internal/core"
	"ark-cli/internal/testutil"

	"pkg/ark"
	"pkg/ark/arktest"
	"pkg/ark/cliupdate"
	"pkg/ark/schedule"
	"pkg/ark/update"
)

// selfUpdateFakes returns a compose project whose scheduler runs major 1's published image and an engine whose
// pull of it yields release 1.0.1. Each one-off launch is appended to launched and then calls stop.
func selfUpdateFakes(launched *[]string, stop func()) (*arktest.MockCompose, *arktest.MockEngine) {
	project := testutil.FakeProject(testutil.EmptyServices("asa1", ark.SchedulerService))
	service := project.Project.Services[ark.SchedulerService]
	service.Image = "ghcr.io/bryanwieg/ark-cli:1"
	project.Project.Services[ark.SchedulerService] = service
	compose := arktest.NewMemoryCompose(project)
	compose.RunOneOffDetachedFn = func(_ context.Context, _, service, _ string, command []string, _ ark.RunOptions) error {
		*launched = append(*launched, service+": "+strings.Join(command, " "))
		stop()
		return nil
	}
	engine := &arktest.MockEngine{
		PullImageFn: func(context.Context, string) error { return nil },
		ImageLabelsFn: func(context.Context, string) (map[string]string, error) {
			return map[string]string{update.LabelOCIImageVersion: "1.0.1"}, nil
		},
	}
	return compose, engine
}

// autoUpdateProject returns the compose file path of a project whose saved setting turns auto-update on.
func autoUpdateProject(t *testing.T) string {
	t.Helper()
	composeFile := filepath.Join(t.TempDir(), "docker-compose.yaml")
	if err := cliupdate.SaveAutoUpdate(update.StateDir(composeFile), true); err != nil {
		t.Fatal(err)
	}
	return composeFile
}

func TestRunSchedulerHandsNewerReleaseToRecreateContainer(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var launched []string
	testutil.CaptureStdout(t, func() {
		withSchedulerDeps(t, ctx, schedule.New(filepath.Dir(autoUpdateProject(t)), nil), nil, func() {
			d := core.CurrentAppDeps()
			d.Version = "1.0.0"
			d.ComposeService, d.Engine = selfUpdateFakes(&launched, cancel)
			if err := RunRunScheduler(d, nil); err != nil {
				t.Fatalf("RunRunScheduler: %v", err)
			}
		})
	})
	if want := []string{"ark-scheduler: run scheduler --recreate"}; !slices.Equal(launched, want) {
		t.Fatalf("launched = %q, want %q", launched, want)
	}
}

func TestSelfUpdateWaitsWhileScheduleRuns(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var launched []string
	compose, engine := selfUpdateFakes(&launched, cancel)
	svc := schedule.New(t.TempDir(), nil)
	s := schedule.BackupSchedule{Name: "nightly", Type: "backup", Instance: "asa1", Enabled: true, Cron: "0 3 * * *"}
	file := schedule.ScheduleFile{Schedules: []schedule.BackupSchedule{s}}
	if err := svc.SaveScheduleFile(ctx, compose, os.DevNull, file); err != nil {
		t.Fatal(err)
	}
	// Left "running" with its lock free, so the catch-up runs it.
	svc.WriteRunState(schedule.RunState{Name: s.Name, LastStartedAt: "2026-11-21T03:00:00Z", LastStatus: "running"})
	started, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	runner := schedule.Runner{Service: svc, Compose: compose, ComposeFile: os.DevNull, Logf: t.Logf,
		RunOne: func(context.Context, schedule.BackupSchedule) error {
			close(started)
			<-release
			return nil
		}}
	go func() { defer close(done); runner.CatchUp(ctx, time.Now()) }()
	<-started
	u := &selfUpdater{d: &core.AppDeps{ComposeService: compose, Engine: engine}, composeFile: autoUpdateProject(t), whenIdle: runner.WhenIdle, resubscribe: func() {}}
	testutil.CaptureStdout(t, func() { u.check(ctx, ark.Version{Major: 1}) })
	if len(launched) != 0 {
		t.Fatalf("launched = %q during a schedule run", launched)
	}
	if got := u.last.Load().Result; got != "waiting" {
		t.Fatalf("result = %q, want waiting", got)
	}
	close(release)
	<-done
}
