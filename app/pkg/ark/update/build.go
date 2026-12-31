package update

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"pkg/ark"
	"pkg/ark/backup"
	"pkg/ark/composeutil"

	"github.com/compose-spec/compose-go/v2/types"
)

// FilesImageRepo holds the server files images stage 1 builds on (LocalFilesImageRef).
// Tags older ark-cli versions left there (:<build>, :latest) never match one.
const FilesImageRepo = "ark-server-files"

// StateDir returns <compose file's directory>/.ark-manage as an absolute path.
func StateDir(composeFile string) string {
	dir, err := filepath.Abs(filepath.Dir(composeFile))
	if err != nil {
		dir = filepath.Dir(composeFile)
	}
	return filepath.Join(dir, ".ark-manage")
}

// BuildResult describes the image BuildLocalImage produced or found.
type BuildResult struct {
	Image   string // ark-server:<build ID>-<recipe ID>
	BuildID string
	Version string
	Built   bool // false when the image already existed
}

// BuildLocalImage builds ark-server:<Steam's current ARK build ID>-<recipe ID> (also tagged
// :<version> and :latest) from recipe, downloading the server with SteamCMD into
// stateDir/build/work. An existing image for that build is returned without building.
func (s *Service) BuildLocalImage(ctx context.Context, stateDir string, recipe ResolvedRecipe) (BuildResult, error) {
	buildID, err := s.FetchSteamLatestBuildID(ctx, stateDir, recipe)
	if err != nil {
		return BuildResult{}, fmt.Errorf("Error: cannot read ARK's current build from Steam: %w", err)
	}
	image := LocalImageRef(buildID, recipe)
	if result, ok, err := s.existingBuild(ctx, image, buildID); err != nil || ok {
		return result, err
	}
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return BuildResult{}, err
	}
	var result BuildResult
	err = backup.WithInstanceLock(filepath.Join(stateDir, "locks"), "image-build", 6*time.Hour, func() error {
		existing, ok, err := s.existingBuild(ctx, image, buildID) // another process may have built it meanwhile
		if err != nil || ok {
			result = existing
			return err
		}
		built, err := s.buildImage(ctx, stateDir, buildID, recipe)
		result = built
		return err
	})
	return result, err
}

func (s *Service) existingBuild(ctx context.Context, image, buildID string) (BuildResult, bool, error) {
	exists, err := s.engine.ImageExists(ctx, image)
	if err != nil || !exists {
		return BuildResult{}, false, err
	}
	info, err := s.InspectImageVersionInfo(ctx, image)
	if err != nil {
		return BuildResult{}, false, err
	}
	return BuildResult{Image: image, BuildID: buildID, Version: info.Version}, true, nil
}

func (s *Service) buildImage(ctx context.Context, stateDir, buildID string, recipe ResolvedRecipe) (BuildResult, error) {
	attemptStart := time.Now()
	contextDir := filepath.Join(stateDir, "build", "context")
	// A killed earlier build may have left the server files here; they must not count against free space.
	for _, dir := range []string{filepath.Join(contextDir, "ark-files"), filepath.Join(stateDir, "build", "work", "out")} {
		if err := os.RemoveAll(dir); err != nil {
			return BuildResult{}, fmt.Errorf("Error: could not remove %s: %w", dir, err)
		}
	}
	noCache := envOrDefault("ARK_BUILD_NO_CACHE", "") != ""
	filesImage := LocalFilesImageRef(buildID, recipe)
	reuse := false
	if !noCache {
		exists, err := s.engine.ImageExists(ctx, filesImage)
		if err != nil {
			return BuildResult{}, err
		}
		reuse = exists
	}
	// Reusing the files image downloads nothing, so it needs no room for one.
	if !reuse {
		// Build cache can hold the layers of removed images, so free them before measuring:
		// the cleanup after an update never runs on a host too full to build.
		s.logArkBuildCachePrune(ctx, time.Time{})
		if err := s.checkBuildDisk(stateDir); err != nil {
			return BuildResult{}, err
		}
	}
	if err := recipe.Extract(contextDir); err != nil {
		return BuildResult{}, fmt.Errorf("Error: could not write the image build files to %s: %w", contextDir, err)
	}
	// BuildKit's copy of the server files and their context upload are never reused,
	// so every attempt from here on, failed or not, ends by removing them. A files
	// build that fails after its upload leaves no files image to anchor the upload,
	// so the attempt's start anchors it too.
	defer s.logArkBuildCachePrune(ctx, attemptStart)
	if reuse {
		s.logger.Info("reusing the server files image", "tag", filesImage)
	} else if err := s.buildFilesImage(ctx, stateDir, contextDir, buildID, recipe, noCache); err != nil {
		return BuildResult{}, err
	}

	baseTag := DefaultLocalImageName + ":" + LocalBaseTagSuffix
	s.logger.Info("building base image", "tag", baseTag)
	if err := s.engine.BuildImage(ctx, ark.BuildRequest{
		Dockerfile: filepath.Join(contextDir, LocalDockerfilePath),
		Tag:        baseTag,
		Context:    contextDir,
		NoCache:    noCache,
		BuildArgs:  map[string]string{"FILES_IMAGE": filesImage},
	}); err != nil {
		return BuildResult{}, fmt.Errorf("Error: base image build failed: %w", err)
	}
	version, err := s.engine.ReadFileFromImage(ctx, baseTag, ContainerVersionPath)
	if err != nil {
		return BuildResult{}, fmt.Errorf("Error: failed to read version from base image: %w", err)
	}
	imageBuildID, err := s.engine.ReadFileFromImage(ctx, baseTag, ContainerBuildIDPath)
	if err != nil {
		return BuildResult{}, fmt.Errorf("Error: failed to read build id from base image: %w", err)
	}
	if imageBuildID != buildID {
		mismatch := fmt.Errorf("Error: built ARK build %s, but Steam reported %s; run the update again", imageBuildID, buildID)
		if reuse {
			return BuildResult{}, mismatch
		}
		// Its files are not Steam's build, so it must never be reused under this tag.
		return BuildResult{}, errors.Join(mismatch, s.engine.RemoveImage(ctx, filesImage))
	}

	image := LocalImageRef(buildID, recipe)
	s.logger.Info("building labeled image", "tag", image, "version", version)
	if err := s.engine.BuildImage(ctx, ark.BuildRequest{
		Dockerfile: filepath.Join(contextDir, LocalLabelsDockerfilePath),
		Tag:        image,
		ExtraTags:  []string{DefaultLocalImageName + ":" + version, DefaultLocalImageName + ":latest"},
		BuildArgs: map[string]string{
			"BASE_IMAGE":         baseTag,
			"ARK_SERVER_VERSION": version,
			"ARK_BUILD_ID":       buildID,
			"ARK_RECIPE_ID":      recipe.ID(),
			"ARK_RECIPE_VERSION": recipe.Version,
		},
		Context: contextDir,
	}); err != nil {
		return BuildResult{}, fmt.Errorf("Error: labeled image build failed: %w", err)
	}
	s.logger.Info("build complete", "tag", image)
	return BuildResult{Image: image, BuildID: buildID, Version: version, Built: true}, nil
}

// buildFilesImage downloads the server with SteamCMD and builds it on the base image
// as LocalFilesImageRef; the server files are in the build context only for this build.
func (s *Service) buildFilesImage(ctx context.Context, stateDir, contextDir, buildID string, recipe ResolvedRecipe, noCache bool) error {
	baseImage, err := s.ensureBaseImage(ctx, contextDir, recipe)
	if err != nil {
		return err
	}
	// The download (work/out) is moved into the context for this build only;
	// work/cache keeps the install between builds.
	arkFiles := filepath.Join(contextDir, "ark-files")
	outDir := filepath.Join(stateDir, "build", "work", "out")
	defer os.RemoveAll(outDir)
	defer os.RemoveAll(arkFiles)
	s.logger.Info("downloading the ARK server with SteamCMD", "build_id", buildID)
	if err := s.downloadServerFiles(ctx, stateDir, filepath.Join(contextDir, "files"), buildID); err != nil {
		return fmt.Errorf("Error: server files build failed: %w", err)
	}
	if err := os.Rename(outDir, arkFiles); err != nil {
		return fmt.Errorf("Error: could not move the server files into the build context: %w", err)
	}
	filesImage := LocalFilesImageRef(buildID, recipe)
	s.logger.Info("building the server files image", "tag", filesImage)
	if err := s.engine.BuildImage(ctx, ark.BuildRequest{
		Dockerfile: filepath.Join(contextDir, LocalFilesDockerfilePath),
		Tag:        filesImage,
		Context:    contextDir,
		NoCache:    noCache,
		BuildArgs:  map[string]string{"BASE_IMAGE": baseImage},
	}); err != nil {
		return fmt.Errorf("Error: server files image build failed: %w", err)
	}
	// So the later builds do not upload the server files with their context.
	if err := os.RemoveAll(arkFiles); err != nil {
		return fmt.Errorf("Error: could not remove %s: %w", arkFiles, err)
	}
	return nil
}

// downloadServerFiles downloads the server with SteamCMD in a container
// (download.sh) into stateDir/build/work/out, using work/cache.
func (s *Service) downloadServerFiles(ctx context.Context, stateDir, filesDir, buildID string) error {
	const steamcmdImage = "arkascended-steamcmd"
	workDir := filepath.Join(stateDir, "build", "work")
	stateSum := sha256.Sum256([]byte(stateDir))
	if err := s.engine.BuildImage(ctx, ark.BuildRequest{
		Dockerfile: filepath.Join(filesDir, "steamcmd.dockerfile"),
		Tag:        steamcmdImage,
		Context:    filesDir,
	}); err != nil {
		return err
	}
	// Downloaded files must end up owned by this process. Rootless engines map
	// container root to it; rootful ones need its IDs passed in.
	rootless, err := s.engine.Rootless(ctx)
	if err != nil {
		return err
	}
	user := ""
	if !rootless {
		user = fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())
	}
	if err := os.MkdirAll(filepath.Join(workDir, "cache"), 0o755); err != nil {
		return err
	}
	if err := s.seedDepotCache(ctx, filepath.Join(workDir, "cache", "depotcache")); err != nil {
		return err
	}
	_ = os.Remove(filepath.Join(workDir, "failure")) // a reason left by an earlier run
	exitCode, err := s.engine.RunContainer(ctx, ark.RunContainerRequest{
		// Named per compose directory, so a run a killed scheduler left behind is replaced.
		Name:   fmt.Sprintf("ark-steamcmd-build-%x", stateSum[:6]),
		Image:  steamcmdImage,
		Cmd:    []string{"bash", "/src/download.sh", "/work"},
		Env:    []string{"ARK_STEAM_BUILD_ID=" + buildID, "ARK_BUILD_NO_CACHE=" + envOrDefault("ARK_BUILD_NO_CACHE", "")},
		Binds:  []string{filesDir + ":/src:ro", workDir + ":/work"},
		User:   user,
		Output: s.Output,
	})
	if err != nil {
		return err
	}
	if exitCode != 0 {
		// download.sh's one-line reason, e.g. "SteamCMD download failed: state is 0x6".
		if reason, readErr := os.ReadFile(filepath.Join(workDir, "failure")); readErr == nil && len(strings.TrimSpace(string(reason))) > 0 {
			return errors.New(strings.TrimSpace(string(reason)))
		}
		return fmt.Errorf("exit code %d", exitCode)
	}
	return nil
}

// seedDepotCache fills a missing depot cache from ARK_DEPOTCACHE_SEED_IMAGE
// (default ark-server:latest), which has the installed build's manifest.
// Without it SteamCMD can only update with the 0x6 fallback.
func (s *Service) seedDepotCache(ctx context.Context, depotCache string) error {
	if _, err := os.Stat(depotCache); err == nil {
		return nil
	}
	seed := envOrDefault("ARK_DEPOTCACHE_SEED_IMAGE", DefaultLocalImageName+":latest")
	exists, err := s.engine.ImageExists(ctx, seed)
	if err != nil || !exists {
		return err
	}
	if err := s.engine.CopyFromImage(ctx, seed, "/home/ark-user/.local/share/Steam/depotcache", depotCache); err != nil {
		s.logger.Warn("could not copy the depot cache; this update may need the full validate", "image", seed, "error", err)
		return nil
	}
	s.logger.Info("seeded the SteamCMD depot cache", "image", seed)
	return nil
}

// ensureBaseImage returns recipe's base image: a local copy, else pulled from GHCR, else
// built here from base.dockerfile under the same name, so the base never depends on GHCR.
func (s *Service) ensureBaseImage(ctx context.Context, contextDir string, recipe ResolvedRecipe) (string, error) {
	ref := recipe.BaseImageRef()
	exists, err := s.engine.ImageExists(ctx, ref)
	if err != nil || exists {
		return ref, err
	}
	pullErr := s.engine.PullImage(ctx, ref)
	if pullErr == nil {
		return ref, nil
	}
	s.logger.Warn("could not pull the base image; building it locally", "image", ref, "error", pullErr)
	if err := s.engine.BuildImage(ctx, ark.BuildRequest{
		Dockerfile: filepath.Join(contextDir, "base.dockerfile"),
		Tag:        ref,
		Context:    contextDir,
	}); err != nil {
		return "", fmt.Errorf("Error: base image build failed: %w", err)
	}
	return ref, nil
}

// logArkBuildCachePrune runs pruneArkBuildCache; a failure is only a warning.
func (s *Service) logArkBuildCachePrune(ctx context.Context, since time.Time) {
	reclaimed, err := s.pruneArkBuildCache(ctx, since)
	switch {
	case err != nil:
		s.logger.Warn("could not remove the server files build cache", "error", err)
	case reclaimed > 0:
		s.logger.Info("removed the server files build cache", "reclaimed_bytes", reclaimed)
	}
}

// checkBuildDisk requires ARK_BUILD_REQUIRED_FREE_GB (default 70) GiB free at
// stateDir, minus what the SteamCMD cache in work/cache already holds.
func (s *Service) checkBuildDisk(stateDir string) error {
	raw := envOrDefault("ARK_BUILD_REQUIRED_FREE_GB", "70")
	required, err := strconv.Atoi(raw)
	if err != nil || required <= 0 {
		return fmt.Errorf("Error: ARK_BUILD_REQUIRED_FREE_GB must be a positive whole number, got %q", raw)
	}
	free, _, err := s.DiskUsage(stateDir)
	if err != nil {
		return fmt.Errorf("Error: could not check free disk in %s: %w", stateDir, err)
	}
	cacheDir := filepath.Join(stateDir, "build", "work", "cache")
	var cache int64
	err = filepath.WalkDir(cacheDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() { // WalkDir never follows symlinks
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		cache += info.Size()
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("Error: could not measure the SteamCMD cache in %s: %w", cacheDir, err)
	}
	const gib = 1 << 30
	needed := max(int64(required)*gib-cache, 0)
	if free < needed {
		return fmt.Errorf("Error: building the ARK image needs about %d GB free in %s (%d GB available, the SteamCMD cache already holds %d GB); set ARK_BUILD_REQUIRED_FREE_GB to override", (needed+gib-1)/gib, stateDir, free/gib, cache/gib)
	}
	return nil
}

// EnsureLocalImages makes each targeted service run an existing
// ark-server:<build ID>[-<recipe ID>] image and pins compose to it:
//   - ark-server or ark-server:latest: pin to ark-server:latest's build-ID tag,
//     building first if ark-server:latest doesn't exist;
//   - ark-server:<tag>: keep it; if it's missing, build it when <tag> is Steam's
//     current build with this recipe (LocalImageRef), otherwise ask for an update;
//   - any other image is an error: only locally built images are supported.
//
// Pins are applied to project in place and saved once.
func (s *Service) EnsureLocalImages(ctx context.Context, composeFile string, project *ark.ComposeProject, services []string) error {
	if project == nil || project.Project == nil || len(project.Project.Services) == 0 {
		return errors.New("Error: compose config has no services to start.")
	}
	pins := map[string]string{}
	resolve := sync.OnceValues(func() (ResolvedRecipe, error) { return s.ResolveRecipe(ctx, StateDir(composeFile)) })
	for _, name := range services {
		svc, ok := project.Project.Services[name]
		if !ok {
			continue
		}
		image, err := s.ensureServiceImage(ctx, composeFile, name, svc.Image, resolve)
		if err != nil {
			return err
		}
		if image != svc.Image {
			pins[name] = image
		}
	}
	if len(pins) == 0 {
		return nil
	}
	for name, image := range pins {
		if err := composeutil.MutateService(project.Project, name, func(svc *types.ServiceConfig) { svc.Image = image }); err != nil {
			return err
		}
		s.logger.Info("pinned service image", "service", name, "image", image)
	}
	return s.compose.SaveProject(ctx, composeFile, project)
}

// ensureServiceImage returns the ark-server:<build ID>[-<recipe ID>] image a service must run.
func (s *Service) ensureServiceImage(ctx context.Context, composeFile, service, image string, resolve func() (ResolvedRecipe, error)) (string, error) {
	repo, tag, _ := strings.Cut(strings.TrimSpace(image), ":")
	if repo != DefaultLocalImageName {
		return "", fmt.Errorf("Error: %s uses image %q; only locally built %s images are supported", service, image, DefaultLocalImageName)
	}
	if tag == "" || tag == "latest" {
		latest := DefaultLocalImageName + ":latest"
		exists, err := s.engine.ImageExists(ctx, latest)
		if err != nil {
			return "", err
		}
		if !exists {
			return s.resolveAndBuild(ctx, StateDir(composeFile), resolve)
		}
		info, err := s.InspectImageVersionInfo(ctx, latest)
		if err != nil {
			return "", err
		}
		if info.BuildID == "" {
			return "", fmt.Errorf("Error: image %s has no %s label; rebuild with: ark-cli update instance --instance %s --rollout", latest, LabelARKBuildID, service)
		}
		if info.Recipe == "" {
			return DefaultLocalImageName + ":" + info.BuildID, nil // built before recipe tags
		}
		return DefaultLocalImageName + ":" + info.BuildID + "-" + info.Recipe, nil
	}
	exists, err := s.engine.ImageExists(ctx, image)
	if err != nil || exists {
		return image, err
	}
	recipe, err := resolve()
	if err != nil {
		return "", err
	}
	steamBuildID, err := s.FetchSteamLatestBuildID(ctx, StateDir(composeFile), recipe)
	if err != nil || image != LocalImageRef(steamBuildID, recipe) {
		return "", fmt.Errorf("Error: image %s for %s is missing; run: ark-cli update instance --instance %s --rollout", image, service, service)
	}
	return s.resolveAndBuild(ctx, StateDir(composeFile), resolve)
}

func (s *Service) resolveAndBuild(ctx context.Context, stateDir string, resolve func() (ResolvedRecipe, error)) (string, error) {
	recipe, err := resolve()
	if err != nil {
		return "", err
	}
	built, err := s.BuildLocalImage(ctx, stateDir, recipe)
	return built.Image, err
}
