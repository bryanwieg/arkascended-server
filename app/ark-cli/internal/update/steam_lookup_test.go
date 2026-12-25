package update

import (
	"context"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"ark-cli/internal/core"
	"ark-cli/internal/testutil"

	"pkg/ark"
	"pkg/ark/arktest"
	"pkg/ark/update"
)

// checkRow runs `update instance --check` for one instance on build 100, whose
// SteamCMD lookup container ends with exitCode and output, and returns the
// cells of the instance's table row.
func checkRow(t *testing.T, exitCode int, output string) []string {
	t.Helper()
	testutil.SetEnv(t, update.RecipeEnv, recipeDir)
	composePath := filepath.Join(t.TempDir(), "docker-compose.yaml")
	writeUpdateComposeFixture(t, composePath,
		"name: test\nservices:\n  asa1:\n    labels: {ark.port.asa: '27015'}\n    image: ark-server:latest\n")
	engine := &arktest.MockEngine{
		ImageLabelsFn: func(context.Context, string) (map[string]string, error) {
			return map[string]string{update.LabelARKBuildID: "100", update.LabelARKRecipe: testRecipe.ID()}, nil
		},
		RunContainerFn: func(_ context.Context, req ark.RunContainerRequest) (int, error) {
			_, err := io.WriteString(req.Output, output)
			return exitCode, err
		},
	}
	var out string
	withPatchedAppDeps(t, func(d *core.AppDeps) { d.Engine = engine }, func() {
		out = captureStdout(t, func() {
			if err := RunUpdate(core.CurrentAppDeps(), []string{"--check", "--compose-file", composePath}); err != nil {
				t.Fatalf("RunUpdate: %v", err)
			}
		})
	})
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "asa1 |") {
			cells := strings.Split(line, "|")
			for i := range cells {
				cells[i] = strings.TrimSpace(cells[i])
			}
			return cells
		}
	}
	t.Fatalf("no asa1 row:\n%s", out)
	return nil
}

func TestRunUpdateCheckTrustsOnlyASuccessfulLookup(t *testing.T) {
	testutil.SetEnv(t, update.SteamBuildIDEnv, "")
	for _, tc := range []struct {
		name           string
		exitCode       int
		output         string
		target, action string
	}{
		{"build id printed", 0, "27425485\n", "build 27425485", "update"},
		{"non-zero exit after a build id", 137, "27425485\n", "", "warn"},
		{"clean exit without a build id", 0, "Loading Steam API...OK\n", "", "warn"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := checkRow(t, tc.exitCode, tc.output)
			if row[3] != tc.action {
				t.Errorf("action = %q, want %q (row %q)", row[3], tc.action, row)
			}
			if tc.target != "" && row[2] != tc.target {
				t.Errorf("target = %q, want %q (row %q)", row[2], tc.target, row)
			}
		})
	}
}

func TestRunUpdateCheckWarnsOnNonNumericBuildIDSetting(t *testing.T) {
	testutil.SetEnv(t, update.SteamBuildIDEnv, "abc")

	row := checkRow(t, 0, "27425485\n")

	if row[3] != "warn" {
		t.Fatalf("action = %q, want warn (row %q)", row[3], row)
	}
}
