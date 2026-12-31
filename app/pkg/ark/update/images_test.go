package update

import (
	"context"
	"errors"
	"fmt"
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

// fakeImages is a local image store: repository -> tag reference -> image ID.
type fakeImages struct {
	tags      map[string]map[string]string
	labels    map[string]map[string]string // image reference -> labels
	inUse     map[string]bool              // image IDs a container uses
	inUseErr  error
	pruneErr  error
	listed    []string
	removedID []string
}

func (f *fakeImages) engine() *arktest.MockEngine {
	return &arktest.MockEngine{
		ImageLabelsFn: func(_ context.Context, ref string) (map[string]string, error) {
			if l, ok := f.labels[ref]; ok {
				return l, nil
			}
			return nil, fmt.Errorf("image %q: %w", ref, ark.ErrNotFound)
		},
		ImageTagsFn: func(_ context.Context, repo string) (map[string]string, error) {
			f.listed = append(f.listed, repo)
			out := map[string]string{}
			for ref, id := range f.tags[repo] {
				out[ref] = id
			}
			return out, nil
		},
		RemoveImageFn: func(_ context.Context, ref string) error {
			for repo, tags := range f.tags {
				id, ok := tags[ref]
				if !ok {
					continue
				}
				last := true
				for other, otherID := range tags {
					if other != ref && otherID == id {
						last = false
					}
				}
				if last && f.inUse[id] {
					return fmt.Errorf("image %q: %w", ref, ark.ErrConflict)
				}
				delete(f.tags[repo], ref)
				f.removedID = append(f.removedID, id)
				return nil
			}
			return fmt.Errorf("image %q: %w", ref, ark.ErrNotFound)
		},
		ImagesInUseFn:   func(context.Context) (map[string]bool, error) { return f.inUse, f.inUseErr },
		PruneDanglingFn: func(context.Context) error { return f.pruneErr },
	}
}

const filesRepo = FilesImageRepo
const baseRepo = arkcontainer.BaseImageRepo

var currentBase = testRecipe.BaseImageRef()

func arkLabels(buildID string) map[string]string {
	return map[string]string{"io.ark.server.build_id": buildID}
}

func TestRemoveOldImagesKeepsTheFilesImageOfEachKeptBuild(t *testing.T) {
	files200 := LocalFilesImageRef("200", testRecipe)
	files100 := LocalFilesImageRef("100", testRecipe)
	f := &fakeImages{
		tags: map[string]map[string]string{
			"ark-server": {
				"ark-server:latest": "new", "ark-server:98.6": "new", "ark-server:200": "new",
				"ark-server:98.5": "old", "ark-server:100": "old",
			},
			filesRepo: {
				files200: "f200", filesRepo + ":200-0123456789ab": "f200other", files100: "f100",
				filesRepo + ":200": "f200old", filesRepo + ":latest": "f200old",
			},
			baseRepo: {currentBase: "bnew", baseRepo + ":0123456789ab": "bold"},
		},
		labels: map[string]map[string]string{"ark-server:latest": arkLabels("200")},
	}
	removed, err := testService(f.engine()).RemoveOldImages(context.Background(), []string{"ark-server"}, &testRecipe)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"ark-server:100", "ark-server:98.5"}
	want = append(want, slices.Sorted(slices.Values([]string{
		files100, filesRepo + ":200", filesRepo + ":200-0123456789ab", filesRepo + ":latest",
	}))...)
	want = append(want, baseRepo+":0123456789ab")
	if !slices.Equal(removed, want) {
		t.Fatalf("removed %v, want %v", removed, want)
	}
	if len(f.tags["ark-server"]) != 3 || len(f.tags[filesRepo]) != 1 || f.tags[filesRepo][files200] != "f200" || len(f.tags[baseRepo]) != 1 {
		t.Fatalf("current images must stay, left: %v", f.tags)
	}

	// Two kept builds: the files image of each stays.
	f = &fakeImages{
		tags: map[string]map[string]string{
			"ark-server": {"ark-server:200-r": "new", "ark-server:100-r": "old"},
			filesRepo:    {files200: "f200", files100: "f100", filesRepo + ":latest": "fstale"},
		},
		labels: map[string]map[string]string{"ark-server:200-r": arkLabels("200"), "ark-server:100-r": arkLabels("100")},
	}
	removed, err = testService(f.engine()).RemoveOldImages(context.Background(), []string{"ark-server:200-r", "ark-server:100-r"}, &testRecipe)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(removed, []string{filesRepo + ":latest"}) || len(f.tags[filesRepo]) != 2 {
		t.Fatalf("both kept builds' files images must stay, removed %v, left %v", removed, f.tags[filesRepo])
	}
}

func TestRemoveOldImagesKeepsImagesAContainerUses(t *testing.T) {
	// An instance not restarted yet, or another compose project's stopped container,
	// still uses the old image: none of its tags are removed.
	f := &fakeImages{
		tags: map[string]map[string]string{
			"arkserver/arkascended-server": {
				"arkserver/arkascended-server:200": "new",
				"arkserver/arkascended-server:100": "old", "arkserver/arkascended-server:98.5": "old",
			},
		},
		labels: map[string]map[string]string{"arkserver/arkascended-server:200": arkLabels("200")},
		inUse:  map[string]bool{"old": true},
	}
	removed, err := testService(f.engine()).RemoveOldImages(context.Background(), []string{"docker.io/arkserver/arkascended-server:200"}, &testRecipe)
	if err != nil {
		t.Fatalf("an image in use is skipped, not an error: %v", err)
	}
	if len(removed) != 0 || len(f.tags["arkserver/arkascended-server"]) != 3 {
		t.Fatalf("expected every tag kept, removed %v, left %v", removed, f.tags)
	}
	if slices.Contains(f.removedID, "new") {
		t.Fatal("the current image must not be touched")
	}
}

func TestRemoveOldImagesRemovesNothingWhenContainersCannotBeListed(t *testing.T) {
	f := &fakeImages{
		tags:     map[string]map[string]string{"ark-server": {"ark-server:latest": "new", "ark-server:100": "old"}},
		labels:   map[string]map[string]string{"ark-server:latest": arkLabels("200")},
		inUseErr: errors.New("daemon unavailable"),
	}
	removed, err := testService(f.engine()).RemoveOldImages(context.Background(), []string{"ark-server:latest"}, &testRecipe)
	if err == nil || len(removed) != 0 || len(f.tags["ark-server"]) != 2 {
		t.Fatalf("expected an error and nothing removed, got removed %v, err %v", removed, err)
	}
}

func TestRemoveOldImagesLeavesNonArkAndPinnedRepositoriesAlone(t *testing.T) {
	f := &fakeImages{
		tags: map[string]map[string]string{
			"nginx":      {"nginx:1.25": "a", "nginx:1.24": "b"},
			"ark-pinned": {"ark-pinned:1": "x", "ark-pinned:2": "y"},
		},
		labels: map[string]map[string]string{"nginx:1.25": {}},
	}
	removed, err := testService(f.engine()).RemoveOldImages(context.Background(),
		[]string{"nginx:1.25", "ark-pinned:2@sha256:0123"}, nil)
	// Only the build-cache prune looks up the files repository, for its anchors.
	if err != nil || len(removed) != 0 || !slices.Equal(f.listed, []string{filesRepo}) {
		t.Fatalf("expected only %s listed and nothing removed, got removed %v listed %v err %v", filesRepo, removed, f.listed, err)
	}
}

func TestRemoveOldImagesReportsPruneErrorsAfterRemoving(t *testing.T) {
	f := &fakeImages{
		tags:     map[string]map[string]string{"ark-server": {"ark-server:latest": "new", "ark-server:100": "old"}},
		labels:   map[string]map[string]string{"ark-server:latest": arkLabels("200")},
		pruneErr: errors.New("prune failed"),
	}
	removed, err := testService(f.engine()).RemoveOldImages(context.Background(), []string{"ark-server:latest"}, nil)
	if !slices.Equal(removed, []string{"ark-server:100"}) || err == nil {
		t.Fatalf("expected the removal plus the prune error, got %v, %v", removed, err)
	}
}

func TestSplitImageRef(t *testing.T) {
	cases := []struct{ ref, repo, normalized string }{
		{"ark-server", "ark-server", "ark-server:latest"},
		{"ark-server:98.6", "ark-server", "ark-server:98.6"},
		{"docker.io/arkserver/arkascended-server:200", "arkserver/arkascended-server", "arkserver/arkascended-server:200"},
		{"localhost:5000/ark-server", "localhost:5000/ark-server", "localhost:5000/ark-server:latest"},
		{"localhost:5000/ark-server:1", "localhost:5000/ark-server", "localhost:5000/ark-server:1"},
	}
	for _, c := range cases {
		repo, normalized, ok := splitImageRef(c.ref)
		if !ok || repo != c.repo || normalized != c.normalized {
			t.Errorf("splitImageRef(%q) = %q, %q, %v; want %q, %q", c.ref, repo, normalized, ok, c.repo, c.normalized)
		}
	}
	if repo, _, ok := splitImageRef("ark-server:1@sha256:abc"); ok || repo != "ark-server" {
		t.Errorf("digest ref: got repo %q ok %v", repo, ok)
	}
}

// fakeBuildCache is a daemon's build cache that, like Docker, refuses to prune a
// record while one built on it exists.
type fakeBuildCache struct {
	records    []ark.BuildCacheRecord
	filesImage map[string]time.Time // files image reference -> creation time
	listErr    error
	pruneErr   map[string]error
	pruned     []string
}

func (f *fakeBuildCache) engine() *arktest.MockEngine {
	return &arktest.MockEngine{
		BuildCacheRecordsFn: func(context.Context) ([]ark.BuildCacheRecord, error) { return f.records, f.listErr },
		ImageTagsFn: func(_ context.Context, repo string) (map[string]string, error) {
			out := map[string]string{}
			for ref := range f.filesImage {
				if repo == filesRepo {
					out[ref] = "id-" + ref
				}
			}
			return out, nil
		},
		ImageCreatedFn: func(_ context.Context, ref string) (time.Time, error) {
			created, ok := f.filesImage[ref]
			if !ok || created.IsZero() {
				return time.Time{}, fmt.Errorf("image %q: %w", ref, ark.ErrNotFound)
			}
			return created, nil
		},
		PruneBuildCacheRecordFn: func(_ context.Context, id string) (int64, error) {
			if err := f.pruneErr[id]; err != nil {
				return 0, err
			}
			for _, r := range f.records {
				if slices.Contains(r.Parents, id) && !slices.Contains(f.pruned, r.ID) {
					return 0, fmt.Errorf("record %s has child %s", id, r.ID)
				}
			}
			i := slices.IndexFunc(f.records, func(r ark.BuildCacheRecord) bool { return r.ID == id })
			if i < 0 || slices.Contains(f.pruned, id) {
				return 0, nil
			}
			f.pruned = append(f.pruned, id)
			return f.records[i].Size, nil
		},
	}
}

// TestArkDockerfileStepsAreRecognizable: underOtherSteps takes a step without these names for
// another project's, so the layers it is built on would stay on disk.
func TestArkDockerfileStepsAreRecognizable(t *testing.T) {
	for _, name := range []string{"dockerfile", "dockerfile.files", "dockerfile.labels"} {
		data, err := os.ReadFile(filepath.Join("../../../../container", name))
		if err != nil {
			t.Fatal(err)
		}
		for line := range strings.Lines(strings.ReplaceAll(string(data), "\\\n", " ")) {
			instruction, _, _ := strings.Cut(line, " ")
			if slices.Contains([]string{"RUN", "COPY", "ADD", "WORKDIR"}, instruction) &&
				!strings.Contains(line, "ark-user") && !strings.Contains(line, "ark-files/") {
				t.Errorf("%s: step names neither ark-user nor ark-files/: %s", name, line)
			}
		}
	}
}

func TestPruneArkBuildCacheSelectsOnlyArkRecords(t *testing.T) {
	const gib = int64(1) << 30
	now := time.Now()
	built := now.Add(-time.Hour)
	filesImage := map[string]time.Time{LocalFilesImageRef("200", testRecipe): built}
	rec := func(id, desc string, size int64, created time.Time, parents ...string) ark.BuildCacheRecord {
		return ark.BuildCacheRecord{ID: id, Description: desc, Size: size, CreatedAt: created, Parents: parents}
	}
	httpCtx := "http url http://build-context-x"
	copyCtx := "copy /context /"
	run := func(t *testing.T, f *fakeBuildCache, since time.Time) (int64, error) {
		t.Helper()
		return testService(f.engine()).pruneArkBuildCache(context.Background(), since)
	}

	t.Run("ark records and their children, children first", func(t *testing.T) {
		f := &fakeBuildCache{filesImage: filesImage, records: []ark.BuildCacheRecord{
			rec("files", "[2/8] COPY ark-files/layers/0 /opt/ark", 3*gib, built.Add(-time.Minute)),
			rec("http", httpCtx, 12*gib, built.Add(-3*time.Minute)),
			rec("child", "[3/8] RUN chmod", 5, built, "files"),
			rec("copy", copyCtx, 12*gib, built.Add(-3*time.Minute)),
			rec("other", "[1/2] RUN true", 7, built),
		}}
		reclaimed, err := run(t, f, time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(slices.Sorted(slices.Values(f.pruned)), []string{"child", "copy", "files", "http"}) {
			t.Fatalf("pruned %v", f.pruned)
		}
		if slices.Index(f.pruned, "child") > slices.Index(f.pruned, "files") {
			t.Fatalf("child pruned after its parent: %v", f.pruned)
		}
		if reclaimed != 27*gib+5 {
			t.Fatalf("reclaimed %d", reclaimed)
		}
	})

	t.Run("context records outside the rules stay", func(t *testing.T) {
		inUse := rec("inuse", httpCtx, 12*gib, built.Add(-3*time.Minute))
		inUse.InUse = true
		f := &fakeBuildCache{filesImage: filesImage, records: []ark.BuildCacheRecord{
			rec("old", httpCtx, 2*gib, built.Add(-2*time.Hour)),
			rec("small", copyCtx, 100<<20, built.Add(-3*time.Minute)),
			inUse,
			rec("text", "[1/3] COPY context /src", 12*gib, built.Add(-3*time.Minute)),
		}}
		if _, err := run(t, f, time.Time{}); err != nil || len(f.pruned) != 0 {
			t.Fatalf("pruned %v, err %v", f.pruned, err)
		}
	})

	t.Run("no files image and no since: only ark-files records", func(t *testing.T) {
		f := &fakeBuildCache{records: []ark.BuildCacheRecord{
			rec("files", "COPY ark-files/layers/1", 1, now),
			rec("child", "RUN x", 1, now, "files"),
			rec("http", httpCtx, 12*gib, now.Add(-time.Minute)),
		}}
		if _, err := run(t, f, time.Time{}); err != nil || !slices.Equal(f.pruned, []string{"child", "files"}) {
			t.Fatalf("pruned %v, err %v", f.pruned, err)
		}
	})

	t.Run("since anchors the attempt", func(t *testing.T) {
		f := &fakeBuildCache{records: []ark.BuildCacheRecord{rec("http", httpCtx, 12*gib, now.Add(-8*time.Minute))}}
		if _, err := run(t, f, now.Add(-10*time.Minute)); err != nil || !slices.Equal(f.pruned, []string{"http"}) {
			t.Fatalf("pruned %v, err %v", f.pruned, err)
		}
	})

	t.Run("a files image without a creation time anchors nothing", func(t *testing.T) {
		f := &fakeBuildCache{
			filesImage: map[string]time.Time{LocalFilesImageRef("100", testRecipe): {}, LocalFilesImageRef("200", testRecipe): built},
			records: []ark.BuildCacheRecord{
				rec("http", httpCtx, 12*gib, built.Add(-3*time.Minute)),
				rec("files", "COPY ark-files/x", 1, built),
			},
		}
		if _, err := run(t, f, time.Time{}); err != nil || !slices.Equal(slices.Sorted(slices.Values(f.pruned)), []string{"files", "http"}) {
			t.Fatalf("pruned %v, err %v", f.pruned, err)
		}
	})

	t.Run("records of local images go, except under another project's step", func(t *testing.T) {
		const local = "from local "
		old := now.Add(-30 * 24 * time.Hour)
		inUse := rec("inuse", local, 0, old)
		inUse.InUse = true
		f := &fakeBuildCache{records: []ark.BuildCacheRecord{
			rec("removed-0", local, 0, old),
			rec("removed-1", local, 0, old, "removed-0"),
			rec("base", local, 0, old),
			rec("arks", local, 0, old, "base"),
			rec("arks-step", "[runtime 3/3] COPY --chown=ark-user:ark-user scripts/runtime /home/ark-user/scripts/runtime", 9, old, "arks"),
			rec("others", local, 0, old, "base"),
			rec("others-step", "[2/2] RUN make", 9, old, "others"),
			inUse,
		}}
		if _, err := run(t, f, time.Time{}); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(f.pruned, []string{"removed-1", "removed-0", "arks-step", "arks"}) {
			t.Fatalf("pruned %v", f.pruned)
		}
	})

	t.Run("errors return what was reclaimed", func(t *testing.T) {
		f := &fakeBuildCache{listErr: errors.New("daemon down")}
		if n, err := run(t, f, time.Time{}); err == nil || n != 0 {
			t.Fatalf("list error: reclaimed %d, err %v", n, err)
		}
		f = &fakeBuildCache{
			records: []ark.BuildCacheRecord{
				rec("files", "COPY ark-files/x", 10, now),
				rec("child", "RUN x", 3, now, "files"),
			},
			pruneErr: map[string]error{"files": errors.New("prune failed")},
		}
		if n, err := run(t, f, time.Time{}); err == nil || n != 3 {
			t.Fatalf("prune error: reclaimed %d, err %v", n, err)
		}
	})
}
