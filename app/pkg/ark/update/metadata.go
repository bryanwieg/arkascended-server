package update

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

const (
	LabelOCIImageVersion  = "org.opencontainers.image.version"
	LabelOCIImageDesc     = "org.opencontainers.image.description"
	LabelARKBuildID       = "io.ark.server.build_id"
	LabelARKVersion       = "io.ark.server.version"
	LabelARKRecipe        = "io.ark.recipe"
	LabelARKRecipeVersion = "io.ark.recipe.version"

	ContainerVersionPath      = "/home/ark-user/ARK_SERVER_VERSION"
	ContainerBuildIDPath      = "/home/ark-user/ARK_SERVER_BUILDID"
	LocalDockerfilePath       = "dockerfile"
	LocalFilesDockerfilePath  = "dockerfile.files"
	LocalLabelsDockerfilePath = "dockerfile.labels"
	DefaultLocalImageName     = "ark-server"
	LocalBaseTagSuffix        = "base"
)

// InspectImageVersionInfo reads version metadata from image labels.
func (s *Service) InspectImageVersionInfo(ctx context.Context, image string) (ImageVersionInfo, error) {
	if s.engine == nil {
		return ImageVersionInfo{Image: image}, fmt.Errorf("engine not initialized")
	}
	labels, err := s.engine.ImageLabels(ctx, image)
	if err != nil {
		return ImageVersionInfo{Image: image}, err
	}
	version := strings.TrimSpace(FirstNonEmpty(labels[LabelARKVersion], labels[LabelOCIImageVersion]))
	buildID := strings.TrimSpace(labels[LabelARKBuildID])
	if buildID == "" {
		buildID = ExtractBuildIDFromDescription(labels[LabelOCIImageDesc])
	}
	info := ImageVersionInfo{
		Image:         image,
		Version:       version,
		BuildID:       buildID,
		Recipe:        strings.TrimSpace(labels[LabelARKRecipe]),
		RecipeVersion: strings.TrimSpace(labels[LabelARKRecipeVersion]),
	}
	return info, nil
}

// ExtractBuildIDFromDescription extracts a build ID from an OCI description label.
func ExtractBuildIDFromDescription(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	match := regexp.MustCompile(`(?i)build\s*id\s*:\s*([0-9]+)`).FindStringSubmatch(trimmed)
	if len(match) < 2 {
		return ""
	}
	return match[1]
}

// FirstNonEmpty returns the first non-whitespace string from the arguments.
func FirstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

// LocalImageRef returns the tag ark-cli builds for an ARK build with recipe.
func LocalImageRef(buildID string, recipe ResolvedRecipe) string {
	return DefaultLocalImageName + ":" + buildID + "-" + recipe.ID()
}

// LocalFilesImageRef returns the tag of the server files image ark-cli builds for an
// ARK build with recipe's files recipe.
func LocalFilesImageRef(buildID string, recipe ResolvedRecipe) string {
	return FilesImageRepo + ":" + buildID + "-" + recipe.FilesID()
}
