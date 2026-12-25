package schedule

import (
	"context"
	"slices"
	"testing"

	"pkg/ark/arktest"
)

func TestRemoveOldImages(t *testing.T) {
	var removedCalls []string
	engine := &arktest.MockEngine{
		ImageTagsFn: func(_ context.Context, repo string) (map[string]string, error) {
			if repo != LegacyImageRepo {
				t.Fatalf("repo %q", repo)
			}
			return map[string]string{"ark-scheduler:keep": "id1", "ark-scheduler:old1": "id2", "ark-scheduler:old2": "id3"}, nil
		},
		RemoveImageFn: func(_ context.Context, ref string) error {
			removedCalls = append(removedCalls, ref)
			return nil
		},
	}
	removed, err := RemoveOldImages(context.Background(), engine, "ark-scheduler:keep")
	want := []string{"ark-scheduler:old1", "ark-scheduler:old2"}
	if err != nil || !slices.Equal(removed, want) || !slices.Equal(removedCalls, want) {
		t.Fatalf("removed %v calls %v err %v", removed, removedCalls, err)
	}
}
