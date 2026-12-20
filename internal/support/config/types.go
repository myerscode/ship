package config

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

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
	overrides, _ := changelogTypeOverrides() // an invalid value is rejected by the command's config validation
	for k, v := range overrides {
		if k == "" || v == "" {
			continue
		}
		merged[k] = v
	}

	// Apply exclusions last
	for _, t := range StringList("exclude-types") {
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
		return StringList(key)
	}
	return def
}

// StringList reads a list-valued setting. A list in a config file is a YAML list; from the
// environment (or a YAML string) it is one string whose items are separated by commas
// and/or whitespace, e.g. SHIP_EXCLUDE_TYPES="chore,style" or "chore style".
func StringList(key string) []string {
	if s, ok := viper.Get(key).(string); ok {
		return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
	}
	return viper.GetStringSlice(key)
}

// changelogTypeOverrides reads changelog-types: a map in a config file, or from the
// environment a JSON object or comma-separated type=Header pairs.
func changelogTypeOverrides() (map[string]string, error) {
	if s, ok := viper.Get("changelog-types").(string); ok {
		return ParseChangelogTypes(s)
	}
	return viper.GetStringMapString("changelog-types"), nil
}

// ParseChangelogTypes parses the environment form of changelog-types: a JSON object
// ({"deps":"Dependencies"}) or comma-separated type=Header pairs (deps=Dependencies,ui=UI Changes).
func ParseChangelogTypes(s string) (map[string]string, error) {
	s = strings.TrimSpace(s)
	out := map[string]string{}
	if s == "" {
		return out, nil
	}
	if strings.HasPrefix(s, "{") {
		if err := json.Unmarshal([]byte(s), &out); err != nil {
			return nil, fmt.Errorf("expected a JSON object of commit type to header strings: %w", err)
		}
		return out, nil
	}
	for _, pair := range strings.Split(s, ",") {
		if strings.TrimSpace(pair) == "" {
			continue
		}
		typ, header, ok := strings.Cut(pair, "=")
		typ, header = strings.TrimSpace(typ), strings.TrimSpace(header)
		if !ok || typ == "" || header == "" {
			return nil, fmt.Errorf("expected type=Header pairs separated by commas (or a JSON object), got %q", strings.TrimSpace(pair))
		}
		out[typ] = header
	}
	return out, nil
}
