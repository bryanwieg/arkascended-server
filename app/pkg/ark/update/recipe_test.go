package update

import (
	"context"
	"os"
	"testing"

	"pkg/ark/arktest"
)

// recipeEngine holds local recipe images, given as ref to {version, min-cli}, and copies container/ out of them.
func recipeEngine(images map[string][2]string) *arktest.MockEngine {
	return &arktest.MockEngine{
		ImageTagsFn: func(context.Context, string) (map[string]string, error) {
			tags := map[string]string{}
			for ref := range images {
				tags[ref] = ref
			}
			return tags, nil
		},
		ImageLabelsFn: func(_ context.Context, ref string) (map[string]string, error) {
			return map[string]string{LabelOCIImageVersion: images[ref][0], LabelRecipeMinCLI: images[ref][1]}, nil
		},
		CopyFromImageFn: func(_ context.Context, _, _, dstPath string) error {
			return os.CopyFS(dstPath, os.DirFS("../../../../container"))
		},
	}
}

func TestResolveRecipeOfflineUsesNewestUsableLocalRecipe(t *testing.T) {
	t.Setenv(RecipeEnv, "")
	// No PullImageFn, so every pull fails.
	s := testService(recipeEngine(map[string][2]string{
		RecipeImageRepo + ":1.1.0": {"1.1.0", "1.0.0"},
		RecipeImageRepo + ":1":     {"1.2.0", "1.3.0"},
		RecipeImageRepo + ":1.5.0": {"1.5.0", "1.6.0"},
		RecipeImageRepo + ":2":     {"2.0.0", "1.0.0"},
	}))
	s.Version = "1.3.0"

	recipe, err := s.ResolveRecipe(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if recipe.Version != "1.2.0" {
		t.Fatalf("recipe version = %s, want 1.2.0", recipe.Version)
	}
}

func TestResolveRecipeOutdatedCLIUsesItsOwnVersion(t *testing.T) {
	t.Setenv(RecipeEnv, "")
	engine := recipeEngine(map[string][2]string{
		RecipeImageRepo + ":1":     {"1.1.0", "1.1.0"},
		RecipeImageRepo + ":1.0.0": {"1.0.0", "1.0.0"},
	})
	engine.PullImageFn = func(context.Context, string) error { return nil }
	s := testService(engine)
	s.Version = "1.0.0"

	recipe, err := s.ResolveRecipe(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if recipe.Version != "1.0.0" {
		t.Fatalf("recipe version = %s, want 1.0.0", recipe.Version)
	}
}
