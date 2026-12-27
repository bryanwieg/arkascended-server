package update

import "errors"

// ErrCLITooOld means an instance with a newer ARK build was not updated,
// because its image's recipe needs a newer ark-cli.
var ErrCLITooOld = errors.New("ark-cli is too old")

// UpdateAction describes what should happen for a plan row.
type UpdateAction string

const (
	ActionUpdate UpdateAction = "update"
	ActionSkip   UpdateAction = "skip"
	ActionWarn   UpdateAction = "warn"
	// ActionBlocked marks an instance that has a newer ARK build but needs a
	// newer ark-cli to build it.
	ActionBlocked UpdateAction = "blocked"
)

// PlanRow is a single row in the update plan table.
type PlanRow struct {
	Instance       string
	CurrentImage   string
	CurrentVersion string
	TargetBuildID  string // Steam's current build
	TargetVersion  string // known only once that build's image exists
	Action         UpdateAction
	Message        string
	Recipe         ResolvedRecipe // builds this row's update
}

// LocalCheckResult holds the result of a local image update check.
type LocalCheckResult struct {
	Image           string
	CurrentVersion  string
	CurrentBuildID  string
	LatestBuildID   string
	UpdateAvailable bool
	CheckFailed     bool
	Message         string
	Recipe          ResolvedRecipe // builds this update
	Blocked         bool           // newer ARK build, but the image's recipe needs a newer ark-cli
}

// ImageVersionInfo holds parsed version metadata from an image's labels.
type ImageVersionInfo struct {
	Image         string
	Version       string
	BuildID       string
	Recipe        string // ID of the recipe that built it; empty before recipe labels
	RecipeVersion string // unvalidated label: X.Y.Z or dev; empty before recipe version labels
}
