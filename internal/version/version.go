package version

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/myerscode/ship/internal/support/logger"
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
	// SemVer 2.0 grammar: no leading zeros in numeric parts or numeric pre-release identifiers.
	semverRegex = regexp.MustCompile(`^v?(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)` +
		`(?:-((?:0|[1-9]\d*|\d*[A-Za-z-][0-9A-Za-z-]*)(?:\.(?:0|[1-9]\d*|\d*[A-Za-z-][0-9A-Za-z-]*))*))?` +
		`(?:\+([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$`)
)

// Parse parses a version string into a Version struct
func Parse(versionStr string) (*Version, error) {
	matches := semverRegex.FindStringSubmatch(versionStr)
	if matches == nil {
		return nil, fmt.Errorf("invalid semantic version: %s", versionStr)
	}

	major, err := strconv.Atoi(matches[1])
	if err != nil {
		logger.Debug("Ignoring a version whose number does not fit an int", "version", versionStr)
		return nil, fmt.Errorf("invalid major version: %s", matches[1])
	}

	minor, err := strconv.Atoi(matches[2])
	if err != nil {
		logger.Debug("Ignoring a version whose number does not fit an int", "version", versionStr)
		return nil, fmt.Errorf("invalid minor version: %s", matches[2])
	}

	patch, err := strconv.Atoi(matches[3])
	if err != nil {
		logger.Debug("Ignoring a version whose number does not fit an int", "version", versionStr)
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

// ErrOverflow means a bump would exceed the largest representable version number.
var ErrOverflow = errors.New("version number overflows")

// Bump creates a new version with the specified bump type. It fails with ErrOverflow
// instead of wrapping to a negative number.
func (v *Version) Bump(bumpType string) (*Version, error) {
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
		if v.Major == math.MaxInt {
			return nil, fmt.Errorf("cannot bump major of %s: %w", v, ErrOverflow)
		}
		newVersion.Major++
		newVersion.Minor = 0
		newVersion.Patch = 0
	case BumpMinor:
		if v.Minor == math.MaxInt {
			return nil, fmt.Errorf("cannot bump minor of %s: %w", v, ErrOverflow)
		}
		newVersion.Minor++
		newVersion.Patch = 0
	case BumpPatch:
		if v.Patch == math.MaxInt {
			return nil, fmt.Errorf("cannot bump patch of %s: %w", v, ErrOverflow)
		}
		newVersion.Patch++
	default:
		return nil, fmt.Errorf("invalid bump type %q: must be one of major, minor, patch", bumpType)
	}

	return newVersion, nil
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
		return comparePreRelease(v.PreRelease, other.PreRelease)
	}

	return 0
}

// comparePreRelease applies semver 2.0 precedence: dot-separated identifiers are compared
// left to right, numeric ones numerically, alphanumeric ones lexically, numeric below
// alphanumeric, and a shorter set below a longer one when all preceding ones are equal.
func comparePreRelease(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		if c := compareIdentifier(as[i], bs[i]); c != 0 {
			return c
		}
	}
	switch {
	case len(as) < len(bs):
		return -1
	case len(as) > len(bs):
		return 1
	}
	return 0
}

// compareIdentifier compares two pre-release identifiers. Numeric identifiers have no length
// limit in the grammar, so they compare by digit count (the grammar forbids leading zeros) and
// then lexically instead of being converted to an integer.
func compareIdentifier(a, b string) int {
	aNum, bNum := isNumeric(a), isNumeric(b)
	switch {
	case aNum && bNum:
		if len(a) != len(b) {
			if len(a) < len(b) {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	case aNum:
		return -1
	case bNum:
		return 1
	}
	return strings.Compare(a, b)
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// IsGreaterThan returns true if v > other
func (v *Version) IsGreaterThan(other *Version) bool {
	return v.Compare(other) > 0
}

// IsLessThan returns true if v < other
func (v *Version) IsLessThan(other *Version) bool {
	return v.Compare(other) < 0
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
