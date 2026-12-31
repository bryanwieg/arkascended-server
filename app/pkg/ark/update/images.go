package update

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	arkcontainer "ark-container"
	"pkg/ark"
)

// RemoveOldImages removes every local ARK server image except the ones keep refers
// to, ARK's build cache (pruneArkBuildCache), then dangling images. With a recipe it
// also removes every server-files image except the recipe's for a kept image's ARK
// build, and base image tags other than the recipe's. Only repositories of
// ARK images (labelled io.ark.server.build_id) are touched; other services' images
// are left alone. No tag of an image a container uses (any project, running or
// stopped) is removed. Returns the removed
// references; errors are collected so one failure doesn't stop the rest.
func (s *Service) RemoveOldImages(ctx context.Context, keep []string, recipe *ResolvedRecipe) ([]string, error) {
	repos, buildIDs := s.keptArkImages(ctx, keep)
	var errs []error
	// First: the files images' creation times anchor their builds' context uploads.
	if _, err := s.pruneArkBuildCache(ctx, time.Time{}); err != nil {
		errs = append(errs, fmt.Errorf("prune ARK build cache: %w", err))
	}
	if len(repos) == 0 {
		return nil, errors.Join(errs...)
	}
	// RemoveImage only refuses an in-use image's last tag, so check use here: otherwise
	// an image only another compose project's stopped container uses loses its other tags.
	inUse, err := s.engine.ImagesInUse(ctx)
	if err != nil {
		return nil, errors.Join(append(errs, fmt.Errorf("list images containers use: %w", err))...)
	}
	keepRefs := map[string]bool{}
	for ref, buildID := range buildIDs {
		keepRefs[ref] = true
		if recipe != nil {
			keepRefs[LocalFilesImageRef(buildID, *recipe)] = true // the next build for this ARK build starts from it
		}
	}
	if recipe != nil {
		repos = append(repos, FilesImageRepo, arkcontainer.BaseImageRepo)
		keepRefs[recipe.BaseImageRef()] = true // older base tags only untag: kept images still use their layers
	}

	var removed []string
	for _, repo := range repos {
		tags, err := s.engine.ImageTags(ctx, repo)
		if err != nil {
			errs = append(errs, fmt.Errorf("list %s images: %w", repo, err))
			continue
		}
		keepIDs := map[string]bool{}
		for ref, id := range tags {
			if keepRefs[ref] {
				keepIDs[id] = true
			}
		}
		for _, ref := range slices.Sorted(maps.Keys(tags)) {
			if keepIDs[tags[ref]] || inUse[tags[ref]] {
				continue
			}
			err := s.engine.RemoveImage(ctx, ref)
			switch {
			case err == nil:
				removed = append(removed, ref)
			case errors.Is(err, ark.ErrConflict), errors.Is(err, ark.ErrNotFound):
				// In use by a container (goes once that container is recreated) or already gone.
			default:
				errs = append(errs, err)
			}
		}
	}
	if err := s.engine.PruneDangling(ctx); err != nil {
		errs = append(errs, fmt.Errorf("prune dangling images: %w", err))
	}
	return removed, errors.Join(errs...)
}

// keptArkImages returns the repositories to clean and the ARK build ID of each ARK
// image keep refers to, by its "repo:tag" form.
func (s *Service) keptArkImages(ctx context.Context, keep []string) (repos []string, buildIDs map[string]string) {
	buildIDs = map[string]string{}
	pinned := map[string]bool{}
	for _, ref := range keep {
		repo, normalized, ok := splitImageRef(ref)
		if !ok {
			pinned[repo] = true // a digest pin can't be matched to tags; leave its repository alone
			continue
		}
		labels, err := s.engine.ImageLabels(ctx, normalized)
		buildID := labels["io.ark.server.build_id"]
		if err != nil || buildID == "" {
			continue // not an ARK image, or not pulled yet (cleaned after the next start)
		}
		buildIDs[normalized] = buildID
		if !slices.Contains(repos, repo) {
			repos = append(repos, repo)
		}
	}
	return slices.DeleteFunc(repos, func(r string) bool { return pinned[r] }), buildIDs
}

// contextAnchorWindow is how long before a files image's creation its build's
// context upload can be: Docker keeps nothing that ties an upload to its build.
const contextAnchorWindow = time.Hour

// minContextRecordSize keeps small context uploads of other projects' builds out.
const minContextRecordSize = 1 << 30

// localImagePrefix starts the description of the records BuildKit makes for the layers of
// a local image a build starts FROM. With Docker's classic image store (overlay2) the
// description doesn't name the image, the size is 0, and each record keeps its layer on
// disk after the image is removed.
const localImagePrefix = "from local "

// pruneArkBuildCache prunes ARK's build-cache records: the ark-files/ steps,
// unused context uploads of at least 1 GiB created in the hour before a local
// server-files image's creation or, when since is set, between since and now, and
// unused localImagePrefix records, except those another project's step is built on.
// Every record built on one goes with it, children first. Returns the bytes
// reclaimed, also when an error stops it.
func (s *Service) pruneArkBuildCache(ctx context.Context, since time.Time) (int64, error) {
	records, err := s.engine.BuildCacheRecords(ctx)
	if err != nil {
		return 0, err
	}
	tags, err := s.engine.ImageTags(ctx, FilesImageRepo)
	if err != nil {
		return 0, fmt.Errorf("list %s images: %w", FilesImageRepo, err)
	}
	type window struct{ from, to time.Time }
	var windows []window
	for _, ref := range slices.Sorted(maps.Keys(tags)) {
		created, err := s.engine.ImageCreated(ctx, ref)
		if err != nil {
			s.logger.Debug("files image anchors no build context", "image", ref, "error", err)
			continue
		}
		windows = append(windows, window{created.Add(-contextAnchorWindow), created})
	}
	if !since.IsZero() {
		windows = append(windows, window{since, time.Now()})
	}
	others := underOtherSteps(records)
	isArks := func(r ark.BuildCacheRecord) bool {
		if strings.HasPrefix(r.Description, localImagePrefix) {
			return !r.InUse && !others[r.ID]
		}
		if strings.Contains(r.Description, "ark-files/") {
			return true
		}
		isContext := strings.HasPrefix(r.Description, "http url http://build-context-") || r.Description == "copy /context /"
		if !isContext || r.InUse || r.Size < minContextRecordSize {
			return false
		}
		return slices.ContainsFunc(windows, func(w window) bool {
			return !r.CreatedAt.Before(w.from) && !r.CreatedAt.After(w.to)
		})
	}

	var reclaimed int64
	for _, id := range childrenFirst(records, isArks) {
		freed, err := s.engine.PruneBuildCacheRecord(ctx, id)
		if err != nil {
			return reclaimed, err
		}
		reclaimed += freed
	}
	return reclaimed, nil
}

// childrenFirst returns the IDs of the records want selects and of every record built on
// one, in an order the daemon can prune them in.
func childrenFirst(records []ark.BuildCacheRecord, want func(ark.BuildCacheRecord) bool) []string {
	children := map[string][]string{}
	for _, r := range records {
		for _, p := range r.Parents {
			children[p] = append(children[p], r.ID)
		}
	}
	// The daemon refuses to prune a record while one built on it exists, so
	// a post-order walk over children prunes every descendant before its parent.
	visited := map[string]bool{}
	var order []string
	var visit func(id string)
	visit = func(id string) {
		if visited[id] {
			return
		}
		visited[id] = true
		for _, c := range children[id] {
			visit(c)
		}
		order = append(order, id)
	}
	for _, r := range records {
		if want(r) {
			visit(r.ID)
		}
	}
	return order
}

// underOtherSteps returns the IDs of the records that a step of another project's build
// is built on, directly or not. Every step ARK builds on a local image names ark-user or
// ark-files/, except base.dockerfile's, which count as another project's.
func underOtherSteps(records []ark.BuildCacheRecord) map[string]bool {
	parents := map[string][]string{}
	for _, r := range records {
		parents[r.ID] = r.Parents
	}
	under := map[string]bool{}
	var mark func(ids []string)
	mark = func(ids []string) {
		for _, id := range ids {
			if !under[id] {
				under[id] = true
				mark(parents[id])
			}
		}
	}
	for _, r := range records {
		d := r.Description
		if !strings.HasPrefix(d, localImagePrefix) && !strings.Contains(d, "ark-user") && !strings.Contains(d, "ark-files/") {
			mark(r.Parents)
		}
	}
	return under
}

// splitImageRef returns an image reference's repository and its "repo:tag" form as
// image listings show it (no docker.io/ prefix, ":latest" when untagged). ok is false
// for digest references.
func splitImageRef(ref string) (repo, normalized string, ok bool) {
	ref = strings.TrimPrefix(strings.TrimSpace(ref), "docker.io/")
	if name, _, isDigest := strings.Cut(ref, "@"); isDigest {
		repo, _, _ := splitImageRef(name)
		return repo, "", false
	}
	if i := strings.LastIndex(ref, ":"); i > strings.LastIndex(ref, "/") {
		return ref[:i], ref, true
	}
	return ref, ref + ":latest", true
}
