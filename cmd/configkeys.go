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
