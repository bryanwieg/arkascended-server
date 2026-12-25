package schedule

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"

	"pkg/ark"
)

const (
	// ImageRepo is where each ark-cli release publishes the image the scheduler runs.
	ImageRepo = "ghcr.io/bryanwieg/ark-cli"
	// LegacyImageRepo is the local repository of the scheduler images older ark-cli versions built.
	LegacyImageRepo = "ark-scheduler"
)

// ImageRef returns the published image of cliVersion's major.
func ImageRef(cliVersion ark.Version) string {
	return ImageRepo + ":" + strconv.Itoa(cliVersion.Major)
}

// RemoveOldImages removes the local ark-scheduler images older ark-cli versions built, except keep; returns the
// removed refs (errors are joined).
func RemoveOldImages(ctx context.Context, engine ark.ContainerEngine, keep string) ([]string, error) {
	tags, err := engine.ImageTags(ctx, LegacyImageRepo)
	if err != nil {
		return nil, fmt.Errorf("Error: list %s images: %w", LegacyImageRepo, err)
	}
	refs := make([]string, 0, len(tags))
	for ref := range tags {
		if ref != keep {
			refs = append(refs, ref)
		}
	}
	sort.Strings(refs)
	var removed []string
	var errs []error
	for _, ref := range refs {
		if err := engine.RemoveImage(ctx, ref); err != nil {
			errs = append(errs, fmt.Errorf("remove %s: %w", ref, err))
			continue
		}
		removed = append(removed, ref)
	}
	return removed, errors.Join(errs...)
}
