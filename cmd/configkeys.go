package cmd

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
	options, _ := collectOptions()
	for _, o := range options {
		known[o.Key] = true
	}
	return known
}
