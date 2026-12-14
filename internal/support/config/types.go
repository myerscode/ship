package config

import (
	"github.com/spf13/viper"
)

// ChangelogType defines a group of conventional commit types that map to a single
// changelog section header.
type ChangelogType struct {
	Types  []string // commit types that belong to this group (e.g. ["feat", "feature"])
	Header string   // changelog section header (e.g. "New Features")
}

// DefaultChangelogTypes defines the built-in changelog type definitions.
var DefaultChangelogTypes = []ChangelogType{
	{Types: []string{"feat", "feature"}, Header: "New Features"},
	{Types: []string{"fix", "bugfix"}, Header: "Bug Fixes"},
	{Types: []string{"perf"}, Header: "Performance Improvements"},
	{Types: []string{"refactor"}, Header: "Refactors"},
	{Types: []string{"test", "tests"}, Header: "Tests"},
	{Types: []string{"build", "ci"}, Header: "Build System"},
	{Types: []string{"doc", "docs"}, Header: "Documentation Changes"},
	{Types: []string{"style"}, Header: "Code Style Changes"},
	{Types: []string{"chore"}, Header: "Chores"},
	{Types: []string{"other"}, Header: "Other Changes"},
}

// TypeMapping maps conventional commit type strings to changelog section headers.
type TypeMapping map[string]string

// ChangelogTypes builds the resolved type mapping from defaults, config overrides,
// and exclusions read from viper.
func ChangelogTypes() TypeMapping {
	merged := make(TypeMapping)

	// Start with defaults
	for _, ct := range DefaultChangelogTypes {
		for _, t := range ct.Types {
			merged[t] = ct.Header
		}
	}

	// Apply config overrides
	for k, v := range viper.GetStringMapString("changelog-types") {
		if k == "" || v == "" {
			continue
		}
		merged[k] = v
	}

	// Apply exclusions last
	for _, t := range viper.GetStringSlice("exclude-types") {
		delete(merged, t)
	}

	return merged
}

// BumpMapping defines which commit types trigger major, minor and patch version bumps.
// Breaking changes (! suffix or BREAKING CHANGE footer) always trigger a major bump
// regardless of this config.
type BumpMapping struct {
	Major []string // commit types that trigger a major bump
	Minor []string // commit types that trigger a minor bump
	Patch []string // commit types that trigger a patch bump
}

// DefaultBumpMajor is the default set of commit types that trigger a major bump.
// Breaking changes always trigger a major bump in addition to any types listed here.
var DefaultBumpMajor = []string{}

// DefaultBumpMinor is the default set of commit types that trigger a minor bump.
var DefaultBumpMinor = []string{"feat", "feature"}

// DefaultBumpPatch is the default set of commit types that trigger a patch bump.
var DefaultBumpPatch = []string{"fix", "bugfix", "perf"}

// BumpTypes returns the resolved bump type configuration from defaults and config overrides.
func BumpTypes() BumpMapping {
	return BumpMapping{
		Major: bumpList("bump-major-types", DefaultBumpMajor),
		Minor: bumpList("bump-minor-types", DefaultBumpMinor),
		Patch: bumpList("bump-patch-types", DefaultBumpPatch),
	}
}

// bumpList returns the configured list, or def when the key is unset. An
// explicitly empty list is honoured so a default type can be switched off.
func bumpList(key string, def []string) []string {
	if viper.IsSet(key) {
		return viper.GetStringSlice(key)
	}
	return def
}
