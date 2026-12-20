package cmd

import (
	"os"
	"os/exec"
	"testing"

	"github.com/purpleclay/gitz/gittest"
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

func TestRegenerateFromConfigOrEnvIsNotAMode(t *testing.T) {
	resetState(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	taggedRepo(t)
	_, err := runRoot(t, "changelog", "--regenerate", "--auto-approve")
	require.NoError(t, err)
	handEdited, err := os.ReadFile("CHANGELOG.md")
	require.NoError(t, err)
	handEdited = append(handEdited, []byte("\nHand-written note by Rupert.\n")...)
	require.NoError(t, os.WriteFile("CHANGELOG.md", handEdited, 0o600))
	require.NoError(t, exec.Command("git", "add", "CHANGELOG.md").Run())
	gittest.Commit(t, "docs: note")
	t.Setenv("SHIP_REGENERATE", "true")
	writeShipYaml(t, ".", "regenerate: true\n")

	_, err = runRoot(t, "changelog", "--auto-approve")

	require.NoError(t, err)
	got, err := os.ReadFile("CHANGELOG.md")
	require.NoError(t, err)
	assert.Equal(t, string(handEdited), string(got))
	assert.Contains(t, unknownConfigKeys, "regenerate")
}

func TestShowModeFlagsAreNotReadFromConfig(t *testing.T) {
	resetState(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	taggedRepo(t)
	_, err := runRoot(t, "changelog", "--regenerate", "--auto-approve")
	require.NoError(t, err)
	writeShipYaml(t, ".", "show-latest: true\nshow-format: json\n")

	out := captureStdout(t, func() {
		_, err = runRoot(t, "changelog", "show", "1.0.0")
	})

	require.NoError(t, err)
	assert.NotContains(t, out, `"version"`, "markdown, not the json from the config file")
	assert.Equal(t, []string{"show-format", "show-latest"}, unknownConfigKeys)
}

func TestInitModeFlagsInConfigAreUnknownKeys(t *testing.T) {
	_, project := isolateHome(t)
	writeShipYaml(t, project, "minimal: true\nfull: true\n")

	initConfig()

	assert.Equal(t, []string{"full", "minimal"}, unknownConfigKeys)
}

func TestReleaseRegenerateFlagStillWorks(t *testing.T) {
	resetState(t)
	taggedRepo(t)
	commitFile(t, "c.txt", "feat: Arthur more")

	_, err := runRoot(t, "release", "--regenerate", "--dry-run")

	assert.NoError(t, err)
}
