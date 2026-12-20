package services

import (
	"os"
	"testing"
)

// TestMain isolates the tests from the developer's global and system git config
// (signing, columns, log.showSignature, identity) with an empty global config file.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "ship-gitconfig")
	if err != nil {
		panic(err)
	}
	empty := dir + string(os.PathSeparator) + "gitconfig"
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		panic(err)
	}
	_ = os.Setenv("GIT_CONFIG_GLOBAL", empty)
	_ = os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
