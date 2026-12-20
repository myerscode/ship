// Package gitenv isolates test binaries from the developer's git configuration.
package gitenv

import (
	"os"
	"path/filepath"
	"testing"
)

// Run is for TestMain: it points HOME, USERPROFILE and XDG_CONFIG_HOME at an empty directory and
// disables the system config, so signing, columns, log.showSignature and identity settings
// cannot leak into tests. Unlike GIT_CONFIG_GLOBAL this works with git 2.15, ship's minimum.
func Run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "ship-githome")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	SetHome(dir)
	// CI runners have no identity git can guess, so give the empty home one. Tests that need
	// "no identity" set user.useConfigOnly and blank the values in the repository config.
	cfg := "[user]\n\tname = Rupert\n\temail = rupert@example.com\n"
	if err := os.WriteFile(filepath.Join(dir, ".gitconfig"), []byte(cfg), 0o600); err != nil {
		panic(err)
	}
	return m.Run()
}

// SetHome makes dir the home git reads its global config from.
func SetHome(dir string) {
	for _, k := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME"} {
		_ = os.Setenv(k, dir)
	}
	_ = os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	_ = os.Unsetenv("GIT_CONFIG_GLOBAL")
}
