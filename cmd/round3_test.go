package cmd

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInvalidSigningKeyRejectedBeforeAnyWrite(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	commitFile(t, "Rupert.txt", "feat: Rupert")

	for _, cmd := range []string{"bump", "release"} {
		for _, dry := range []bool{true, false} {
			args := []string{cmd, "--signing-key", "bad;key", "--auto-approve"}
			if dry {
				args = append(args, "--dry-run")
			}
			_, err := runRoot(t, args...)
			require.Error(t, err, args)
			assert.Contains(t, err.Error(), "invalid signing key", args)
		}
	}
	assert.NoFileExists(t, "CHANGELOG.md")
}

func TestPushWithoutOriginFailsUpFront(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	commitFile(t, "Gerald.txt", "feat: Gerald")
	require.NoError(t, exec.Command("git", "remote", "remove", "origin").Run())

	for _, cmd := range []string{"bump", "release"} {
		_, err := runRoot(t, cmd, "--push", "--dry-run")
		require.Error(t, err, cmd)
		assert.Contains(t, err.Error(), `no remote named "origin"`, cmd)
	}
}

func TestReleaseDryRunWithNoNewCommitsFailsWithoutBanner(t *testing.T) {
	resetState(t)
	taggedRepo(t)

	out := captureStdout(t, func() {
		_, err := runRoot(t, "release", "--dry-run")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "no new commits found since")
	})
	assert.NotContains(t, out, "RELEASE PREVIEW")
}

func TestModeFlagsAreNotReadFromConfigOrEnv(t *testing.T) {
	resetState(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	taggedRepo(t)
	t.Setenv("SHIP_VALIDATE", "true")
	t.Setenv("SHIP_REFORMAT", "true")
	writeShipYaml(t, ".", "validate: true\nreformat: true\n")

	// Either mode would fail here: there is no changelog file to read.
	_, err := runRoot(t, "changelog", "--dry-run")

	require.NoError(t, err)
	assert.Equal(t, []string{"reformat", "validate"}, unknownConfigKeys)
}

func TestCheckPrintsUsageOnlyForUsageErrors(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	commitFile(t, "Gerald.txt", "not conventional")

	out, err := runRoot(t, "check", "--nope")
	require.Error(t, err)
	assert.Contains(t, out, "Usage:")

	out, err = runRoot(t, "check")
	require.Error(t, err)
	assert.NotContains(t, out, "Usage:")
}
