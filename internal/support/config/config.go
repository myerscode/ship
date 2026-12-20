package config

import (
	"os"
	"strings"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/support/validate"

	"github.com/spf13/viper"
)

// DefaultCommitConfig holds the default git commit configuration values.
type DefaultCommitConfig struct {
	UserName  string
	UserEmail string
	Message   string
}

// DefaultCommitMessage is the commit message used for changelog commits.
const DefaultCommitMessage = "docs: update CHANGELOG.md"

// GetDefaultCommitConfig returns the default git commit configuration.
// It reads user.name and user.email from the git config of the repository at
// dir, falling back to generic defaults only if git config values are not set.
func GetDefaultCommitConfig(dir string) DefaultCommitConfig {
	return DefaultCommitConfig{
		UserName:  GitConfigOrDefault(dir, "user.name", "Ship Bot"),
		UserEmail: GitConfigOrDefault(dir, "user.email", "ship@localhost"),
		Message:   DefaultCommitMessage,
	}
}

// ResolveCommitConfig returns the configured git commit identity and message,
// using the defaults for dir (see GetDefaultCommitConfig) for anything unset.
// git is only consulted when a value is missing.
func ResolveCommitConfig(dir string) DefaultCommitConfig {
	cfg := DefaultCommitConfig{
		UserName:  viper.GetString("git-commit-user-name"),
		UserEmail: viper.GetString("git-commit-user-email"),
		Message:   viper.GetString("git-commit-message"),
	}
	if cfg.UserName != "" && cfg.UserEmail != "" && cfg.Message != "" {
		return cfg
	}
	defaults := GetDefaultCommitConfig(dir)
	if cfg.UserName == "" {
		cfg.UserName = defaults.UserName
	}
	if cfg.UserEmail == "" {
		cfg.UserEmail = defaults.UserEmail
	}
	if cfg.Message == "" {
		cfg.Message = defaults.Message
	}
	return cfg
}

// GitConfigOrDefault reads a git config value from the repository at dir,
// returning fallback if unset or on error.
func GitConfigOrDefault(dir, key, fallback string) string {
	out, err := git.Run("-C", dir, "config", "--get", key)
	if err != nil {
		return fallback
	}
	if val := strings.TrimSpace(string(out)); val != "" {
		return val
	}
	return fallback
}

// EnvVarName returns the environment variable that feeds a viper key.
func EnvVarName(key string) string {
	return "SHIP_" + strings.ToUpper(strings.NewReplacer("-", "_", ".", "_").Replace(key))
}

// IsExplicit reports whether the user set key through the environment or a
// loaded config file, as opposed to it only holding a default.
func IsExplicit(key string) bool {
	// viper ignores an empty variable, so it does not count as set.
	if v, ok := os.LookupEnv(EnvVarName(key)); ok && v != "" {
		return true
	}
	return viper.InConfig(key)
}

// CommonConfig contains configuration options common to all commands
type CommonConfig struct {
	Directory   string
	DryRun      bool
	AutoApprove bool
	SigningKey  string
	// AllowShallow permits running in a shallow clone (config key allow-shallow).
	AllowShallow bool
}

// ValidateDirectory checks that the configured directory exists and is a git repository.
func (c *CommonConfig) ValidateDirectory() error {
	cleaned, err := validate.GitDirectory(c.Directory)
	if err != nil {
		return err
	}
	c.Directory = cleaned
	return nil
}

// BumpConfig contains configuration specific to bump operations
type BumpConfig struct {
	CommonConfig
	Push          bool
	ForceBump     bool
	BumpType      string
	CustomVersion string
}

// ChangelogConfig contains configuration specific to changelog operations
type ChangelogConfig struct {
	CommonConfig
	Output           string
	Regenerate       bool
	Commit           bool
	Template         string
	DateFormat       string
	Header           string
	RepositoryURL    string
	GitUserName      string
	GitUserEmail     string
	GitCommitMessage string
}

// GetCommonConfig extracts common configuration from viper
func GetCommonConfig() CommonConfig {
	return CommonConfig{
		Directory:   viper.GetString("directory"),
		DryRun:      viper.GetBool("dry-run"),
		AutoApprove: viper.GetBool("auto-approve"),
		SigningKey:  viper.GetString("signing-key"),

		AllowShallow: viper.GetBool("allow-shallow"),
	}
}

// GetBumpConfig extracts bump-specific configuration from viper
func GetBumpConfig() BumpConfig {
	return BumpConfig{
		CommonConfig:  GetCommonConfig(),
		Push:          viper.GetBool("push"),
		ForceBump:     viper.GetBool("force-bump"),
		BumpType:      viper.GetString("type"),
		CustomVersion: viper.GetString("bump-version"),
	}
}

// GetChangelogConfig extracts changelog-specific configuration from viper
func GetChangelogConfig() ChangelogConfig {
	common := GetCommonConfig()
	commit := ResolveCommitConfig(common.Directory)
	return ChangelogConfig{
		CommonConfig:     common,
		Output:           viper.GetString("output"),
		Regenerate:       viper.GetBool("regenerate"),
		Commit:           viper.GetBool("commit"),
		Template:         viper.GetString("changelog-template"),
		DateFormat:       viper.GetString("changelog-date-format"),
		Header:           viper.GetString("changelog-header"),
		RepositoryURL:    viper.GetString("repository-url"),
		GitUserName:      commit.UserName,
		GitUserEmail:     commit.UserEmail,
		GitCommitMessage: commit.Message,
	}
}
