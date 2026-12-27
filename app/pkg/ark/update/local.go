package update

import (
	"context"
	"errors"
	"fmt"

	"pkg/ark"
)

// CheckLocalUpdate checks a local image for available updates against recipe and the latest Steam build.
func (s *Service) CheckLocalUpdate(ctx context.Context, stateDir, image string, recipe ResolvedRecipe) (LocalCheckResult, error) {
	result := LocalCheckResult{Image: image, Recipe: recipe}

	info, err := s.InspectImageVersionInfo(ctx, image)
	if err != nil {
		result.CheckFailed = true
		result.Message = fmt.Sprintf("failed to inspect image: %v", err)
		return result, nil
	}
	result.CurrentVersion = info.Version
	result.CurrentBuildID = info.BuildID

	if result.CurrentBuildID == "" {
		result.CheckFailed = true
		result.Message = "local image build id label missing"
		return result, nil
	}

	latestBuildID, err := s.FetchSteamLatestBuildID(ctx, stateDir, recipe)
	if err != nil {
		result.CheckFailed = true
		result.Message = fmt.Sprintf("steam build id check failed: %v", err)
		return result, nil
	}
	result.LatestBuildID = latestBuildID

	if info.BuildID != latestBuildID && hasNewerRecipe(info, recipe) {
		ownRecipe, err := s.resolveRecipeVersion(ctx, stateDir, info.RecipeVersion)
		return withOwnRecipe(result, ownRecipe, err), nil
	}
	result.UpdateAvailable, result.Message = compareLocalImage(info, latestBuildID, recipe)
	return result, nil
}

// withOwnRecipe completes the check of an image that has a newer ARK build and a
// newer recipe than the resolved one; err is why that recipe cannot be used.
func withOwnRecipe(result LocalCheckResult, ownRecipe ResolvedRecipe, err error) LocalCheckResult {
	switch {
	case errors.Is(err, ErrCLITooOld):
		result.Blocked = true
		result.Message = fmt.Sprintf("update available, but %v; run 'ark-cli update cli'", err)
	case err != nil:
		result.CheckFailed = true
		result.Message = fmt.Sprintf("image recipe lookup failed: %v", err)
	default:
		result.UpdateAvailable = true
		result.Recipe = ownRecipe
		result.Message = "update available with the image's own recipe " + ownRecipe.Version
	}
	return result
}

// hasNewerRecipe is false when either version is not X.Y.Z: dev and missing versions have no order.
func hasNewerRecipe(info ImageVersionInfo, recipe ResolvedRecipe) bool {
	installed, installedErr := ark.ParseVersion(info.RecipeVersion)
	resolved, resolvedErr := ark.ParseVersion(recipe.Version)
	return installedErr == nil && resolvedErr == nil && installed.Compare(resolved) > 0
}

func compareLocalImage(info ImageVersionInfo, latestBuildID string, recipe ResolvedRecipe) (updateAvailable bool, message string) {
	switch {
	case info.BuildID == latestBuildID && hasNewerRecipe(info, recipe):
		return false, fmt.Sprintf("local image is up to date; its recipe %s is newer than recipe %s", info.RecipeVersion, recipe.Version)
	case info.Recipe != recipe.ID():
		return true, fmt.Sprintf("image recipe changed from %s to %s", displayRecipeVersion(info.RecipeVersion), recipe.Version)
	case info.BuildID != latestBuildID:
		return true, "update available"
	default:
		return false, "local image is up to date"
	}
}

func displayRecipeVersion(version string) string {
	if _, err := ark.ParseVersion(version); err != nil && version != "dev" {
		return "unknown"
	}
	return version
}

// PlanLocalUpdate maps a local check result to a plan row.
func PlanLocalUpdate(instance, image string, check LocalCheckResult) PlanRow {
	row := PlanRow{
		Instance:       instance,
		CurrentImage:   image,
		CurrentVersion: check.CurrentVersion,
		TargetBuildID:  check.LatestBuildID,
		Action:         ActionSkip,
		Message:        check.Message,
		Recipe:         check.Recipe,
	}
	if row.Message == "" {
		row.Message = "local image is up to date"
	}
	if check.CheckFailed {
		row.Action = ActionWarn
		return row
	}
	if check.Blocked {
		row.Action = ActionBlocked
	}
	if check.UpdateAvailable {
		row.Action = ActionUpdate
		if row.Message == "" {
			row.Message = "local rebuild available"
		}
	}
	return row
}
