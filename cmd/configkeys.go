package cmd

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/myerscode/ship/internal/support/config"

	"github.com/spf13/viper"
)

// configKeys are the settings a user can put in .ship.yaml or SHIP_* env vars.
var configKeys = []string{
	"allow-shallow", "auto-approve", "bump-major-types", "bump-minor-types", "bump-patch-types",
	"bump-version", "changelog-date-format", "changelog-header", "changelog-template",
	"changelog-types", "commit", "debug", "directory", "dry-run", "exclude-types",
	"force-bump", "git-commit-message", "git-commit-user-email", "git-commit-user-name",
	"output", "push", "release-commit", "repository-url", "signing-key",
	"silent", "type", "verbose",
}

// knownConfigKeys is every top-level key ship reads: the config keys plus the
// keys behind command flags (these also work from a config file).
func knownConfigKeys() map[string]bool {
	known := map[string]bool{}
	for _, k := range configKeys {
		known[k] = true
	}
	_, flags := collectOptions()
	for key := range flags {
		if !cliOnlyFlags[key] {
			known[key] = true
		}
	}
	return known
}

// boolConfigKeys are the config keys that hold a boolean.
var boolConfigKeys = []string{
	"allow-shallow", "auto-approve", "commit", "debug", "dry-run", "force-bump", "push",
	"release-commit", "silent", "verbose",
}

// invalidBool reports whether key is a boolean setting whose value (from config or env,
// e.g. SHIP_PUSH=garbage) cannot be parsed; viper would silently read it as false.
func invalidBool(key string) bool {
	v := viper.Get(key)
	if v == nil {
		return false
	}
	if _, isBool := v.(bool); isBool {
		return false
	}
	_, err := strconv.ParseBool(fmt.Sprint(v))
	return err != nil
}

// validateBoolKeys returns an error for the first boolean setting that is not true or false.
func validateBoolKeys() error {
	for _, key := range boolConfigKeys {
		if invalidBool(key) {
			return fmt.Errorf("invalid value %q for %s: expected true or false", fmt.Sprint(viper.Get(key)), key)
		}
	}
	return nil
}

// stringConfigKeys hold a single string.
var stringConfigKeys = []string{
	"bump-version", "changelog-date-format", "changelog-header", "changelog-template",
	"directory", "git-commit-message", "git-commit-user-email", "git-commit-user-name",
	"output", "repository-url", "signing-key", "type",
}

// listConfigKeys hold a list of strings.
var listConfigKeys = []string{"bump-major-types", "bump-minor-types", "bump-patch-types", "exclude-types"}

// validateConfigTypes reports a setting whose value has the wrong type (for example
// `output: 42` or `changelog-types: [deps]`), which viper would otherwise coerce or drop silently.
func validateConfigTypes() error {
	for _, key := range append(append([]string{"changelog-types"}, stringConfigKeys...), listConfigKeys...) {
		if err := checkKeyType(key); err != nil {
			return err
		}
	}
	return nil
}

// validateConfigTypesFor reports whether key holds a value of the wrong type.
func validateConfigTypesFor(key string) bool { return checkKeyType(key) != nil }

func checkKeyType(key string) error {
	v := viper.Get(key)
	if v == nil {
		return nil
	}
	describe := func(want string, got any) error {
		src := ""
		if f := configFileDefining(key); f != "" {
			src = " in " + f
		}
		return fmt.Errorf("invalid value for %s%s: expected %s, got %s", key, src, want, typeName(got))
	}
	switch {
	case slices.Contains(stringConfigKeys, key):
		if _, ok := v.(string); !ok {
			return describe("a string", v)
		}
	case slices.Contains(listConfigKeys, key):
		if _, isString := v.(string); isString { // an env var holds the list as one string
			return nil
		}
		items, ok := v.([]any)
		if !ok {
			if strs, isStrs := v.([]string); isStrs {
				items, ok = toAny(strs), true
			}
		}
		if !ok {
			return describe("a list of strings", v)
		}
		for _, item := range items {
			if _, ok := item.(string); !ok {
				return describe("a list of strings", item)
			}
		}
	case key == "changelog-types":
		if s, isString := v.(string); isString { // from the environment: a JSON object or type=Header pairs
			if _, err := config.ParseChangelogTypes(s); err != nil {
				return fmt.Errorf("invalid value for changelog-types: %w", err)
			}
			return nil
		}
		m, ok := v.(map[string]any)
		if !ok {
			return describe("a map of commit type to header", v)
		}
		for _, item := range m {
			if _, ok := item.(string); !ok {
				return describe("a map of commit type to header (strings)", item)
			}
		}
	}
	return nil
}

func toAny(in []string) []any {
	out := make([]any, len(in))
	for i, s := range in {
		out[i] = s
	}
	return out
}

// typeName names a decoded YAML value's kind for error messages.
func typeName(v any) string {
	switch v.(type) {
	case string:
		return "a string"
	case bool:
		return "a boolean"
	case int, int64, uint64, float64:
		return "a number"
	case []any, []string:
		return "a list"
	case map[string]any:
		return "a map"
	}
	return fmt.Sprintf("%T", v)
}

// configFileDefining returns the highest-precedence loaded config file that sets key.
func configFileDefining(key string) string {
	for i := len(loadedConfigFiles) - 1; i >= 0; i-- {
		v := viper.New()
		v.SetConfigFile(loadedConfigFiles[i])
		v.SetConfigType("yaml")
		if v.ReadInConfig() == nil && v.InConfig(key) {
			return loadedConfigFiles[i]
		}
	}
	return ""
}
