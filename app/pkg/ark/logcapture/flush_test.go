package logcapture

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/compose-spec/compose-go/v2/types"

	"pkg/ark"
	"pkg/ark/arktest"
)

const flushLine = "2026-03-04T05:06:07.000000008Z stdout hello"

func flushHarness(t *testing.T, services ...string) (compose *arktest.MockCompose, engine *arktest.MockEngine, composeFile string, logged *[]string) {
	t.Helper()
	composeFile = filepath.Join(t.TempDir(), "docker-compose.yaml")
	cfgs := types.Services{}
	containers := map[string]ark.ServiceContainer{}
	for _, name := range services {
		cfg := types.ServiceConfig{Name: name}
		if name != ark.SchedulerService {
			cfg.Labels = types.Labels{ark.PortASALabel: "7777"}
		}
		cfgs[name] = cfg
		containers[name] = ark.ServiceContainer{Name: name, State: "running", ID: "id-" + name}
	}
	compose = &arktest.MockCompose{
		LoadProjectFn: func(context.Context, string) (*ark.ComposeProject, error) {
			return &ark.ComposeProject{Project: &types.Project{Services: cfgs}}, nil
		},
		ServiceContainersFn: func(context.Context, string) (map[string]ark.ServiceContainer, error) {
			return containers, nil
		},
	}
	engine = &arktest.MockEngine{}
	logged = &[]string{}
	return compose, engine, composeFile, logged
}

func readLog(t *testing.T, composeFile, service string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(filepath.Dir(composeFile), "logs", service, service+"-2026-03-04.log"))
	if err != nil {
		return ""
	}
	return string(data)
}

func TestFlushingComposeUpSavesNamedServiceOnceBeforeRecreate(t *testing.T) {
	compose, engine, composeFile, logged := flushHarness(t, "asa1", "asa2")
	// The daemon's since is inclusive, so the last saved line comes back again.
	engine.ContainerLogsFn = func(_ context.Context, id string, _ ark.LogOptions) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(flushLine + " from " + id + "\n")), nil
	}
	var seenAtUp string
	ups := 0
	compose.UpFn = func(context.Context, string, []string, ark.UpOptions) error {
		if ups++; ups == 1 {
			seenAtUp = readLog(t, composeFile, "asa1")
		}
		return nil
	}
	svc := NewFlushingCompose(compose, engine, func(f string, a ...any) { *logged = append(*logged, f) })

	for range 2 {
		_ = svc.Up(context.Background(), composeFile, []string{"asa1"}, ark.UpOptions{})
	}

	want := flushLine + " from id-asa1\n"
	if seenAtUp != want {
		t.Errorf("log when Up ran = %q, want %q", seenAtUp, want)
	}
	if got := readLog(t, composeFile, "asa1"); got != want {
		t.Errorf("asa1 log after two Ups = %q, want %q", got, want)
	}
	if got := readLog(t, composeFile, "asa2"); got != "" {
		t.Errorf("asa2 was not named but its log holds %q", got)
	}
}

func TestFlushingComposeDownSavesEveryServiceAndStillRunsWhenOneFails(t *testing.T) {
	compose, engine, composeFile, logged := flushHarness(t, "asa1", ark.SchedulerService)
	engine.ContainerLogsFn = func(_ context.Context, id string, _ ark.LogOptions) (io.ReadCloser, error) {
		if id == "id-asa1" {
			return nil, errors.New("boom")
		}
		return io.NopCloser(strings.NewReader(flushLine + "\n")), nil
	}
	downRan := false
	compose.DownFn = func(context.Context, string) error { downRan = true; return nil }
	svc := NewFlushingCompose(compose, engine, func(f string, a ...any) { *logged = append(*logged, f) })

	if err := svc.Down(context.Background(), composeFile); err != nil {
		t.Fatalf("Down: %v", err)
	}

	if !downRan {
		t.Error("inner Down did not run after a failed flush")
	}
	if got := readLog(t, composeFile, ark.SchedulerService); got != flushLine+"\n" {
		t.Errorf("scheduler log = %q, want %q", got, flushLine+"\n")
	}
	if len(*logged) != 1 {
		t.Errorf("warnings = %d (%q), want 1 for the failed service", len(*logged), *logged)
	}
}
