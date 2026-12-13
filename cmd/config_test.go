package cmd

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func TestInitConfig_HyphenatedKeysReadFromEnv(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Chdir(t.TempDir())
	t.Setenv("SHIP_DRY_RUN", "true")
	t.Setenv("SHIP_GIT_COMMIT_USER_NAME", "Arthur")

	initConfig()

	assert.True(t, viper.GetBool("dry-run"))
	assert.Equal(t, "Arthur", viper.GetString("git-commit-user-name"))
}
