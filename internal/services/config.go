package services

import (
	"os/exec"
	"ship/internal/support/validate"
	"strings"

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
		UserName:  gitConfigOrDefault("user.name", "Ship Bot"),
		UserEmail: gitConfigOrDefault("user.email", "ship@localhost"),
		Message:   "docs: update CHANGELOG.md",
	}
}

// gitConfigOrDefault reads a git config value, returning fallback if unset or on error.
func gitConfigOrDefault(key, fallback string) string {
	out, err := exec.Command("git", "config", "--get", key).Output()
	if err != nil {
		return fallback
	}
	if val := strings.TrimSpace(string(out)); val != "" {
		return val
	}
	return fallback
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
	Commit           bool
	GitUserName      string
	GitUserEmail     string
	GitCommitMessage string
}

// ReleaseConfig contains configuration for release operations (combines bump + changelog)
type ReleaseConfig struct {
	CommonConfig
	// Bump options
	Push          bool
	ForceBump     bool
	BumpType      string
	CustomVersion string
	// Changelog options
	Output           string
	Regenerate       bool
	Commit           bool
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
		Commit:           viper.GetBool("commit"),
		GitUserName:      viper.GetString("git-commit-user-name"),
		GitUserEmail:     viper.GetString("git-commit-user-email"),
		GitCommitMessage: viper.GetString("git-commit-message"),
	}
}

// GetReleaseConfig extracts release-specific configuration from viper
func GetReleaseConfig() ReleaseConfig {
	return ReleaseConfig{
		CommonConfig:     GetCommonConfig(),
		Push:             viper.GetBool("push"),
		ForceBump:        viper.GetBool("force-bump"),
		BumpType:         viper.GetString("type"),
		CustomVersion:    viper.GetString("bump-version"),
		Output:           viper.GetString("output"),
		Regenerate:       viper.GetBool("regenerate"),
		Commit:           viper.GetBool("commit"),
		GitUserName:      viper.GetString("git-commit-user-name"),
		GitUserEmail:     viper.GetString("git-commit-user-email"),
		GitCommitMessage: viper.GetString("git-commit-message"),
	}
}
