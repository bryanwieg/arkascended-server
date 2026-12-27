package cliupdate

import (
	"ark-cli/internal/core"
	"ark-cli/internal/testutil"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"pkg/ark"
	"pkg/ark/arktest"
	pkgcliupdate "pkg/ark/cliupdate"
	"pkg/ark/schedule"
	"pkg/ark/update"
)

const (
	oldBinary = "#!/bin/sh\necho old\n"
	newBinary = "#!/bin/sh\necho \"new skip=$ARK_SKIP_UPDATE_CHECK args=$*\"\n"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// releaseDeps serves releases 0.13.5, 0.14.0 and 1.0.0 to an ark-cli 0.13.0 installed in dir.
// Every download holds download; checksummed is what the published checksum is computed from.
func releaseDeps(dir, download, checksummed string, requested *[]string) *core.AppDeps {
	var releases []string
	for _, v := range []string{"0.13.5", "0.14.0", "1.0.0"} {
		releases = append(releases, fmt.Sprintf(
			`{"tag_name":"cli-v%[1]s","assets":[{"name":"ark-cli-%[1]s-linux-amd64"},{"name":"ark-cli-%[1]s-linux-amd64.sha256"}]}`, v))
	}
	service := pkgcliupdate.New("0.13.0")
	service.CacheDir = filepath.Join(dir, "cache")
	service.BinaryPath = filepath.Join(dir, "ark-cli")
	service.Now = func() time.Time { return time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC) }
	service.HTTPClient = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		*requested = append(*requested, r.URL.String())
		name := filepath.Base(r.URL.Path)
		body := download
		if r.URL.Host == "api.github.com" {
			body = "[" + strings.Join(releases, ",") + "]"
		} else if asset, ok := strings.CutSuffix(name, ".sha256"); ok {
			body = fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(checksummed)), asset)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	return &core.AppDeps{CLIUpdate: service}
}

func installOldBinary(t *testing.T, dir string) string {
	t.Helper()
	binary := filepath.Join(dir, "ark-cli")
	if err := os.WriteFile(binary, []byte(oldBinary), 0o755); err != nil {
		t.Fatal(err)
	}
	return binary
}

func enableAutoUpdate(t *testing.T, projectDir string) {
	t.Helper()
	composeFile := filepath.Join(projectDir, "docker-compose.yaml")
	t.Setenv("COMPOSE_FILE", composeFile)
	if err := pkgcliupdate.SaveAutoUpdate(update.StateDir(composeFile), true); err != nil {
		t.Fatal(err)
	}
}

func TestCheckAtStartInstallsAndRerunsTheCommand(t *testing.T) {
	if dir := os.Getenv("ARK_TEST_INSTALL_DIR"); dir != "" {
		CheckAtStart(releaseDeps(dir, newBinary, newBinary, new([]string)), []string{"list", "instances"})
		t.Fatal("the command was not rerun on the new binary")
	}
	dir := t.TempDir()
	installOldBinary(t, dir)
	enableAutoUpdate(t, dir)
	t.Setenv("ARK_SKIP_UPDATE_CHECK", "")
	child := exec.Command(os.Args[0], "-test.run=^TestCheckAtStartInstallsAndRerunsTheCommand$")
	child.Env = append(os.Environ(), "ARK_TEST_INSTALL_DIR="+dir)

	stdout, err := child.Output()

	if want := "new skip=1 args=" + child.Args[1] + "\n"; string(stdout) != want {
		t.Fatalf("rerun printed %q (%v), want %q", stdout, err, want)
	}
}

func TestCheckAtStartKeepsTheBinaryOnAChecksumMismatchAndWaitsBeforeRetrying(t *testing.T) {
	dir := t.TempDir()
	binary := installOldBinary(t, dir)
	enableAutoUpdate(t, dir)
	t.Setenv("ARK_SKIP_UPDATE_CHECK", "")
	var requested []string
	// The download cannot be executed, so installing it by mistake leaves this process running to report it.
	deps := releaseDeps(dir, "tampered download", "released binary", &requested)

	CheckAtStart(deps, []string{"list", "instances"})

	installed, err := os.ReadFile(binary)
	if err != nil || string(installed) != oldBinary {
		t.Fatalf("binary = %q (%v), want it unchanged", installed, err)
	}
	requested = nil
	CheckAtStart(deps, []string{"list", "instances"})
	if !slices.Equal(requested, []string{}) {
		t.Fatalf("the next command requested %v, want nothing", requested)
	}
}

func TestCheckAtStartKeepsTheBinaryWithoutASavedChoice(t *testing.T) {
	t.Setenv("ARK_SKIP_UPDATE_CHECK", "")
	for name, settings := range map[string]string{"no settings file": "", "invalid settings file": "auto_update: [\n"} {
		dir := t.TempDir()
		binary := installOldBinary(t, dir)
		composeFile := filepath.Join(dir, "docker-compose.yaml")
		t.Setenv("COMPOSE_FILE", composeFile)
		if settings != "" {
			stateDir := update.StateDir(composeFile)
			if err := os.MkdirAll(stateDir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(stateDir, "config.yaml"), []byte(settings), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		// The download cannot be executed, so installing it by mistake leaves this process running to report it.
		deps := releaseDeps(dir, "released binary", "released binary", new([]string))

		CheckAtStart(deps, []string{"list", "instances"})

		installed, err := os.ReadFile(binary)
		if err != nil || string(installed) != oldBinary {
			t.Fatalf("%s: binary = %q (%v), want it unchanged", name, installed, err)
		}
	}
}

type schedulerUpCall struct {
	composeFile string
	services    []string
}

func TestUpdateCLIRecreatesOnlyAnIdlePublishedScheduler(t *testing.T) {
	dir := t.TempDir()
	installOldBinary(t, dir)
	composeFile := filepath.Join(dir, "docker-compose.yaml")
	if err := os.WriteFile(composeFile, []byte("services: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	project := testutil.FakeProject(testutil.EmptyServices(ark.SchedulerService))
	setImage := func(image string) {
		service := project.Project.Services[ark.SchedulerService]
		service.Image = image
		project.Project.Services[ark.SchedulerService] = service
	}
	var upCalls []schedulerUpCall
	compose := arktest.NewMemoryCompose(project)
	compose.UpFn = func(_ context.Context, file string, services []string, _ ark.UpOptions) error {
		upCalls = append(upCalls, schedulerUpCall{composeFile: file, services: services})
		return nil
	}
	deps := releaseDeps(dir, "released binary", "released binary", new([]string))
	deps.Version, deps.ComposeService, deps.ScheduleService = "0.13.0", compose, schedule.New(dir, nil)
	deps.Engine = &arktest.MockEngine{PullImageFn: func(context.Context, string) error { return nil }}
	updateCLI := func() {
		t.Helper()
		var err error
		testutil.CaptureStdout(t, func() { err = RunUpdateCLI(deps, []string{"--compose-file", composeFile}) })
		if err != nil {
			t.Fatal(err)
		}
	}

	setImage("example.org/own-scheduler:1")
	updateCLI()
	if len(upCalls) != 0 {
		t.Fatalf("another image: Up calls %+v, want none", upCalls)
	}
	setImage("ghcr.io/bryanwieg/ark-cli:0")
	release, err := deps.ScheduleService.ForComposeFile(composeFile).AcquireLock("nightly")
	if err != nil {
		t.Fatal(err)
	}
	updateCLI()
	if len(upCalls) != 0 {
		t.Fatalf("while a schedule runs: Up calls %+v, want none", upCalls)
	}
	release()
	updateCLI()
	if want := []schedulerUpCall{{composeFile: composeFile, services: []string{ark.SchedulerService}}}; !reflect.DeepEqual(upCalls, want) {
		t.Fatalf("idle: Up calls %+v, want one for the scheduler alone", upCalls)
	}
}
