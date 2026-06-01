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
