package update

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strconv"

	arkcontainer "ark-container"
	"pkg/ark"
)

const (
	// RecipeEnv names the setting that, when set, is the recipe folder to use instead of the published recipe.
	RecipeEnv = "ARK_RECIPE"
	// RecipeImageRepo is where each ark-cli release publishes its recipe.
	RecipeImageRepo = "ghcr.io/bryanwieg/ark-server-recipe"
	// LabelRecipeMinCLI is the oldest ark-cli version that can use a recipe image.
	LabelRecipeMinCLI = "io.ark.recipe.min-cli"
)

// ResolvedRecipe is the recipe one command run checks, builds and cleans up with.
type ResolvedRecipe struct {
	*arkcontainer.Recipe
	Version string // X.Y.Z of the recipe image, or dev for ARK_RECIPE
}

type recipeImage struct {
	ref     string
	version ark.Version
	minCLI  ark.Version
}

// ResolveRecipe returns the recipe in the ARK_RECIPE folder when set, else the published
// one for ark-cli's major. Each call pulls, so callers resolve once per command run.
func (s *Service) ResolveRecipe(ctx context.Context, stateDir string) (ResolvedRecipe, error) {
	if dir := os.Getenv(RecipeEnv); dir != "" {
		recipe, err := arkcontainer.Load(os.DirFS(dir))
		if err != nil {
			return ResolvedRecipe{}, fmt.Errorf("Error: cannot use %s=%s: %w", RecipeEnv, dir, err)
		}
		return ResolvedRecipe{Recipe: recipe, Version: "dev"}, nil
	}
	cliVersion, err := ark.ParseVersion(s.Version)
	if err != nil {
		return ResolvedRecipe{}, fmt.Errorf("Error: no recipe is published for ark-cli version %q; set %s to a recipe folder (the repo's container/)", s.Version, RecipeEnv)
	}
	image, err := s.selectRecipeImage(ctx, cliVersion)
	if err != nil {
		return ResolvedRecipe{}, fmt.Errorf("Error: %w", err)
	}
	recipe, err := s.loadRecipeImage(ctx, stateDir, image)
	if err != nil {
		return ResolvedRecipe{}, fmt.Errorf("Error: %w", err)
	}
	return recipe, nil
}

// resolveRecipeVersion returns exactly that published X.Y.Z version. The error is
// ErrCLITooOld when the version exists but this ark-cli cannot use it.
func (s *Service) resolveRecipeVersion(ctx context.Context, stateDir, version string) (ResolvedRecipe, error) {
	image, err := s.exactRecipeImage(ctx, version)
	if err != nil {
		return ResolvedRecipe{}, fmt.Errorf("recipe %s: %w", version, err)
	}
	cliVersion, err := ark.ParseVersion(s.Version)
	if err != nil {
		return ResolvedRecipe{}, fmt.Errorf("recipe %s: ark-cli has an %w", version, err)
	}
	if image.version.Major != cliVersion.Major || image.minCLI.Compare(cliVersion) > 0 {
		return ResolvedRecipe{}, fmt.Errorf("%w for recipe %s", ErrCLITooOld, version)
	}
	recipe, err := s.loadRecipeImage(ctx, stateDir, image)
	if err != nil {
		return ResolvedRecipe{}, fmt.Errorf("recipe %s: %w", version, err)
	}
	return recipe, nil
}

func (s *Service) exactRecipeImage(ctx context.Context, version string) (recipeImage, error) {
	ref := RecipeImageRepo + ":" + version
	pullErr := s.engine.PullImage(ctx, ref)
	if pullErr == nil {
		image, err := s.inspectRecipeImage(ctx, ref)
		if err == nil && image.version.String() != version {
			return recipeImage{}, fmt.Errorf("recipe image %s is labelled as version %s", ref, image.version)
		}
		return image, err
	}
	images, err := s.localRecipeImages(ctx)
	if err != nil {
		return recipeImage{}, fmt.Errorf("could not pull %s: %w; %w", ref, pullErr, err)
	}
	match := slices.IndexFunc(images, func(image recipeImage) bool { return image.version.String() == version })
	if match < 0 {
		return recipeImage{}, fmt.Errorf("could not pull %s: %w; no local copy has that version", ref, pullErr)
	}
	return images[match], nil
}

func (s *Service) selectRecipeImage(ctx context.Context, cliVersion ark.Version) (recipeImage, error) {
	image, err := s.pullRecipeImage(ctx, cliVersion, strconv.Itoa(cliVersion.Major))
	if err != nil || image.minCLI.Compare(cliVersion) <= 0 {
		return image, err
	}
	s.logger.Warn("the newest recipe needs a newer ark-cli, using the one released with this version; update ark-cli",
		"recipe", image.version, "needs", image.minCLI, "ark-cli", cliVersion)
	return s.pullRecipeImage(ctx, cliVersion, cliVersion.String())
}

// pullRecipeImage falls back to the newest usable local image when the pull fails.
func (s *Service) pullRecipeImage(ctx context.Context, cliVersion ark.Version, tag string) (recipeImage, error) {
	ref := RecipeImageRepo + ":" + tag
	if err := s.engine.PullImage(ctx, ref); err != nil {
		return s.newestLocalRecipeImage(ctx, cliVersion, fmt.Errorf("could not pull the recipe %s: %w", ref, err))
	}
	return s.inspectRecipeImage(ctx, ref)
}

func (s *Service) newestLocalRecipeImage(ctx context.Context, cliVersion ark.Version, pullErr error) (recipeImage, error) {
	images, err := s.localRecipeImages(ctx)
	if err != nil {
		return recipeImage{}, fmt.Errorf("%w; %w", pullErr, err)
	}
	var usable, needNewerCLI []recipeImage
	for _, image := range images {
		switch {
		case image.version.Major != cliVersion.Major:
			continue
		case image.minCLI.Compare(cliVersion) > 0:
			needNewerCLI = append(needNewerCLI, image)
		default:
			usable = append(usable, image)
		}
	}
	if len(usable) == 0 {
		return recipeImage{}, fmt.Errorf("%w; no local copy works with ark-cli %s", pullErr, cliVersion)
	}
	newest := slices.MaxFunc(usable, func(a, b recipeImage) int { return a.version.Compare(b.version) })
	s.logger.Warn("using the newest local recipe", "image", newest.ref, "version", newest.version, "error", pullErr)
	if slices.ContainsFunc(needNewerCLI, func(image recipeImage) bool { return image.version.Compare(newest.version) > 0 }) {
		s.logger.Warn("a newer local recipe needs a newer ark-cli; update ark-cli", "ark-cli", cliVersion)
	}
	return newest, nil
}

// localRecipeImages leaves out images whose version labels cannot be read.
func (s *Service) localRecipeImages(ctx context.Context) ([]recipeImage, error) {
	tags, err := s.engine.ImageTags(ctx, RecipeImageRepo)
	if err != nil {
		return nil, fmt.Errorf("could not list the local copies: %w", err)
	}
	var images []recipeImage
	for ref := range tags {
		if image, err := s.inspectRecipeImage(ctx, ref); err == nil {
			images = append(images, image)
		}
	}
	return images, nil
}

func (s *Service) inspectRecipeImage(ctx context.Context, ref string) (recipeImage, error) {
	labels, err := s.engine.ImageLabels(ctx, ref)
	if err != nil {
		return recipeImage{}, fmt.Errorf("could not inspect the recipe image %s: %w", ref, err)
	}
	version, err := ark.ParseVersion(labels[LabelOCIImageVersion])
	if err != nil {
		return recipeImage{}, fmt.Errorf("recipe image %s: label %s: %w", ref, LabelOCIImageVersion, err)
	}
	minCLI, err := ark.ParseVersion(labels[LabelRecipeMinCLI])
	if err != nil {
		return recipeImage{}, fmt.Errorf("recipe image %s: label %s: %w", ref, LabelRecipeMinCLI, err)
	}
	return recipeImage{ref: ref, version: version, minCLI: minCLI}, nil
}

func (s *Service) loadRecipeImage(ctx context.Context, stateDir string, image recipeImage) (ResolvedRecipe, error) {
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return ResolvedRecipe{}, err
	}
	// Commands and the scheduler may resolve at the same time, so each call copies to its own folder.
	dir, err := os.MkdirTemp(stateDir, "recipe-")
	if err != nil {
		return ResolvedRecipe{}, err
	}
	defer os.RemoveAll(dir)
	if err := s.engine.CopyFromImage(ctx, image.ref, "/recipe", dir); err != nil {
		return ResolvedRecipe{}, fmt.Errorf("could not copy the recipe out of %s: %w", image.ref, err)
	}
	recipe, err := arkcontainer.Load(os.DirFS(dir))
	if err != nil {
		return ResolvedRecipe{}, fmt.Errorf("recipe image %s: %w", image.ref, err)
	}
	return ResolvedRecipe{Recipe: recipe, Version: image.version.String()}, nil
}
