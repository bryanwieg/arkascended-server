package ark

import (
	"cmp"
	"fmt"
	"regexp"
	"strconv"
)

// Version is a released X.Y.Z version of ark-cli or of a recipe.
type Version struct{ Major, Minor, Patch int }

const versionComponent = `(0|[1-9][0-9]*)`

var versionPattern = regexp.MustCompile(`^` + versionComponent + `\.` + versionComponent + `\.` + versionComponent + `$`)

// ParseVersion accepts only X.Y.Z without leading zeros; "dev" is an error.
func ParseVersion(s string) (Version, error) {
	match := versionPattern.FindStringSubmatch(s)
	if match == nil {
		return Version{}, fmt.Errorf("invalid version %q, expected X.Y.Z without leading zeros", s)
	}
	var parts [3]int
	for i, component := range match[1:] {
		value, err := strconv.Atoi(component)
		if err != nil {
			return Version{}, fmt.Errorf("invalid version %q: %w", s, err)
		}
		parts[i] = value
	}
	return Version{Major: parts[0], Minor: parts[1], Patch: parts[2]}, nil
}

func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// Compare returns -1, 0 or 1 as v is older than, equal to or newer than other.
func (v Version) Compare(other Version) int {
	return cmp.Or(cmp.Compare(v.Major, other.Major), cmp.Compare(v.Minor, other.Minor), cmp.Compare(v.Patch, other.Patch))
}
