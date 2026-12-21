package compose

// Tests: instance lifecycle ops: restart stop-then-start sequencing, saveworld exec, logs command argument building

import (
	"ark-cli/internal/core"
	"context"
	"io"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"pkg/ark"
	"pkg/ark/arktest"
	"pkg/ark/backup"
	"pkg/ark/logcapture"

	"github.com/compose-spec/compose-go/v2/types"
)

// Restart runs stop then start inside one span of the instance lock.
func TestRunRestartCallsStopThenStart(t *testing.T) {
	type call struct {
		name   string
		stop   *stopCommandRequest
		start  *startCommandRequest
		locked bool
	}
	backupRoot := t.TempDir()
	t.Setenv("ARK_BACKUP_DIR", backupRoot)
	locked := func() bool {
		held, err := backup.InstanceLockHeld(backup.InstanceLockDir(backupRoot, "asa1"), "asa1")
		return err == nil && held
	}
	calls := []call{}
	withPatchedAppDeps(t, func(d *core.AppDeps) {
		d.ComposeService = &arktest.MockCompose{
			LoadProjectFn: func(context.Context, string) (*ark.ComposeProject, error) {
				return fakeProject(emptyServices("asa1")), nil
			},
		}
		d.RestartStopInstance = func(req stopCommandRequest) error {
			copyReq := req
			calls = append(calls, call{name: "stop", stop: &copyReq, locked: locked()})
			return nil
		}
		d.RestartStartInstance = func(req startCommandRequest) error {
			copyReq := req
			calls = append(calls, call{name: "start", start: &copyReq, locked: locked()})
			return nil
		}
	}, func() {
		if err := RunRestart(core.CurrentAppDeps(), []string{"--instance", "asa1", "--timeout", "1m"}); err != nil {
			t.Fatalf("runRestart: %v", err)
		}
	})

	expected := []call{
		{name: "stop", stop: &stopCommandRequest{Instance: "asa1", Timeout: time.Minute}, locked: true},
		{name: "start", start: &startCommandRequest{Instance: "asa1", WaitTimeout: DefaultStartReadyWaitTimeout}, locked: true},
	}
	if !reflect.DeepEqual(calls, expected) {
		t.Fatalf("unexpected calls: %#v", calls)
	}
	if locked() {
		t.Fatal("instance lock still held after restart")
	}
}

// runStopWithLockProbe runs `stop instance` against a mock compose and reports whether the
// instance lock was held when the stop (or kill) reached compose.
func runStopWithLockProbe(t *testing.T, backupRoot string, args ...string) (lockedAtStop bool, out string, err error) {
	t.Helper()
	t.Setenv("ARK_BACKUP_DIR", backupRoot)
	probe := func(context.Context, string, []string) error { //nolint:unparam // must match the mock StopFn/KillFn signature
		held, probeErr := backup.InstanceLockHeld(backup.InstanceLockDir(backupRoot, "asa1"), "asa1")
		lockedAtStop = probeErr == nil && held
		return nil
	}
	withPatchedAppDeps(t, func(d *core.AppDeps) {
		d.ComposeService = &arktest.MockCompose{
			LoadProjectFn: func(context.Context, string) (*ark.ComposeProject, error) {
				return fakeProject(emptyServices("asa1")), nil
			},
			StopFn: func(ctx context.Context, f string, s []string, _ *time.Duration) error { return probe(ctx, f, s) },
			KillFn: func(ctx context.Context, f string, s []string, _ string) error { return probe(ctx, f, s) },
		}
	}, func() {
		out = captureStdout(t, func() { err = RunStop(core.CurrentAppDeps(), append([]string{"--instance", "asa1"}, args...)) })
	})
	return lockedAtStop, out, err
}

func TestRunStopHoldsInstanceLock(t *testing.T) {
	locked, _, err := runStopWithLockProbe(t, t.TempDir())
	if err != nil {
		t.Fatalf("RunStop: %v", err)
	}
	if !locked {
		t.Fatal("stop ran without the instance lock")
	}
}

// --kill is the way out of a hung operation, so it never waits behind that operation's lock.
func TestRunStopKillIgnoresHeldLock(t *testing.T) {
	setLockWaitTimeout(t, 200*time.Millisecond)
	backupRoot := t.TempDir()
	release, err := backup.AcquireInstanceLock(backup.InstanceLockDir(backupRoot, "asa1"), "asa1", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	reachedKill, out, err := runStopWithLockProbe(t, backupRoot, "--kill") // true: the kill saw the other holder's lock
	if err != nil || !reachedKill {
		t.Fatalf("RunStop --kill: err=%v, kill reached compose=%v", err, reachedKill)
	}
	if strings.Contains(out, "Waiting for backup lock") {
		t.Fatalf("--kill waited for the lock:\n%s", out)
	}
}

func TestRunSaveExecutesSaveworldForAllServices(t *testing.T) {
	type execCall struct {
		service string
		command []string
	}
	var execCalls []execCall
	withPatchedAppDeps(t, func(d *core.AppDeps) {
		d.ComposeService = &arktest.MockCompose{
			LoadProjectFn: func(_ context.Context, _ string) (*ark.ComposeProject, error) {
				return fakeProject(emptyServices("a", "b")), nil
			},
			ExecFn: func(_ context.Context, _, service string, command []string, _ ark.ExecOptions) (ark.ExecResult, error) {
				execCalls = append(execCalls, execCall{service: service, command: command})
				return ark.ExecResult{ExitCode: 0}, nil
			},
		}
	}, func() {
		if err := RunSave(core.CurrentAppDeps(), []string{"--instance", "all"}); err != nil {
			t.Fatalf("runSave: %v", err)
		}
	})
	if len(execCalls) != 2 {
		t.Fatalf("expected 2 exec calls, got %d", len(execCalls))
	}
	for i, service := range []string{"a", "b"} {
		if execCalls[i].service != service {
			t.Fatalf("expected exec on service %s, got %s", service, execCalls[i].service)
		}
		command := strings.Join(execCalls[i].command, " ")
		if !strings.HasSuffix(command, "ark-rcon.py saveworld") {
			t.Fatalf("expected ark-rcon.py saveworld, got %v", execCalls[i].command)
		}
		// The password must stay in the container env, never on the exec'd command line.
		if strings.Contains(command, "PASSWORD") || strings.Contains(command, " -p ") {
			t.Fatalf("password leaked into the command line: %v", execCalls[i].command)
		}
	}
}

func TestRunLogsPassesOptions(t *testing.T) {
	composeFile := filepath.Join(t.TempDir(), "docker-compose.yaml")
	const savedStamp = "2026-12-21T12:00:01.123Z"
	const sharedStamp = "2026-12-21T12:00:02Z"
	const saved = savedStamp + " stdout keep saved"
	if err := logcapture.NewStore(composeFile).Append("id-1", "asa1", []string{
		"2026-12-21T12:00:00Z stdout keep trimmed",
		saved,
	}); err != nil {
		t.Fatal(err)
	}
	var containersRead []string
	withPatchedAppDeps(t, func(d *core.AppDeps) {
		d.ComposeService = &arktest.MockCompose{
			LoadProjectFn: func(context.Context, string) (*ark.ComposeProject, error) {
				services := emptyServices("asa1", "asa2")
				services["ark-scheduler"] = types.ServiceConfig{Name: "ark-scheduler"}
				return fakeProject(services), nil
			},
			ServiceContainersFn: func(_ context.Context, path string) (map[string]ark.ServiceContainer, error) {
				if path != composeFile {
					t.Errorf("compose file = %q, want %q", path, composeFile)
				}
				return map[string]ark.ServiceContainer{
					"asa1":          {ID: "id-1", State: "exited"},
					"asa2":          {ID: "id-2", State: "running"},
					"ark-scheduler": {ID: "id-scheduler", State: "running"},
				}, nil
			},
		}
		d.Engine = &arktest.MockEngine{
			ContainerLogsFn: func(_ context.Context, container string, opts ark.LogOptions) (io.ReadCloser, error) {
				containersRead = append(containersRead, container)
				if !opts.SplitLines || opts.Tail != 0 || opts.Follow {
					t.Errorf("unexpected Docker log options: %+v", opts)
				}
				switch container {
				case "id-1":
					if opts.Since == nil || opts.Since.Format(time.RFC3339Nano) != savedStamp {
						t.Errorf("Docker --since = %v, want %s", opts.Since, savedStamp)
					}
					return io.NopCloser(strings.NewReader(saved + "\n" + sharedStamp + " stderr keep live\n" +
						sharedStamp + " stdout excluded by grep\n2026-12-22T00:00:00Z stdout keep excluded by until\n")), nil
				case "id-2":
					if opts.Since != nil {
						t.Errorf("Docker --since = %v without saved logs", opts.Since)
					}
					return io.NopCloser(strings.NewReader(strings.Repeat(sharedStamp+" stdout keep other\n", 40))), nil
				default:
					t.Fatalf("unexpected container: %s", container)
					return nil, nil
				}
			},
		}
	}, func() {
		out := captureStdout(t, func() {
			err := RunLogs(core.CurrentAppDeps(), []string{"--compose-file", composeFile, "--instance", "all",
				"--tail", "42", "--timestamps", "--grep", "^keep", "--since", "2026-12-21", "--until", "2026-12-21"})
			if err != nil {
				t.Fatalf("logs all: %v", err)
			}
		})
		want := "asa1 " + savedStamp + " keep saved\nasa1 " + sharedStamp + " keep live\n" +
			strings.Repeat("asa2 "+sharedStamp+" keep other\n", 40)
		if out != strings.TrimSuffix(want, "\n") {
			t.Fatalf("logs all output = %q, want %q", out, want)
		}

		out = captureStdout(t, func() {
			if err := RunLogs(core.CurrentAppDeps(), []string{"--compose-file", composeFile, "--instance", "asa2"}); err != nil {
				t.Fatalf("logs asa2: %v", err)
			}
		})
		if want := strings.TrimSuffix(strings.Repeat("keep other\n", 40), "\n"); out != want {
			t.Fatalf("logs asa2 output = %q, want %q", out, want)
		}
	})

	if want := []string{"id-1", "id-2", "id-2"}; !reflect.DeepEqual(containersRead, want) {
		t.Fatalf("read containers %v, want %v", containersRead, want)
	}
}

func TestParseLogTimeBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		flag, value string
		want        time.Time
		wantErr     bool
	}{
		{"since", "", time.Time{}, false},
		{"since", "2026-12-20T05:00:00+02:00", time.Date(2026, 12, 20, 3, 0, 0, 0, time.UTC), false},
		{"since", "2026-12-20", time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC), false},
		{"until", "2026-12-20", time.Date(2026, 12, 20, 23, 59, 59, 999999999, time.UTC), false},
		{"since", "2h", time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC), false},
		{"since", "-2h", time.Time{}, true},
		{"until", "yesterday", time.Time{}, true},
	}
	for _, tc := range tests {
		got, err := ParseLogTime(tc.flag, tc.value, now)
		if (err != nil) != tc.wantErr || !got.Equal(tc.want) {
			t.Errorf("ParseLogTime(%q, %q) = %v, %v; want %v, error %v", tc.flag, tc.value, got, err, tc.want, tc.wantErr)
		}
	}
}
