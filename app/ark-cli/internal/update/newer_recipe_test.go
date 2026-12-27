package update

// Tests: rollout with an outdated ark-cli, for servers whose image has a newer
// recipe than the one ark-cli resolves.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"ark-cli/internal/core"
	"ark-cli/internal/testutil"

	"pkg/ark/arktest"
	"pkg/ark/runtime"
	update "pkg/ark/update"

	arkcontainer "ark-container"
)

// distinctRecipe writes a copy of recipeDir that differs by version, so that each
// recipe version builds its own image. It returns the folder and the image built
// from it for Steam build 200.
func distinctRecipe(t *testing.T, version string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(recipeDir)); err != nil {
		t.Fatal(err)
	}
	dockerfile, err := os.OpenFile(filepath.Join(dir, "dockerfile"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := dockerfile.WriteString("\n# recipe " + version + "\n")
	if err := errors.Join(writeErr, dockerfile.Close()); err != nil {
		t.Fatal(err)
	}
	recipe, err := arkcontainer.Load(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	return dir, update.LocalImageRef("200", update.ResolvedRecipe{Recipe: recipe, Version: version})
}

// rolloutWithOutdatedCLI runs `update instance --rollout` with ark-cli 1.0.0 and
// Steam build 200 for asa1 (image recipe 1.1.0, which needs minCLI) and asa2
// (image recipe 1.0.0). The newest published recipe needs ark-cli 1.1.0. It
// returns the image each instance was started on and the images built with
// recipes 1.1.0 and 1.0.0.
func rolloutWithOutdatedCLI(t *testing.T, minCLI string) (started map[string]string, own, resolved string, runErr error) {
	t.Helper()
	ownDir, own := distinctRecipe(t, "1.1.0")
	resolvedDir, resolved := distinctRecipe(t, "1.0.0")
	recipes := map[string]struct{ version, minCLI, dir string }{
		update.RecipeImageRepo + ":1":     {"1.2.0", "1.1.0", ""},
		update.RecipeImageRepo + ":1.1.0": {"1.1.0", minCLI, ownDir},
		update.RecipeImageRepo + ":1.0.0": {"1.0.0", "1.0.0", resolvedDir},
	}
	serverRecipes := map[string]string{"ark-server:101": "1.1.0", "ark-server:100": "1.0.0"}
	composePath := filepath.Join(t.TempDir(), "docker-compose.yaml")
	writeUpdateComposeFixture(t, composePath, "name: test\nservices:\n"+
		"  asa1:\n    labels: {ark.port.asa: '27015'}\n    image: ark-server:101\n"+
		"  asa2:\n    labels: {ark.port.asa: '27016'}\n    image: ark-server:100\n")
	fakeBackups(t)
	testutil.SetEnv(t, update.RecipeEnv, "")
	testutil.SetEnv(t, update.SteamBuildIDEnv, "200")
	started = map[string]string{}
	withPatchedAppDeps(t, func(d *core.AppDeps) {
		d.Version = "1.0.0"
		d.Engine = &arktest.MockEngine{
			PullImageFn:   func(context.Context, string) error { return nil },
			ImageExistsFn: func(context.Context, string) (bool, error) { return true, nil },
			ImageLabelsFn: func(_ context.Context, image string) (map[string]string, error) {
				if recipe, ok := recipes[image]; ok {
					return map[string]string{update.LabelOCIImageVersion: recipe.version, update.LabelRecipeMinCLI: recipe.minCLI}, nil
				}
				buildID := "100"
				if image == own || image == resolved {
					buildID = "200"
				}
				return map[string]string{"io.ark.server.build_id": buildID, "io.ark.recipe.version": serverRecipes[image]}, nil
			},
			CopyFromImageFn: func(_ context.Context, ref, _, dstPath string) error {
				return os.CopyFS(dstPath, os.DirFS(recipes[ref].dir))
			},
		}
		d.RestartStopInstance = func(runtime.StopCommandRequest) error { return nil }
		d.RestartStartInstance = func(req runtime.StartCommandRequest) error {
			project, err := d.ComposeService.LoadProject(context.Background(), composePath)
			if err != nil {
				return err
			}
			started[req.Instance] = project.Project.Services[req.Instance].Image
			return nil
		}
	}, func() {
		captureStdout(t, func() {
			runErr = RunUpdate(core.CurrentAppDeps(), []string{"--rollout", "--compose-file", composePath})
		})
	})
	return started, own, resolved, runErr
}

func TestRunUpdateRolloutBuildsEachInstanceWithItsUsableRecipe(t *testing.T) {
	started, own, _, err := rolloutWithOutdatedCLI(t, "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if started["asa1"] != own {
		t.Fatalf("asa1 started on %q, want the image of its own recipe %q", started["asa1"], own)
	}
}

func TestRunUpdateRolloutUpdatesOthersAndFailsForBlockedInstance(t *testing.T) {
	started, _, resolved, err := rolloutWithOutdatedCLI(t, "1.3.0")
	if !errors.Is(err, update.ErrCLITooOld) {
		t.Fatalf("error = %v, want ErrCLITooOld", err)
	}
	if started["asa2"] != resolved {
		t.Fatalf("asa2 started on %q, want %q", started["asa2"], resolved)
	}
	if image, ok := started["asa1"]; ok {
		t.Fatalf("blocked asa1 was restarted on %q", image)
	}
}
