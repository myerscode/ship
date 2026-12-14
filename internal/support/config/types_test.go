package config

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func TestChangelogTypes_Defaults(t *testing.T) {
	viper.Reset()

	mapping := ChangelogTypes()

	assert.Equal(t, "New Features", mapping["feat"])
	assert.Equal(t, "New Features", mapping["feature"])
	assert.Equal(t, "Bug Fixes", mapping["fix"])
	assert.Equal(t, "Bug Fixes", mapping["bugfix"])
	assert.Equal(t, "Performance Improvements", mapping["perf"])
	assert.Equal(t, "Refactors", mapping["refactor"])
	assert.Equal(t, "Documentation Changes", mapping["docs"])
	assert.Equal(t, "Documentation Changes", mapping["doc"])
	assert.Equal(t, "Build System", mapping["ci"])
	assert.Equal(t, "Build System", mapping["build"])
	assert.Equal(t, "Tests", mapping["test"])
	assert.Equal(t, "Tests", mapping["tests"])
	assert.Equal(t, "Code Style Changes", mapping["style"])
	assert.Equal(t, "Chores", mapping["chore"])
	assert.Equal(t, "Other Changes", mapping["other"])
}

func TestChangelogTypes_WithOverrides(t *testing.T) {
	viper.Reset()
	viper.Set("changelog-types", map[string]string{
		"deps":        "Dependencies",
		"improvement": "New Features",
		"feat":        "Added", // override a default
	})

	mapping := ChangelogTypes()

	assert.Equal(t, "Added", mapping["feat"])
	assert.Equal(t, "Dependencies", mapping["deps"])
	assert.Equal(t, "New Features", mapping["improvement"])
	assert.Equal(t, "Bug Fixes", mapping["fix"]) // untouched default
}

func TestChangelogTypes_WithExcludes(t *testing.T) {
	viper.Reset()
	viper.Set("exclude-types", []string{"refactor", "style", "chore"})

	mapping := ChangelogTypes()

	_, hasRefactor := mapping["refactor"]
	_, hasStyle := mapping["style"]
	_, hasChore := mapping["chore"]
	assert.False(t, hasRefactor)
	assert.False(t, hasStyle)
	assert.False(t, hasChore)
	assert.Equal(t, "New Features", mapping["feat"]) // untouched
}

func TestChangelogTypes_OverrideAndExclude(t *testing.T) {
	viper.Reset()
	viper.Set("changelog-types", map[string]string{
		"deps": "Dependencies",
	})
	viper.Set("exclude-types", []string{"deps", "refactor"})

	mapping := ChangelogTypes()

	// deps added by override but then excluded
	_, hasDeps := mapping["deps"]
	assert.False(t, hasDeps)
	_, hasRefactor := mapping["refactor"]
	assert.False(t, hasRefactor)
	assert.Equal(t, "New Features", mapping["feat"])
}

func TestChangelogTypes_SkipsEmptyKeysAndValues(t *testing.T) {
	viper.Reset()
	viper.Set("changelog-types", map[string]string{
		"":     "Something",
		"docs": "",
		"ci":   "CI/CD",
	})

	mapping := ChangelogTypes()

	_, hasEmpty := mapping[""]
	assert.False(t, hasEmpty)
	assert.Equal(t, "Documentation Changes", mapping["docs"]) // empty value skipped, default preserved
	assert.Equal(t, "CI/CD", mapping["ci"])
}

func TestChangelogTypes_MultipleTypesPerHeader(t *testing.T) {
	viper.Reset()
	viper.Set("changelog-types", map[string]string{
		"deps":         "Dependencies",
		"dependencies": "Dependencies",
	})

	mapping := ChangelogTypes()

	assert.Equal(t, "Dependencies", mapping["deps"])
	assert.Equal(t, "Dependencies", mapping["dependencies"])
}

func TestBumpTypes_ExplicitEmptyOverridesDefault(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	assert.Equal(t, DefaultBumpMinor, BumpTypes().Minor)

	viper.Set("bump-minor-types", []string{})
	viper.Set("bump-patch-types", []string{"fix"})

	got := BumpTypes()
	assert.Empty(t, got.Minor)
	assert.Equal(t, []string{"fix"}, got.Patch)
	assert.Equal(t, DefaultBumpMajor, got.Major)
}
