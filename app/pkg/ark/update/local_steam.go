package update

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"pkg/ark"
)

// SteamBuildIDEnv names the setting that, when set, is ARK's latest public
// build ID, so no SteamCMD lookup runs; it must be all digits.
const SteamBuildIDEnv = "ARK_STEAM_BUILD_ID"

// steamLookupTimeout bounds the SteamCMD image build and the lookup run, so a
// hung SteamCMD cannot hold an update check forever.
const steamLookupTimeout = 5 * time.Minute

// The ID becomes an image tag and a compose image value.
var buildIDPattern = regexp.MustCompile(`^[0-9]+$`)

// FetchSteamLatestBuildID returns ARK's latest public build ID: ARK_STEAM_BUILD_ID
// when set, else what steam-build-id.sh reports from a SteamCMD container.
func (s *Service) FetchSteamLatestBuildID(ctx context.Context, stateDir string, recipe ResolvedRecipe) (string, error) {
	if value := os.Getenv(SteamBuildIDEnv); value != "" {
		if !buildIDPattern.MatchString(value) {
			return "", fmt.Errorf("%s must be all digits, got %q", SteamBuildIDEnv, value)
		}
		return value, nil
	}
	lookupCtx, cancel := context.WithTimeout(ctx, steamLookupTimeout)
	defer cancel()
	buildID, err := s.runSteamBuildIDLookup(lookupCtx, stateDir, recipe)
	if err != nil && errors.Is(lookupCtx.Err(), context.DeadlineExceeded) {
		return "", fmt.Errorf("SteamCMD lookup timed out after %s", steamLookupTimeout)
	}
	return buildID, err
}

// runSteamBuildIDLookup runs steam-build-id.sh in the arkascended-steamcmd image.
func (s *Service) runSteamBuildIDLookup(ctx context.Context, stateDir string, recipe ResolvedRecipe) (string, error) {
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return "", err
	}
	// Lookups run outside the image-build lock, beside builds and each other, so
	// each gets its own recipe directory and container name.
	dir, err := os.MkdirTemp(stateDir, "steam-build-id-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	if err := recipe.Extract(dir); err != nil {
		return "", err
	}
	filesDir := filepath.Join(dir, "files")
	const image = "arkascended-steamcmd"
	if err := s.engine.BuildImage(ctx, ark.BuildRequest{
		Dockerfile: filepath.Join(filesDir, "steamcmd.dockerfile"),
		Tag:        image,
		Context:    filesDir,
	}); err != nil {
		return "", err
	}
	var output bytes.Buffer
	exitCode, err := s.engine.RunContainer(ctx, ark.RunContainerRequest{
		// Never ark-steamcmd-build-: that name belongs to the download container.
		Name:   "ark-steam-build-id-" + strings.TrimPrefix(filepath.Base(dir), "steam-build-id-"),
		Image:  image,
		Cmd:    []string{"bash", "/src/steam-build-id.sh"},
		Binds:  []string{filesDir + ":/src:ro"},
		Output: &output,
	})
	if err != nil {
		return "", err
	}
	return steamBuildIDFromOutput(exitCode, output.String())
}

// steamBuildIDFromOutput accepts only exit 0 with one all-digits line: stdout
// and stderr share the output, so anything else is SteamCMD's failure reason.
func steamBuildIDFromOutput(exitCode int, output string) (string, error) {
	trimmed := strings.TrimSpace(output)
	if exitCode == 0 && buildIDPattern.MatchString(trimmed) {
		return trimmed, nil
	}
	if trimmed == "" {
		return "", fmt.Errorf("exit code %d", exitCode)
	}
	return "", errors.New(strings.TrimSpace(trimmed[strings.LastIndex(trimmed, "\n")+1:]))
}
