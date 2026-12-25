package scheduler

// Tests: check scheduler with a missing, unreadable, stale, healthy and unhealthy report (exit and output),
// the --json shape, and the warnings when the compose file's scheduler runs a legacy image or another major, has self-update
// off or failed its last self-update check.

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ark-cli/internal/testutil"

	"pkg/ark/health"
)

// newCheckFixture is a compose dir with instance asa1 and a scheduler running image.
func newCheckFixture(t *testing.T, image string) *enableFixture {
	t.Helper()
	f := newEnableFixture(t)
	text := "services:\n  asa1:\n    image: ark-server:abc123\n  ark-scheduler:\n    image: " + image + "\n    labels:\n      ark.role: scheduler\n"
	if err := os.WriteFile(f.file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return f
}

// turnSelfUpdateOff appends the opt-out to the scheduler, the last service of a newCheckFixture.
func turnSelfUpdateOff(t *testing.T, f *enableFixture) {
	t.Helper()
	text, err := os.ReadFile(f.file)
	if err != nil {
		t.Fatal(err)
	}
	text = append(text, "    environment:\n      - ARK_SCHEDULER_AUTO_UPDATE=false\n"...)
	if err := os.WriteFile(f.file, text, 0o644); err != nil {
		t.Fatal(err)
	}
}

func failedSelfUpdate() *health.SelfUpdate {
	return &health.SelfUpdate{
		Time:   time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Result: health.CheckFail,
		Image:  "ghcr.io/bryanwieg/ark-cli:1",
		Detail: "pull refused",
	}
}

func writeHealthReport(t *testing.T, f *enableFixture, r health.Report) {
	t.Helper()
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	path := healthPath(f.file)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func sampleReport(healthy bool) health.Report {
	rcon := health.CheckOK
	details := map[string]string(nil)
	restarts := []health.RestartRecord{}
	if !healthy {
		rcon = health.CheckFail
		details = map[string]string{"rcon": "RCON timed out"}
		restarts = []health.RestartRecord{{Instance: "asa1", Time: time.Now().Add(-10 * time.Minute), Reason: "rcon"}}
	}
	return health.Report{
		Time:    time.Now().Add(-time.Minute),
		Healthy: healthy,
		Instances: map[string]health.InstanceReport{"asa1": {
			State:   "running",
			Checks:  map[string]string{"container": health.CheckOK, "ready": health.CheckOK, "rcon": rcon, "udp": health.CheckOK},
			Details: details,
		}},
		Schedules:       map[string]string{"nightly-asa1": health.CheckOK},
		ScheduleDetails: map[string]string{},
		Restarts:        restarts,
		LogCapture:      health.CheckOK,
	}
}

func TestCheckSchedulerReportErrors(t *testing.T) {
	for _, tc := range []struct {
		name, content, want string
	}{
		{"missing", "", "Error: no scheduler health report at "},
		{"unreadable", "{", "Error: unreadable scheduler health report: "},
		{"stale", `{"time": "2026-01-01T00:00:00Z", "healthy": true}`, "Error: scheduler health report is stale (last update 2026-01-01T00:00:00Z)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCheckFixture(t, "ark-scheduler:000000000000")
			path := healthPath(f.file)
			if tc.content != "" {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(tc.content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			var err error
			testutil.CaptureStderr(t, func() { err = f.run(t, RunCheckScheduler) })
			if err == nil || !strings.HasPrefix(err.Error(), tc.want) {
				t.Fatalf("err = %v, want prefix %q", err, tc.want)
			}
			if tc.name == "missing" && !strings.Contains(err.Error(), path+"; is the scheduler running?") {
				t.Fatalf("err = %v, want the path %s", err, path)
			}
		})
	}
}

func TestCheckSchedulerHealthyAndUnhealthy(t *testing.T) {
	for _, healthy := range []bool{true, false} {
		f := newCheckFixture(t, "ark-scheduler:000000000000")
		writeHealthReport(t, f, sampleReport(healthy))
		var err error
		out := testutil.CaptureStdout(t, func() {
			testutil.CaptureStderr(t, func() { err = f.run(t, RunCheckScheduler) })
		})
		wants := []string{"INSTANCE  STATE    CHECK", "asa1      running  container", "-         -        nightly-asa1  ok"}
		if healthy {
			if err != nil {
				t.Fatalf("healthy: err = %v", err)
			}
		} else {
			if err == nil || err.Error() != "Error: scheduler reports unhealthy" {
				t.Fatalf("unhealthy: err = %v", err)
			}
			wants = append(wants, "rcon          fail    RCON timed out", "Restarted asa1 at ")
		}
		for _, want := range wants {
			if !strings.Contains(out, want) {
				t.Fatalf("healthy=%v: output missing %q:\n%s", healthy, want, out)
			}
		}
		if strings.Contains(out, "self-update") {
			t.Fatalf("healthy=%v: self-update line without a check:\n%s", healthy, out)
		}

		// A failed self-update check and the opt-out warn; the result stays that of the health.
		healthErr := err
		g := newCheckFixture(t, "ghcr.io/bryanwieg/ark-cli:1")
		turnSelfUpdateOff(t, g)
		report := sampleReport(healthy)
		report.SelfUpdate = failedSelfUpdate()
		writeHealthReport(t, g, report)
		var stderr string
		out = testutil.CaptureStdout(t, func() {
			stderr = testutil.CaptureStderr(t, func() { err = g.run(t, RunCheckScheduler) })
		})
		if fmt.Sprint(err) != fmt.Sprint(healthErr) {
			t.Fatalf("healthy=%v: err = %v, want %v", healthy, err, healthErr)
		}
		if want := "Last self-update check at 2026-01-02T03:04:05Z: fail (ghcr.io/bryanwieg/ark-cli:1)"; !strings.Contains(out, want) {
			t.Fatalf("healthy=%v: output missing %q:\n%s", healthy, want, out)
		}
		for _, want := range []string{"self-update is off", "last self-update check failed: pull refused"} {
			if !strings.Contains(stderr, want) {
				t.Fatalf("healthy=%v: stderr = %q, want %q", healthy, stderr, want)
			}
		}
	}
}

func TestCheckSchedulerJSON(t *testing.T) {
	f := newCheckFixture(t, "ark-scheduler:000000000000")
	writeHealthReport(t, f, sampleReport(true))
	var err error
	out := testutil.CaptureStdout(t, func() {
		testutil.CaptureStderr(t, func() { err = f.run(t, RunCheckScheduler, "--json") })
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	keys := slices.Sorted(maps.Keys(got))
	if want := []string{"healthy", "instances", "log_capture", "restarts", "schedule_details", "schedules", "time"}; !slices.Equal(keys, want) {
		t.Fatalf("keys = %v, want %v", keys, want)
	}
	if rcon := got["instances"].(map[string]any)["asa1"].(map[string]any)["checks"].(map[string]any)["rcon"]; rcon != "ok" {
		t.Fatalf("instances.asa1.checks.rcon = %v", rcon)
	}

	report := sampleReport(true)
	report.SelfUpdate = failedSelfUpdate()
	writeHealthReport(t, f, report)
	var stderr string
	out = testutil.CaptureStdout(t, func() {
		stderr = testutil.CaptureStderr(t, func() { err = f.run(t, RunCheckScheduler, "--json") })
	})
	if err != nil || !strings.Contains(stderr, "last self-update check failed: pull refused") {
		t.Fatalf("err = %v, stderr = %q", err, stderr)
	}
	var printed health.Report
	if err := json.Unmarshal([]byte(out), &printed); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if printed.SelfUpdate == nil || *printed.SelfUpdate != *report.SelfUpdate {
		t.Fatalf("self_update = %+v, want %+v", printed.SelfUpdate, report.SelfUpdate)
	}
}

func TestCheckSchedulerWarnsOnImageMismatch(t *testing.T) {
	f := newCheckFixture(t, "ark-scheduler:000000000000")
	writeHealthReport(t, f, sampleReport(true))
	var err error
	stderr := testutil.CaptureStderr(t, func() {
		testutil.CaptureStdout(t, func() { err = f.run(t, RunCheckScheduler) })
	})
	want := "Warning: the scheduler runs ark-scheduler:000000000000, which is no longer updated; run 'ark-cli enable scheduler'"
	if err != nil || !strings.Contains(stderr, want) {
		t.Fatalf("err = %v, stderr = %q, want %q", err, stderr, want)
	}

	// The published image of this ark-cli's major: no warning until ark-cli moves to another major.
	g := newCheckFixture(t, "ghcr.io/bryanwieg/ark-cli:1")
	report := sampleReport(true)
	report.SelfUpdate = failedSelfUpdate()
	report.SelfUpdate.Result = "waiting"
	writeHealthReport(t, g, report)
	stderr = testutil.CaptureStderr(t, func() {
		testutil.CaptureStdout(t, func() { err = g.run(t, RunCheckScheduler) })
	})
	if err != nil || strings.Contains(stderr, "Warning") {
		t.Fatalf("err = %v, stderr = %q", err, stderr)
	}
	g.version = "2.0.0"
	stderr = testutil.CaptureStderr(t, func() {
		testutil.CaptureStdout(t, func() { err = g.run(t, RunCheckScheduler) })
	})
	want = "Warning: the scheduler runs ark-cli major 1 (ghcr.io/bryanwieg/ark-cli:1), but this ark-cli is major 2;"
	if err != nil || !strings.Contains(stderr, want) {
		t.Fatalf("err = %v, stderr = %q, want %q", err, stderr, want)
	}

	turnSelfUpdateOff(t, g)
	want = "self-update is off; run 'ark-cli enable scheduler --auto-update=true'"
	for _, version := range []string{"1.2.3", "2.0.0", "dev"} {
		g.version = version
		stderr = testutil.CaptureStderr(t, func() {
			testutil.CaptureStdout(t, func() { err = g.run(t, RunCheckScheduler, "--json") })
		})
		if err != nil || !strings.Contains(stderr, want) {
			t.Fatalf("ark-cli %s: err = %v, stderr = %q, want %q", version, err, stderr, want)
		}
	}
}

func TestCheckSchedulerNoImageWarningForUnmanagedImage(t *testing.T) {
	f := newCheckFixture(t, "ark-scheduler:dev") // the dev compose's image; enable scheduler would replace it
	turnSelfUpdateOff(t, f)
	writeHealthReport(t, f, sampleReport(true))
	var err error
	stderr := testutil.CaptureStderr(t, func() {
		testutil.CaptureStdout(t, func() { err = f.run(t, RunCheckScheduler) })
	})
	if err != nil || strings.Contains(stderr, "Warning") {
		t.Fatalf("err = %v, stderr = %q", err, stderr)
	}
}
