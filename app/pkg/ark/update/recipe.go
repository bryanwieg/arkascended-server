package update

import (
	"context"

	arkcontainer "ark-container"
)

// ResolvedRecipe is the recipe one command run checks, builds and cleans up with.
type ResolvedRecipe struct {
	*arkcontainer.Recipe
	Version string // X.Y.Z of the recipe image, or dev for ARK_RECIPE
}

// ResolveRecipe returns the recipe to build server images from.
func (s *Service) ResolveRecipe(ctx context.Context, stateDir string) (ResolvedRecipe, error) {
	return ResolvedRecipe{Recipe: &arkcontainer.Recipe{}, Version: "dev"}, nil
}
