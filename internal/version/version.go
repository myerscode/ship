package version

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Version represents a semantic version
type Version struct {
	Major      int
	Minor      int
	Patch      int
	PreRelease string
	Build      string
}

// Bump type constants
const (
	BumpPatch = "patch"
	BumpMinor = "minor"
	BumpMajor = "major"
)

var (
	// Semantic version regex pattern
	semverRegex = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$`)
)

// Parse parses a version string into a Version struct
func Parse(versionStr string) (*Version, error) {
	matches := semverRegex.FindStringSubmatch(versionStr)
	if matches == nil {
		return nil, fmt.Errorf("invalid semantic version: %s", versionStr)
	}

	major, err := strconv.Atoi(matches[1])
	if err != nil {
		return nil, fmt.Errorf("invalid major version: %s", matches[1])
	}

	minor, err := strconv.Atoi(matches[2])
	if err != nil {
		return nil, fmt.Errorf("invalid minor version: %s", matches[2])
	}

	patch, err := strconv.Atoi(matches[3])
	if err != nil {
		return nil, fmt.Errorf("invalid patch version: %s", matches[3])
	}

	return &Version{
		Major:      major,
		Minor:      minor,
		Patch:      patch,
		PreRelease: matches[4],
		Build:      matches[5],
	}, nil
}

// New creates a new Version with the given major, minor, and patch numbers
func New(major, minor, patch int) *Version {
	return &Version{
		Major: major,
		Minor: minor,
		Patch: patch,
	}
}

// String returns the string representation of the version.
// Implements fmt.Stringer.
func (v *Version) String() string {
	version := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)

	if v.PreRelease != "" {
		version += "-" + v.PreRelease
	}

	if v.Build != "" {
		version += "+" + v.Build
	}

	return version
}

// StringWithPrefix returns the string representation with a "v" prefix
func (v *Version) StringWithPrefix() string {
	return "v" + v.String()
}

// Bump creates a new version with the specified bump type
func (v *Version) Bump(bumpType string) *Version {
	newVersion := &Version{
		Major: v.Major,
		Minor: v.Minor,
		Patch: v.Patch,
		// Clear pre-release and build metadata on bump
		PreRelease: "",
		Build:      "",
	}

	switch bumpType {
	case BumpMajor:
		newVersion.Major++
		newVersion.Minor = 0
		newVersion.Patch = 0
	case BumpMinor:
		newVersion.Minor++
		newVersion.Patch = 0
	case BumpPatch:
		newVersion.Patch++
	}

	return newVersion
}

// Compare compares two versions. Returns:
// -1 if v < other
//
//	0 if v == other
//	1 if v > other
func (v *Version) Compare(other *Version) int {
	if v.Major != other.Major {
		if v.Major > other.Major {
			return 1
		}
		return -1
	}

	if v.Minor != other.Minor {
		if v.Minor > other.Minor {
			return 1
		}
		return -1
	}

	if v.Patch != other.Patch {
		if v.Patch > other.Patch {
			return 1
		}
		return -1
	}

	// Compare pre-release versions
	if v.PreRelease == "" && other.PreRelease != "" {
		return 1 // No pre-release is higher than pre-release
	}
	if v.PreRelease != "" && other.PreRelease == "" {
		return -1 // Pre-release is lower than no pre-release
	}
	if v.PreRelease != "" && other.PreRelease != "" {
		return strings.Compare(v.PreRelease, other.PreRelease)
	}

	return 0
}

// IsGreaterThan returns true if v > other
func (v *Version) IsGreaterThan(other *Version) bool {
	return v.Compare(other) > 0
}

// IsLessThan returns true if v < other
func (v *Version) IsLessThan(other *Version) bool {
	return v.Compare(other) < 0
}

// IsEqual returns true if v == other
func (v *Version) IsEqual(other *Version) bool {
	return v.Compare(other) == 0
}

// IsValid checks if a version string is valid semantic version
func IsValid(versionStr string) bool {
	_, err := Parse(versionStr)
	return err == nil
}

// Normalize parses a version string (handling optional "v" prefix) and returns
// the canonical string representation without prefix. If the string is not a
// valid semver, it is returned unchanged.
func Normalize(versionStr string) string {
	v, err := Parse(versionStr)
	if err != nil {
		return versionStr
	}
	return v.String()
}
