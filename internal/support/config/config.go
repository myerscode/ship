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

const (
	// DefaultChangelogFile is the changelog file written when no output is configured.
	DefaultChangelogFile = "CHANGELOG.md"
	// DefaultDateFormat is the Go layout of changelog entry dates when none is configured.
	DefaultDateFormat = "January 2, 2006"
)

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
// git is only consulted when a value is missing, so call it when committing or tagging.
func ResolveCommitConfig(dir string) DefaultCommitConfig {
	cfg := configuredCommitConfig()
	if cfg.UserName != "" && cfg.UserEmail != "" && cfg.Message != "" {
		return cfg
	}
	defaults := GetDefaultCommitConfig(dir)
	return fillCommitConfig(cfg, defaults.UserName, defaults.UserEmail)
}

// ResolveCommitConfigWith is ResolveCommitConfig for a caller that already read the
// repository's git identity (see GitIdentity), so git is not run again.
func ResolveCommitConfigWith(gitName, gitEmail string) DefaultCommitConfig {
	return fillCommitConfig(configuredCommitConfig(), orDefault(gitName, "Ship Bot"), orDefault(gitEmail, "ship@localhost"))
}

// GitIdentity returns the user.name and user.email of the repository at dir, "" when unset.
func GitIdentity(dir string) (name, email string) {
	return GitConfigOrDefault(dir, "user.name", ""), GitConfigOrDefault(dir, "user.email", "")
}

func configuredCommitConfig() DefaultCommitConfig {
	return DefaultCommitConfig{
		UserName:  viper.GetString("git-commit-user-name"),
		UserEmail: viper.GetString("git-commit-user-email"),
		Message:   viper.GetString("git-commit-message"),
	}
}

func fillCommitConfig(cfg DefaultCommitConfig, name, email string) DefaultCommitConfig {
	cfg.UserName = orDefault(cfg.UserName, name)
	cfg.UserEmail = orDefault(cfg.UserEmail, email)
	cfg.Message = orDefault(cfg.Message, DefaultCommitMessage)
	return cfg
}

func orDefault(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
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
	Output   string
	Commit   bool
	Template string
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

// ReleaseConfig contains configuration specific to the release command: the bump and
// changelog settings it combines, plus its own.
type ReleaseConfig struct {
	BumpConfig
	Output        string
	Template      string
	ReleaseCommit bool
}

// GetReleaseConfig extracts release-specific configuration from viper
func GetReleaseConfig() ReleaseConfig {
	return ReleaseConfig{
		BumpConfig:    GetBumpConfig(),
		Output:        viper.GetString("output"),
		Template:      viper.GetString("changelog-template"),
		ReleaseCommit: viper.GetBool("release-commit"),
	}
}

// GetChangelogConfig extracts changelog-specific configuration from viper
func GetChangelogConfig() ChangelogConfig {
	return ChangelogConfig{
		CommonConfig: GetCommonConfig(),
		Output:       viper.GetString("output"),
		Commit:       viper.GetBool("commit"),
		Template:     viper.GetString("changelog-template"),
	}
}
