package changelog

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/myerscode/ship/internal/git"
)

func TestOrderedSectionNames_BuiltInsFirstThenAlphabetical(t *testing.T) {
	sections := map[string][]git.ConventionalCommit{
		"Zebra":            nil,
		"Bug Fixes":        nil,
		"Added":            nil,
		"Breaking Changes": nil,
		"New Features":     nil,
	}
	assert.Equal(t, []string{"Breaking Changes", "New Features", "Bug Fixes", "Added", "Zebra"}, orderedSectionNames(sections))
}
