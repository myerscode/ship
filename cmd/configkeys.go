package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/viper"
)

// configKeys are the settings a user can put in .ship.yaml or SHIP_* env vars.
var configKeys = []string{
	"auto-approve", "bump-major-types", "bump-minor-types", "bump-patch-types",
	"bump-version", "changelog-date-format", "changelog-header", "changelog-template",
	"changelog-types", "commit", "debug", "directory", "dry-run", "exclude-types",
	"force-bump", "git-commit-message", "git-commit-user-email", "git-commit-user-name",
	"output", "push", "regenerate", "release-commit", "repository-url", "signing-key",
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
	"auto-approve", "commit", "debug", "dry-run", "force-bump", "push",
	"regenerate", "release-commit", "silent", "verbose",
}

// validateBoolKeys reports a boolean setting whose value (from config or env,
// e.g. SHIP_PUSH=garbage) cannot be parsed; viper would silently read it as false.
func validateBoolKeys() error {
	for _, key := range boolConfigKeys {
		v := viper.Get(key)
		if v == nil {
			continue
		}
		if _, isBool := v.(bool); isBool {
			continue
		}
		if _, err := strconv.ParseBool(fmt.Sprint(v)); err != nil {
			return fmt.Errorf("invalid value %q for %s: expected true or false", fmt.Sprint(v), key)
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
	describe := func(key, want string, got any) error {
		src := ""
		if f := configFileDefining(key); f != "" {
			src = " in " + f
		}
		return fmt.Errorf("invalid value for %s%s: expected %s, got %s", key, src, want, typeName(got))
	}
	for _, key := range stringConfigKeys {
		if v := viper.Get(key); v != nil {
			if _, ok := v.(string); !ok {
				return describe(key, "a string", v)
			}
		}
	}
	for _, key := range listConfigKeys {
		v := viper.Get(key)
		if v == nil {
			continue
		}
		items, isList := v.([]any)
		if _, isString := v.(string); isString { // an env var holds the list as one string
			continue
		}
		if !isList {
			if strs, ok := v.([]string); ok {
				items, isList = toAny(strs), true
			}
		}
		if !isList {
			return describe(key, "a list of strings", v)
		}
		for _, item := range items {
			if _, ok := item.(string); !ok {
				return describe(key, "a list of strings", item)
			}
		}
	}
	if v := viper.Get("changelog-types"); v != nil {
		m, ok := v.(map[string]any)
		if !ok {
			return describe("changelog-types", "a map of commit type to header", v)
		}
		for _, item := range m {
			if _, ok := item.(string); !ok {
				return describe("changelog-types", "a map of commit type to header (strings)", item)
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
