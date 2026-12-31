package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	arkcontainer "ark-container"
	"pkg/ark"
	"pkg/ark/arktest"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func testService(engine ark.ContainerEngine) *Service {
	s := New(engine, &arktest.MockCompose{}, nil, discardLogger())
	return s
}

var testRecipe = func() ResolvedRecipe {
	recipe, err := arkcontainer.Load(os.DirFS("../../../../container"))
	if err != nil {
		panic(err)
	}
	return ResolvedRecipe{Recipe: recipe, Version: "1.2.3"}
}()

// --- Metadata tests ---

func TestInspectImageVersionInfo(t *testing.T) {
	engine := &arktest.MockEngine{
		ImageLabelsFn: func(_ context.Context, _ string) (map[string]string, error) {
			return map[string]string{
				LabelARKVersion:       "81.2",
				LabelARKBuildID:       "16491427",
				LabelARKRecipe:        "0123456789ab",
				LabelARKRecipeVersion: "1.2.3",
			}, nil
		},
	}
	s := testService(engine)
	info, err := s.InspectImageVersionInfo(context.Background(), "ark-server:latest")
	if err != nil {
		t.Fatal(err)
	}
	want := ImageVersionInfo{
		Image: "ark-server:latest", Version: "81.2", BuildID: "16491427", Recipe: "0123456789ab", RecipeVersion: "1.2.3",
	}
	if info != want {
		t.Fatalf("got %+v, want %+v", info, want)
	}
}

func TestInspectImageVersionInfoNilEngine(t *testing.T) {
	s := testService(nil)
	_, err := s.InspectImageVersionInfo(context.Background(), "ark-server:latest")
	if err == nil {
		t.Fatal("expected error for nil engine")
	}
}

func TestExtractBuildIDFromDescription(t *testing.T) {
	got := ExtractBuildIDFromDescription("ARK Server Build ID: 16491427")
	if got != "16491427" {
		t.Fatalf("got %q", got)
	}
	if ExtractBuildIDFromDescription("") != "" {
		t.Fatal("expected empty")
	}
}

// --- Local check tests ---

func TestCheckLocalUpdateDetectsNewBuildID(t *testing.T) {
	engine := &arktest.MockEngine{
		ImageLabelsFn: func(_ context.Context, _ string) (map[string]string, error) {
			return map[string]string{LabelARKVersion: "81.1", LabelARKBuildID: "100"}, nil
		},
	}
	s := testService(engine)
	t.Setenv(SteamBuildIDEnv, "200")
	result, err := s.CheckLocalUpdate(context.Background(), t.TempDir(), "ark-server:latest", testRecipe)
	if err != nil {
		t.Fatal(err)
	}
	if !result.UpdateAvailable {
		t.Fatal("expected update available")
	}
}

func TestCheckLocalUpdateDetectsRecipeChange(t *testing.T) {
	for _, tc := range []struct {
		name      string
		recipe    string
		installed string
		resolved  string
		want      bool
		message   string
	}{
		{name: "same recipe", recipe: testRecipe.ID(), installed: "1.10.0", resolved: "dev", want: false, message: "local image is up to date"},
		{name: "other recipe", recipe: "000000000000", installed: "1.2.2", resolved: "1.2.3", want: true, message: "image recipe changed from 1.2.2 to 1.2.3"},
		{name: "no recipe label", recipe: "", installed: "", resolved: "1.2.3", want: true, message: "image recipe changed from unknown to 1.2.3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			installed := tc.installed
			s := testService(&arktest.MockEngine{
				ImageLabelsFn: func(_ context.Context, _ string) (map[string]string, error) {
					return map[string]string{LabelARKBuildID: "200", LabelARKRecipe: tc.recipe, LabelARKRecipeVersion: installed}, nil
				},
			})
			t.Setenv(SteamBuildIDEnv, "200")
			resolved := ResolvedRecipe{Recipe: testRecipe.Recipe, Version: tc.resolved}
			result, err := s.CheckLocalUpdate(context.Background(), t.TempDir(), "ark-server:200", resolved)
			if err != nil {
				t.Fatal(err)
			}
			if result.UpdateAvailable != tc.want || result.Message != tc.message {
				t.Fatalf("UpdateAvailable = %v (%s), want %v (%s)", result.UpdateAvailable, result.Message, tc.want, tc.message)
			}

			// Whatever its recipe ID, an image with a newer recipe is never rebuilt with an older one.
			installed = "1.10.0"
			for latest, want := range map[string]PlanRow{
				"200": {Action: ActionSkip, Message: "local image is up to date; its recipe 1.10.0 is newer than recipe 1.2.3"},
				"201": {Action: ActionWarn, Message: "image recipe lookup failed: recipe 1.10.0: could not pull"},
			} {
				t.Setenv(SteamBuildIDEnv, latest)
				kept, err := s.CheckLocalUpdate(context.Background(), t.TempDir(), "ark-server:200", testRecipe)
				row := PlanLocalUpdate("asa1", "ark-server:200", kept)
				if err != nil || row.Action != want.Action || !strings.HasPrefix(row.Message, want.Message) || row.Recipe != testRecipe {
					t.Fatalf("Steam build %s: row %+v, err %v; want %s with %q", latest, row, err, want.Action, want.Message)
				}
			}
		})
	}
}

func TestCheckLocalUpdateMissingBuildID(t *testing.T) {
	engine := &arktest.MockEngine{
		ImageLabelsFn: func(_ context.Context, _ string) (map[string]string, error) {
			return map[string]string{LabelARKVersion: "81.1"}, nil
		},
	}
	s := testService(engine)
	result, _ := s.CheckLocalUpdate(context.Background(), t.TempDir(), "ark-server:latest", testRecipe)
	if !result.CheckFailed || !strings.Contains(result.Message, "build id label missing") {
		t.Fatalf("expected check failed, got: %+v", result)
	}
}

// --- Build tests ---

type buildRig struct {
	builds []ark.BuildRequest
	// withFiles[i]: builds[i]'s context held ark-files/ when it ran.
	withFiles []bool
	failTag   string
	runs      []ark.RunContainerRequest
	copies    []string
	copyErr   error
	removed   []string
	exists    map[string]bool
	pulls     []string
	pullErr   error
	baseID    string
	free      int64
	// steam fails the SteamCMD lookup container, which otherwise reports build 200.
	steam error
	// cache: the build cache; the files build adds its context upload and, when it
	// succeeds, its ark-files/ record.
	cache []ark.BuildCacheRecord
	// prunes: "after N builds" for each build-cache listing, then each pruned record ID.
	prunes   []string
	pruneErr error
	// pruneFrees: disk space each pruned record frees.
	pruneFrees int64
}

func (r *buildRig) service() *Service {
	s := testService(&arktest.MockEngine{
		ImageExistsFn: func(_ context.Context, image string) (bool, error) { return r.exists[image], nil },
		ImageLabelsFn: func(_ context.Context, _ string) (map[string]string, error) {
			return map[string]string{LabelARKVersion: "98.6", LabelARKBuildID: "200", LabelARKRecipe: testRecipe.ID()}, nil
		},
		PullImageFn: func(_ context.Context, ref string) error {
			r.pulls = append(r.pulls, ref)
			return r.pullErr
		},
		BuildImageFn: func(_ context.Context, req ark.BuildRequest) error {
			if isSteamLookup(req.Context) {
				return nil
			}
			r.builds = append(r.builds, req)
			_, err := os.Stat(filepath.Join(req.Context, "ark-files"))
			r.withFiles = append(r.withFiles, err == nil)
			if req.Tag == LocalFilesImageRef("200", testRecipe) {
				r.cache = append(r.cache, ark.BuildCacheRecord{ID: "upload", Description: "http url http://build-context-x", Size: 12 << 30, CreatedAt: time.Now()})
			}
			if req.Tag == r.failTag {
				return errors.New("build failed")
			}
			if req.Tag == LocalFilesImageRef("200", testRecipe) {
				r.cache = append(r.cache, ark.BuildCacheRecord{ID: "files", Description: "COPY ark-files/ /opt/ark", Size: 4096, CreatedAt: time.Now()})
			}
			return nil
		},
		ReadFileFromImageFn: func(_ context.Context, _, path string) (string, error) {
			if strings.Contains(path, "VERSION") {
				return "98.6", nil
			}
			return r.baseID, nil
		},
		RemoveImageFn: func(_ context.Context, ref string) error {
			r.removed = append(r.removed, ref)
			return nil
		},
		RunContainerFn: func(_ context.Context, req ark.RunContainerRequest) (int, error) {
			if isSteamLookup(req.Name) {
				if r.steam != nil {
					return -1, r.steam
				}
				_, err := io.WriteString(req.Output, "200\n")
				return 0, err
			}
			r.runs = append(r.runs, req)
			// download.sh's output: <work>/out/steam-client and layers/0..4.
			work := strings.TrimSuffix(req.Binds[len(req.Binds)-1], ":/work")
			return 0, os.MkdirAll(filepath.Join(work, "out", "steam-client"), 0o755)
		},
		CopyFromImageFn: func(_ context.Context, image, src, dst string) error {
			r.copies = append(r.copies, image+":"+src+" -> "+dst)
			return r.copyErr
		},
		BuildCacheRecordsFn: func(context.Context) ([]ark.BuildCacheRecord, error) {
			r.prunes = append(r.prunes, fmt.Sprintf("after %d builds", len(r.builds)))
			return r.cache, nil
		},
		PruneBuildCacheRecordFn: func(_ context.Context, id string) (int64, error) {
			if r.pruneErr != nil {
				return 0, r.pruneErr
			}
			r.prunes = append(r.prunes, id)
			r.free += r.pruneFrees
			i := slices.IndexFunc(r.cache, func(c ark.BuildCacheRecord) bool { return c.ID == id })
			return r.cache[i].Size, nil
		},
	})
	s.DiskUsage = func(string) (int64, int64, error) { return r.free, r.free, nil }
	return s
}

// isSteamLookup tells the build-ID lookup's image build (by its context) and
// container (by its name) from the build's, so the rig counts only the build's.
func isSteamLookup(nameOrContext string) bool {
	return strings.Contains(nameOrContext, "steam-build-id-")
}

func newBuildRig() *buildRig {
	return &buildRig{exists: map[string]bool{testRecipe.BaseImageRef(): true}, baseID: "200", free: 100 << 30}
}

func TestBuildLocalImageBuildsFromEmbeddedRecipe(t *testing.T) {
	r := newBuildRig()
	stateDir := t.TempDir()
	result, err := r.service().BuildLocalImage(context.Background(), stateDir, testRecipe)
	if err != nil {
		t.Fatal(err)
	}
	if result != (BuildResult{Image: LocalImageRef("200", testRecipe), BuildID: "200", Version: "98.6", Built: true}) {
		t.Fatalf("result %+v", result)
	}
	contextDir := filepath.Join(stateDir, "build", "context")
	if _, err := os.Stat(filepath.Join(contextDir, "dockerfile")); err != nil {
		t.Fatalf("recipe not extracted: %v", err)
	}
	if len(r.builds) != 4 {
		t.Fatalf("expected 4 builds (steamcmd, files, stage 1, labels), got %d", len(r.builds))
	}
	if r.builds[1].Tag != LocalFilesImageRef("200", testRecipe) || len(r.builds[1].BuildArgs) != 1 ||
		r.builds[1].BuildArgs["BASE_IMAGE"] != testRecipe.BaseImageRef() {
		t.Fatalf("files build %+v, want BASE_IMAGE only", r.builds[1])
	}
	if r.builds[2].Tag != "ark-server:base" || len(r.builds[2].BuildArgs) != 1 ||
		r.builds[2].BuildArgs["FILES_IMAGE"] != LocalFilesImageRef("200", testRecipe) {
		t.Fatalf("stage 1 build %+v, want FILES_IMAGE only", r.builds[2])
	}
	if fmt.Sprint(r.withFiles) != "[false true false false]" {
		t.Fatalf("ark-files in context per build %v, want only in the files build", r.withFiles)
	}
	labeled := r.builds[3]
	if labeled.Tag != LocalImageRef("200", testRecipe) || strings.Join(labeled.ExtraTags, ",") != "ark-server:98.6,ark-server:latest" {
		t.Fatalf("labeled build tags %q %v", labeled.Tag, labeled.ExtraTags)
	}
	if labeled.BuildArgs["BASE_IMAGE"] != "ark-server:base" || labeled.BuildArgs["ARK_BUILD_ID"] != "200" || labeled.BuildArgs["ARK_SERVER_VERSION"] != "98.6" ||
		labeled.BuildArgs["ARK_RECIPE_ID"] != testRecipe.ID() || labeled.BuildArgs["ARK_RECIPE_VERSION"] != testRecipe.Version {
		t.Fatalf("labeled build args %v", labeled.BuildArgs)
	}
	if len(r.removed) != 0 {
		t.Fatalf("removed %v, want no images", r.removed)
	}
	assertNoServerFiles(t, stateDir)

	failed := newBuildRig()
	failed.failTag = "ark-server:base"
	failedState := t.TempDir()
	cache := filepath.Join(failedState, "build", "work", "cache", "keep")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := failed.service().BuildLocalImage(context.Background(), failedState, testRecipe); err == nil {
		t.Fatal("want the stage 1 failure")
	}
	assertNoServerFiles(t, failedState)
	if _, err := os.Stat(cache); err != nil {
		t.Fatalf("work/cache must be kept: %v", err)
	}
}

func assertNoServerFiles(t *testing.T, stateDir string) {
	t.Helper()
	for _, dir := range []string{filepath.Join("context", "ark-files"), filepath.Join("work", "out")} {
		if _, err := os.Stat(filepath.Join(stateDir, "build", dir)); !os.IsNotExist(err) {
			t.Fatalf("%s must be removed, stat: %v", dir, err)
		}
	}
}

func TestBuildLocalImageGetsTheBaseImage(t *testing.T) {
	base := testRecipe.BaseImageRef()
	for _, tc := range []struct {
		name       string
		local      bool
		pullErr    error
		wantPull   bool
		wantBuilds int // base build + the steamcmd, files, stage 1 and labels builds
	}{
		{name: "local copy", local: true, wantBuilds: 4},
		{name: "pulled", wantPull: true, wantBuilds: 4},
		{name: "pull fails: built here", pullErr: errors.New("denied"), wantPull: true, wantBuilds: 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newBuildRig()
			r.exists = map[string]bool{base: tc.local}
			r.pullErr = tc.pullErr
			if _, err := r.service().BuildLocalImage(context.Background(), t.TempDir(), testRecipe); err != nil {
				t.Fatal(err)
			}
			if pulled := len(r.pulls) > 0; pulled != tc.wantPull || (pulled && r.pulls[0] != base) {
				t.Fatalf("pulls %v, want pull=%v of %s", r.pulls, tc.wantPull, base)
			}
			if len(r.builds) != tc.wantBuilds {
				t.Fatalf("got %d builds, want %d", len(r.builds), tc.wantBuilds)
			}
			if tc.wantBuilds == 5 && (r.builds[0].Tag != base || !strings.HasSuffix(r.builds[0].Dockerfile, "base.dockerfile")) {
				t.Fatalf("first build %+v, want base.dockerfile tagged %s", r.builds[0], base)
			}
			if got := r.builds[len(r.builds)-3].BuildArgs["BASE_IMAGE"]; got != base {
				t.Fatalf("files build BASE_IMAGE %q, want %s", got, base)
			}
			if got := r.builds[len(r.builds)-2].BuildArgs["FILES_IMAGE"]; got != LocalFilesImageRef("200", testRecipe) {
				t.Fatalf("stage 1 build FILES_IMAGE %q, want %s", got, LocalFilesImageRef("200", testRecipe))
			}
		})
	}
}

// TestBuildLocalImageReusesFilesImage: with the files image for Steam's build, stage 1
// is built on it with no SteamCMD run, no server files in any context and no disk check.
func TestBuildLocalImageReusesFilesImage(t *testing.T) {
	r := newBuildRig()
	r.exists[LocalFilesImageRef("200", testRecipe)] = true
	r.free = 0
	stateDir := t.TempDir()
	result, err := r.service().BuildLocalImage(context.Background(), stateDir, testRecipe)
	if err != nil {
		t.Fatal(err)
	}
	if result != (BuildResult{Image: LocalImageRef("200", testRecipe), BuildID: "200", Version: "98.6", Built: true}) {
		t.Fatalf("result %+v", result)
	}
	if len(r.runs) != 0 || len(r.builds) != 2 || fmt.Sprint(r.withFiles) != "[false false]" {
		t.Fatalf("runs %d, builds %+v, ark-files per build %v; want no SteamCMD and stage 1 + labels without ark-files", len(r.runs), r.builds, r.withFiles)
	}
	if stage1 := r.builds[0]; stage1.Tag != "ark-server:base" || len(stage1.BuildArgs) != 1 ||
		stage1.BuildArgs["FILES_IMAGE"] != LocalFilesImageRef("200", testRecipe) || stage1.NoCache {
		t.Fatalf("stage 1 build %+v, want FILES_IMAGE only, cached", stage1)
	}
	if r.builds[1].Tag != LocalImageRef("200", testRecipe) {
		t.Fatalf("labels build tag %q", r.builds[1].Tag)
	}
	assertNoServerFiles(t, stateDir)
}

// TestBuildLocalImageBuildsTheFilesImage: a missing files image or ARK_BUILD_NO_CACHE
// runs SteamCMD, builds and tags the files image, and builds stage 1 from it.
func TestBuildLocalImageBuildsTheFilesImage(t *testing.T) {
	files := LocalFilesImageRef("200", testRecipe)
	for _, tc := range []struct {
		name, noCache string
		exists        bool
	}{
		{name: "missing"},
		{name: "ARK_BUILD_NO_CACHE", noCache: "1", exists: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ARK_BUILD_NO_CACHE", tc.noCache)
			r := newBuildRig()
			r.exists[files] = tc.exists
			stateDir := t.TempDir()
			if _, err := r.service().BuildLocalImage(context.Background(), stateDir, testRecipe); err != nil {
				t.Fatal(err)
			}
			if len(r.runs) != 1 || len(r.builds) != 4 || fmt.Sprint(r.withFiles) != "[false true false false]" {
				t.Fatalf("runs %d, builds %d, ark-files per build %v; want one SteamCMD run and ark-files in the files build only", len(r.runs), len(r.builds), r.withFiles)
			}
			wantNoCache := tc.noCache != ""
			filesBuild, stage1 := r.builds[1], r.builds[2]
			if filesBuild.Tag != files || filepath.Base(filesBuild.Dockerfile) != "dockerfile.files" || filesBuild.NoCache != wantNoCache {
				t.Fatalf("files build %+v, want dockerfile.files tagged %s, NoCache=%v", filesBuild, files, wantNoCache)
			}
			if stage1.BuildArgs["FILES_IMAGE"] != files || stage1.NoCache != wantNoCache {
				t.Fatalf("stage 1 build %+v, want FILES_IMAGE=%s, NoCache=%v", stage1, files, wantNoCache)
			}
			assertNoServerFiles(t, stateDir)
		})
	}

	t.Run("files build fails", func(t *testing.T) {
		r := newBuildRig()
		r.failTag = files
		_, err := r.service().BuildLocalImage(context.Background(), t.TempDir(), testRecipe)
		if err == nil || !strings.Contains(err.Error(), "server files image build failed") {
			t.Fatalf("err = %v, want the files image build failure", err)
		}
		if len(r.builds) != 2 {
			t.Fatalf("builds %+v, want no stage 1 build after the files build failed", r.builds)
		}
	})
}

// TestBuildLocalImagePrunesArkBuildCache: an attempt that needs disk space first prunes ARK's
// build cache, and every attempt past the files step, built, reused or failed, ends by pruning it: the ark-files/ record and the
// context upload created during the attempt, not one from before it; a failed prune is a warning.
func TestBuildLocalImagePrunesArkBuildCache(t *testing.T) {
	built := BuildResult{Image: LocalImageRef("200", testRecipe), BuildID: "200", Version: "98.6", Built: true}
	const uploadAndFiles = "reclaimed_bytes=12884905984" // 12 GiB upload + 4096
	for _, tc := range []struct {
		name       string
		reuse      bool
		failTag    string
		pruneErr   error
		wantResult BuildResult
		wantErr    string
		wantPrunes string
		wantLog    string
	}{
		{name: "full build", wantResult: built, wantPrunes: "[after 0 builds after 4 builds upload files]",
			wantLog: "level=INFO msg=\"removed the server files build cache\" " + uploadAndFiles},
		{name: "reuse build", reuse: true, wantResult: built, wantPrunes: "[after 2 builds]"},
		{name: "files build fails after its upload", failTag: LocalFilesImageRef("200", testRecipe),
			wantErr: "server files image build failed: build failed", wantPrunes: "[after 0 builds after 2 builds upload]",
			wantLog: "level=INFO msg=\"removed the server files build cache\" reclaimed_bytes=12884901888"},
		{name: "stage 1 fails after the files build", failTag: "ark-server:base",
			wantErr: "base image build failed: build failed", wantPrunes: "[after 0 builds after 3 builds upload files]",
			wantLog: "level=INFO msg=\"removed the server files build cache\" " + uploadAndFiles},
		{name: "prune fails", pruneErr: errors.New("daemon gone"), wantResult: built, wantPrunes: "[after 0 builds after 4 builds]",
			wantLog: "level=WARN msg=\"could not remove the server files build cache\" error=\"daemon gone\""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newBuildRig()
			r.exists[LocalFilesImageRef("200", testRecipe)] = tc.reuse
			r.failTag, r.pruneErr = tc.failTag, tc.pruneErr
			// An unused upload from before the attempt, with no files image to anchor it, stays.
			r.cache = []ark.BuildCacheRecord{{ID: "earlier", Description: "copy /context /", Size: 12 << 30, CreatedAt: time.Now().Add(-time.Minute)}}
			s := r.service()
			var logs bytes.Buffer
			s.logger = slog.New(slog.NewTextHandler(&logs, nil))
			result, err := s.BuildLocalImage(context.Background(), t.TempDir(), testRecipe)
			if gotErr := fmt.Sprint(err); (tc.wantErr == "" && err != nil) || !strings.Contains(gotErr, tc.wantErr) {
				t.Fatalf("error %v, want %q", err, tc.wantErr)
			}
			if result != tc.wantResult {
				t.Fatalf("result %+v, want %+v", result, tc.wantResult)
			}
			if got := fmt.Sprint(r.prunes); got != tc.wantPrunes {
				t.Fatalf("prunes %s, want %s", got, tc.wantPrunes)
			}
			if tc.wantLog != "" && !strings.Contains(logs.String(), tc.wantLog) {
				t.Fatalf("logs %q, want %q", logs.String(), tc.wantLog)
			}
			if tc.wantLog == "" && strings.Contains(logs.String(), "server files build cache") {
				t.Fatalf("logs %q, want no build cache message", logs.String())
			}
		})
	}
}

// TestBuildLocalImageFreesRemovedImagesBeforeTheDiskCheck: a host too full to build recovers
// when the build cache holds the layers of removed images.
func TestBuildLocalImageFreesRemovedImagesBeforeTheDiskCheck(t *testing.T) {
	r := newBuildRig()
	r.free, r.pruneFrees = 50<<30, 72<<30
	r.cache = []ark.BuildCacheRecord{{ID: "removed", Description: "from local ", CreatedAt: time.Now().Add(-240 * time.Hour)}}
	if _, err := r.service().BuildLocalImage(context.Background(), t.TempDir(), testRecipe); err != nil {
		t.Fatal(err)
	}
}

func TestBuildLocalImageSkipsExistingBuild(t *testing.T) {
	r := newBuildRig()
	r.exists[LocalImageRef("200", testRecipe)] = true
	result, err := r.service().BuildLocalImage(context.Background(), t.TempDir(), testRecipe)
	if err != nil {
		t.Fatal(err)
	}
	if result.Built || result.Image != LocalImageRef("200", testRecipe) || result.Version != "98.6" || len(r.runs) != 0 || len(r.builds) != 0 {
		t.Fatalf("result %+v, runs %d, builds %d; want the existing image and no work", result, len(r.runs), len(r.builds))
	}
}

func TestBuildLocalImageRefusesWithoutWork(t *testing.T) {
	for _, tc := range []struct {
		name, env, want string
		cache           int64
		setup           func(*buildRig)
	}{
		{name: "low disk", want: "needs about 70 GB free", setup: func(r *buildRig) { r.free = 10 << 30 }},
		{name: "65 GiB free without cache", want: "needs about 70 GB free", setup: func(r *buildRig) { r.free = 65 << 30 }},
		{name: "65 GiB free with 20 GiB cache", cache: 20 << 30, setup: func(r *buildRig) { r.free = 65 << 30 }},
		{name: "bad disk override", env: "lots", want: "ARK_BUILD_REQUIRED_FREE_GB must be a positive whole number"},
		{name: "steam offline", want: "cannot read ARK's current build", setup: func(r *buildRig) { r.steam = errors.New("offline") }},
		{name: "steam moved on", want: "built ARK build 201, but Steam reported 200", setup: func(r *buildRig) { r.baseID = "201" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ARK_BUILD_REQUIRED_FREE_GB", tc.env)
			r := newBuildRig()
			if tc.setup != nil {
				tc.setup(r)
			}
			stateDir := t.TempDir()
			if tc.cache > 0 {
				cacheFile := filepath.Join(stateDir, "build", "work", "cache", "steamapps.bin")
				if err := os.MkdirAll(filepath.Dir(cacheFile), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(cacheFile, nil, 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.Truncate(cacheFile, tc.cache); err != nil {
					t.Fatal(err)
				}
			}
			_, err := r.service().BuildLocalImage(context.Background(), stateDir, testRecipe)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("err = %v, want the build to pass the disk check", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
			if tc.name != "steam moved on" && len(r.builds) != 0 {
				t.Fatalf("no image build expected, got %d", len(r.builds))
			}
			if tc.name == "steam moved on" && strings.Join(r.removed, ",") != LocalFilesImageRef("200", testRecipe) {
				t.Fatalf("removed %v, want the files image of the wrong build", r.removed)
			}
		})
	}
}

func TestBuildLocalImageStage1Failure(t *testing.T) {
	t.Setenv(SteamBuildIDEnv, "200") // the engine below fails every build, the lookup's too
	r := newBuildRig()
	s := r.service()
	s.engine = &arktest.MockEngine{
		BuildImageFn: func(_ context.Context, _ ark.BuildRequest) error { return errors.New("build failed") },
	}
	_, err := s.BuildLocalImage(context.Background(), t.TempDir(), testRecipe)
	if err == nil || !strings.Contains(err.Error(), "base image build failed") {
		t.Fatalf("expected base build error, got: %v", err)
	}
}

// TestBuildLocalImageReportsDownloadFailureReason: a failed download reports download.sh's
// one-line reason, and a reason left by an earlier run is never reported.
func TestBuildLocalImageReportsDownloadFailureReason(t *testing.T) {
	for _, tc := range []struct {
		name, writes, want string
	}{
		{"reason written", "SteamCMD download failed: state is 0x6\n", "server files build failed: SteamCMD download failed: state is 0x6"},
		{"no reason", "", "server files build failed: exit code 8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stateDir := t.TempDir()
			failure := filepath.Join(stateDir, "build", "work", "failure")
			if err := os.MkdirAll(filepath.Dir(failure), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(failure, []byte("stale reason from an earlier run"), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Setenv(SteamBuildIDEnv, "200") // the run below answers only as the download
			s := newBuildRig().service()
			s.engine.(*arktest.MockEngine).RunContainerFn = func(context.Context, ark.RunContainerRequest) (int, error) {
				if tc.writes != "" {
					if err := os.WriteFile(failure, []byte(tc.writes), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				return 8, nil
			}
			_, err := s.BuildLocalImage(context.Background(), stateDir, testRecipe)
			if err == nil || !strings.HasSuffix(err.Error(), tc.want) {
				t.Fatalf("got %v, want ...%q", err, tc.want)
			}
		})
	}
}

// TestBuildLocalImageRunsSteamCMDThroughEngine: the SteamCMD image and its run go through the engine with build.sh's names, binds, env and user.
func TestBuildLocalImageRunsSteamCMDThroughEngine(t *testing.T) {
	for _, tc := range []struct {
		name     string
		rootless bool
		wantUser string
	}{
		{"rootful", false, fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())},
		{"rootless", true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newBuildRig()
			s := r.service()
			s.engine.(*arktest.MockEngine).RootlessFn = func(context.Context) (bool, error) { return tc.rootless, nil }
			var output bytes.Buffer
			s.Output = &output
			stateDir := t.TempDir()
			if _, err := s.BuildLocalImage(context.Background(), stateDir, testRecipe); err != nil {
				t.Fatal(err)
			}
			filesDir := filepath.Join(stateDir, "build", "context", "files")
			workDir := filepath.Join(stateDir, "build", "work")
			if len(r.builds) != 4 || len(r.runs) != 1 {
				t.Fatalf("got %d builds and %d runs, want 4 and 1", len(r.builds), len(r.runs))
			}
			steamcmd := r.builds[0]
			if steamcmd.Tag != "arkascended-steamcmd" || steamcmd.Context != filesDir || steamcmd.Dockerfile != filepath.Join(filesDir, "steamcmd.dockerfile") {
				t.Fatalf("steamcmd build %+v", steamcmd)
			}
			sum := sha256.Sum256([]byte(stateDir))
			run := r.runs[0]
			if run.Name != "ark-steamcmd-build-"+hex.EncodeToString(sum[:])[:12] || run.Image != "arkascended-steamcmd" ||
				strings.Join(run.Cmd, " ") != "bash /src/download.sh /work" ||
				strings.Join(run.Env, " ") != "ARK_STEAM_BUILD_ID=200 ARK_BUILD_NO_CACHE=" ||
				strings.Join(run.Binds, " ") != filesDir+":/src:ro "+workDir+":/work" ||
				run.User != tc.wantUser || run.Output != &output {
				t.Fatalf("steamcmd run %+v", run)
			}
		})
	}
}

// TestBuildLocalImageSeedsDepotCache: the depot cache is seeded from the seed image only
// when there is none, and a failed copy does not fail the build.
func TestBuildLocalImageSeedsDepotCache(t *testing.T) {
	for _, tc := range []struct {
		name               string
		hasCache, hasImage bool
		copyErr            error
		wantCopy           bool
	}{
		{"no cache, seed image", false, true, nil, true},
		{"copy fails", false, true, errors.New("no such path"), true},
		{"cache exists", true, true, nil, false},
		{"no seed image", false, false, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newBuildRig()
			r.exists["ark-server:latest"] = tc.hasImage
			r.copyErr = tc.copyErr
			stateDir := t.TempDir()
			depotCache := filepath.Join(stateDir, "build", "work", "cache", "depotcache")
			if tc.hasCache {
				if err := os.MkdirAll(depotCache, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := r.service().BuildLocalImage(context.Background(), stateDir, testRecipe); err != nil {
				t.Fatal(err)
			}
			want := []string{"ark-server:latest:/home/ark-user/.local/share/Steam/depotcache -> " + depotCache}
			if !tc.wantCopy {
				want = nil
			}
			if strings.Join(r.copies, "\n") != strings.Join(want, "\n") {
				t.Fatalf("copies %v, want %v", r.copies, want)
			}
			if len(r.runs) != 1 {
				t.Fatalf("SteamCMD ran %d times, want 1", len(r.runs))
			}
		})
	}
}

// --- PlanLocalUpdate tests ---

func TestPlanLocalUpdateAvailable(t *testing.T) {
	check := LocalCheckResult{UpdateAvailable: true, Message: "update available"}
	row := PlanLocalUpdate("asa1", "ark-server:latest", check)
	if row.Action != ActionUpdate {
		t.Fatalf("expected update, got %s", row.Action)
	}
}

func TestPlanLocalUpdateCheckFailed(t *testing.T) {
	check := LocalCheckResult{CheckFailed: true, Message: "failed"}
	row := PlanLocalUpdate("asa1", "ark-server:latest", check)
	if row.Action != ActionWarn {
		t.Fatalf("expected warn, got %s", row.Action)
	}
}
