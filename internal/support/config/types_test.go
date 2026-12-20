package config

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func TestChangelogTypes_Defaults(t *testing.T) {
	resetViper(t)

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
	resetViper(t)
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
	resetViper(t)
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
	resetViper(t)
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
	resetViper(t)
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
	resetViper(t)
	viper.Set("changelog-types", map[string]string{
		"deps":         "Dependencies",
		"dependencies": "Dependencies",
	})

	mapping := ChangelogTypes()

	assert.Equal(t, "Dependencies", mapping["deps"])
	assert.Equal(t, "Dependencies", mapping["dependencies"])
}

func TestBumpTypes_ExplicitEmptyOverridesDefault(t *testing.T) {
	resetViper(t)

	assert.Equal(t, DefaultBumpMinor, BumpTypes().Minor)

	viper.Set("bump-minor-types", []string{})
	viper.Set("bump-patch-types", []string{"fix"})

	got := BumpTypes()
	assert.Empty(t, got.Minor)
	assert.Equal(t, []string{"fix"}, got.Patch)
	assert.Equal(t, DefaultBumpMajor, got.Major)
}

func TestStringList_AcceptsCommasAndWhitespaceFromEnvironment(t *testing.T) {
	resetViper(t)
	for input, want := range map[string][]string{
		"chore,style":        {"chore", "style"},
		"chore style":        {"chore", "style"},
		"chore, style\tdocs": {"chore", "style", "docs"},
		"  chore ,, style  ": {"chore", "style"},
		"chore":              {"chore"},
	} {
		t.Setenv("SHIP_EXCLUDE_TYPES", input)
		viper.SetEnvPrefix("SHIP")
		viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
		viper.AutomaticEnv()

		assert.Equal(t, want, StringList("exclude-types"), input)
	}
}

func TestStringList_ConfigFileListIsUnchanged(t *testing.T) {
	resetViper(t)
	viper.Set("exclude-types", []any{"chore", "a,b"})

	assert.Equal(t, []string{"chore", "a,b"}, StringList("exclude-types"))
}

func TestChangelogTypes_FromEnvironment(t *testing.T) {
	for name, input := range map[string]string{
		"json":  `{"deps":"Dependencies","ui":"UI Changes"}`,
		"pairs": "deps=Dependencies, ui=UI Changes",
	} {
		t.Run(name, func(t *testing.T) {
			resetViper(t)
			t.Setenv("SHIP_CHANGELOG_TYPES", input)
			viper.SetEnvPrefix("SHIP")
			viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
			viper.AutomaticEnv()

			mapping := ChangelogTypes()

			assert.Equal(t, "Dependencies", mapping["deps"])
			assert.Equal(t, "UI Changes", mapping["ui"])
			assert.Equal(t, "Bug Fixes", mapping["fix"])
		})
	}
}

func TestParseChangelogTypes_RejectsMalformedInput(t *testing.T) {
	for _, input := range []string{"deps", "deps=", "=Dependencies", `{"deps": 3}`, `{"deps"`} {
		_, err := ParseChangelogTypes(input)
		assert.Error(t, err, input)
	}
}

// resetViper clears viper's global state for the test and again afterwards.
func resetViper(t *testing.T) {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)
}
