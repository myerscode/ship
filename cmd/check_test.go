package cmd

import (
	"testing"

	"github.com/purpleclay/gitz/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func commitFile(t *testing.T, name, msg string) {
	t.Helper()
	gittest.WriteFile(t, name, name, 0644)
	gittest.StageFile(t, name)
	gittest.Commit(t, msg)
}

func TestRunCheck_ViolationsReturnError(t *testing.T) {
	resetState(t)
	gittest.InitRepository(t)
	commitFile(t, "a.txt", "feat: Rupert initial")
	gittest.Tag(t, "v1.0.0")
	commitFile(t, "b.txt", "not conventional")

	err := runCheck(checkCmd, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "1 commit(s)")
}

func TestRunCheck_IgnoredOnlyPasses(t *testing.T) {
	resetState(t)
	gittest.InitRepository(t)
	commitFile(t, "a.txt", "feat: Rupert initial")
	gittest.Tag(t, "v1.0.0")
	commitFile(t, "b.txt", "wibble: Gerald unmapped type")

	assert.NoError(t, runCheck(checkCmd, nil))
}

func TestRunCheck_OneBlankLineBetweenViolationsAndIgnored(t *testing.T) {
	resetState(t)
	gittest.InitRepository(t)
	commitFile(t, "a.txt", "feat: Rupert initial")
	gittest.Tag(t, "v1.0.0")
	commitFile(t, "b.txt", "not conventional")
	commitFile(t, "c.txt", "wibble: Gerald unmapped type")

	out := captureStdout(t, func() { _ = runCheck(checkCmd, nil) })

	assert.Contains(t, out, "not conventional")
	assert.Contains(t, out, "Gerald unmapped type")
	assert.NotContains(t, out, "\n\n\n")
}
