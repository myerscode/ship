package version

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    *Version
		expectError bool
	}{
		{
			name:  "basic version",
			input: "1.2.3",
			expected: &Version{
				Major: 1,
				Minor: 2,
				Patch: 3,
			},
		},
		{
			name:  "version with v prefix",
			input: "v1.2.3",
			expected: &Version{
				Major: 1,
				Minor: 2,
				Patch: 3,
			},
		},
		{
			name:  "version with pre-release",
			input: "1.2.3-alpha.1",
			expected: &Version{
				Major:      1,
				Minor:      2,
				Patch:      3,
				PreRelease: "alpha.1",
			},
		},
		{
			name:  "version with build metadata",
			input: "1.2.3+build.123",
			expected: &Version{
				Major: 1,
				Minor: 2,
				Patch: 3,
				Build: "build.123",
			},
		},
		{
			name:  "version with pre-release and build",
			input: "v1.2.3-beta.2+build.456",
			expected: &Version{
				Major:      1,
				Minor:      2,
				Patch:      3,
				PreRelease: "beta.2",
				Build:      "build.456",
			},
		},
		{
			name:        "invalid version - missing patch",
			input:       "1.2",
			expectError: true,
		},
		{
			name:        "invalid version - non-numeric",
			input:       "1.2.a",
			expectError: true,
		},
		{
			name:        "invalid version - empty",
			input:       "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Parse(tt.input)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestNew(t *testing.T) {
	v := New(1, 2, 3)
	assert.Equal(t, 1, v.Major)
	assert.Equal(t, 2, v.Minor)
	assert.Equal(t, 3, v.Patch)
	assert.Empty(t, v.PreRelease)
	assert.Empty(t, v.Build)
}

func TestString(t *testing.T) {
	tests := []struct {
		name     string
		version  *Version
		expected string
	}{
		{
			name:     "basic version",
			version:  &Version{Major: 1, Minor: 2, Patch: 3},
			expected: "1.2.3",
		},
		{
			name:     "version with pre-release",
			version:  &Version{Major: 1, Minor: 2, Patch: 3, PreRelease: "alpha.1"},
			expected: "1.2.3-alpha.1",
		},
		{
			name:     "version with build",
			version:  &Version{Major: 1, Minor: 2, Patch: 3, Build: "build.123"},
			expected: "1.2.3+build.123",
		},
		{
			name:     "version with pre-release and build",
			version:  &Version{Major: 1, Minor: 2, Patch: 3, PreRelease: "beta.2", Build: "build.456"},
			expected: "1.2.3-beta.2+build.456",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.version.String())
		})
	}
}

func TestStringWithPrefix(t *testing.T) {
	v := &Version{Major: 1, Minor: 2, Patch: 3}
	assert.Equal(t, "v1.2.3", v.StringWithPrefix())
}

func TestVersion_ImplementsStringer(t *testing.T) {
	v := New(1, 2, 3)
	// fmt.Stringer interface should work with %s and %v verbs.
	// We intentionally exercise the verb path here, so staticcheck's
	// "use String() instead of fmt.Sprintf" (S1025) does not apply.
	assert.Equal(t, "1.2.3", fmt.Sprintf("%s", v)) //nolint:staticcheck // testing the %s verb via Stringer
	assert.Equal(t, "1.2.3", fmt.Sprintf("%v", v)) //nolint:staticcheck // testing the %v verb via Stringer
}

func TestBump(t *testing.T) {
	tests := []struct {
		name     string
		version  *Version
		bumpType string
		expected *Version
	}{
		{
			name:     "patch bump",
			version:  &Version{Major: 1, Minor: 2, Patch: 3},
			bumpType: BumpPatch,
			expected: &Version{Major: 1, Minor: 2, Patch: 4},
		},
		{
			name:     "minor bump",
			version:  &Version{Major: 1, Minor: 2, Patch: 3},
			bumpType: BumpMinor,
			expected: &Version{Major: 1, Minor: 3, Patch: 0},
		},
		{
			name:     "major bump",
			version:  &Version{Major: 1, Minor: 2, Patch: 3},
			bumpType: BumpMajor,
			expected: &Version{Major: 2, Minor: 0, Patch: 0},
		},
		{
			name:     "bump clears pre-release and build",
			version:  &Version{Major: 1, Minor: 2, Patch: 3, PreRelease: "alpha.1", Build: "build.123"},
			bumpType: BumpPatch,
			expected: &Version{Major: 1, Minor: 2, Patch: 4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.version.Bump(tt.bumpType)
			assert.Equal(t, tt.expected, result)
			// Ensure original version is not modified
			assert.NotEqual(t, tt.expected, tt.version)
		})
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name     string
		v1       *Version
		v2       *Version
		expected int
	}{
		{
			name:     "equal versions",
			v1:       &Version{Major: 1, Minor: 2, Patch: 3},
			v2:       &Version{Major: 1, Minor: 2, Patch: 3},
			expected: 0,
		},
		{
			name:     "v1 greater major",
			v1:       &Version{Major: 2, Minor: 0, Patch: 0},
			v2:       &Version{Major: 1, Minor: 9, Patch: 9},
			expected: 1,
		},
		{
			name:     "v1 lesser major",
			v1:       &Version{Major: 1, Minor: 9, Patch: 9},
			v2:       &Version{Major: 2, Minor: 0, Patch: 0},
			expected: -1,
		},
		{
			name:     "v1 greater minor",
			v1:       &Version{Major: 1, Minor: 3, Patch: 0},
			v2:       &Version{Major: 1, Minor: 2, Patch: 9},
			expected: 1,
		},
		{
			name:     "v1 greater patch",
			v1:       &Version{Major: 1, Minor: 2, Patch: 4},
			v2:       &Version{Major: 1, Minor: 2, Patch: 3},
			expected: 1,
		},
		{
			name:     "pre-release vs release",
			v1:       &Version{Major: 1, Minor: 2, Patch: 3, PreRelease: "alpha.1"},
			v2:       &Version{Major: 1, Minor: 2, Patch: 3},
			expected: -1,
		},
		{
			name:     "release vs pre-release",
			v1:       &Version{Major: 1, Minor: 2, Patch: 3},
			v2:       &Version{Major: 1, Minor: 2, Patch: 3, PreRelease: "alpha.1"},
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.v1.Compare(tt.v2)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestComparisonMethods(t *testing.T) {
	v1 := &Version{Major: 1, Minor: 2, Patch: 3}
	v2 := &Version{Major: 1, Minor: 2, Patch: 4}
	v3 := &Version{Major: 1, Minor: 2, Patch: 3}

	// IsGreaterThan
	assert.True(t, v2.IsGreaterThan(v1))
	assert.False(t, v1.IsGreaterThan(v2))
	assert.False(t, v1.IsGreaterThan(v3))

	// IsLessThan
	assert.True(t, v1.IsLessThan(v2))
	assert.False(t, v2.IsLessThan(v1))
	assert.False(t, v1.IsLessThan(v3))

	// IsEqual
	assert.True(t, v1.IsEqual(v3))
	assert.False(t, v1.IsEqual(v2))
}

func TestIsValid(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"valid basic version", "1.2.3", true},
		{"valid with v prefix", "v1.2.3", true},
		{"valid with pre-release", "1.2.3-alpha.1", true},
		{"valid with build", "1.2.3+build.123", true},
		{"invalid missing patch", "1.2", false},
		{"invalid non-numeric", "1.2.a", false},
		{"invalid empty", "", false},
		{"invalid format", "version-1.2.3", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, IsValid(tt.input))
		})
	}
}

func TestCompare_PreReleasePrecedence(t *testing.T) {
	// Ordered lowest to highest, from the semver 2.0 spec plus rc numeric cases.
	ordered := []string{
		"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta",
		"1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "1.0.0-rc.2", "1.0.0-rc.10", "1.0.0",
	}
	for i := range ordered {
		for j := range ordered {
			a, err := Parse(ordered[i])
			require.NoError(t, err)
			b, err := Parse(ordered[j])
			require.NoError(t, err)
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			assert.Equal(t, want, a.Compare(b), "%s vs %s", ordered[i], ordered[j])
		}
	}
}
