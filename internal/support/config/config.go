package config

import (
	"os"
	"os/exec"
	"strings"

	"ship/internal/support/validate"

	"github.com/spf13/viper"
)

// DefaultCommitConfig holds the default git commit configuration values.
type DefaultCommitConfig struct {
	UserName  string
	UserEmail string
	Message   string
}

// GetDefaultCommitConfig returns the default git commit configuration.
// It reads user.name and user.email from the local git config, falling back
// to generic defaults only if git config values are not set.
func GetDefaultCommitConfig() DefaultCommitConfig {
	return DefaultCommitConfig{
		UserName:  GitConfigOrDefault("user.name", "Ship Bot"),
		UserEmail: GitConfigOrDefault("user.email", "ship@localhost"),
		Message:   "docs: update CHANGELOG.md",
	}
}

// GitConfigOrDefault reads a git config value, returning fallback if unset or on error.
func GitConfigOrDefault(key, fallback string) string {
	out, err := exec.Command("git", "config", "--get", key).Output()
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
	if _, ok := os.LookupEnv(EnvVarName(key)); ok {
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
	Reformat         bool
	Validate         bool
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
	return ChangelogConfig{
		CommonConfig:     GetCommonConfig(),
		Output:           viper.GetString("output"),
		Regenerate:       viper.GetBool("regenerate"),
		Reformat:         viper.GetBool("reformat"),
		Validate:         viper.GetBool("validate"),
		Commit:           viper.GetBool("commit"),
		Template:         viper.GetString("changelog-template"),
		DateFormat:       viper.GetString("changelog-date-format"),
		Header:           viper.GetString("changelog-header"),
		RepositoryURL:    viper.GetString("repository-url"),
		GitUserName:      viper.GetString("git-commit-user-name"),
		GitUserEmail:     viper.GetString("git-commit-user-email"),
		GitCommitMessage: viper.GetString("git-commit-message"),
	}
}
