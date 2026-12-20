package release

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"text/template"

	"github.com/myerscode/ship/internal/git"

	"github.com/purpleclay/gitz/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func defaultOpts(dir string) ReleaseOptions {
	return ReleaseOptions{
		Directory:   dir,
		AutoApprove: true,
		Bump: BumpOpts{
			Force: true,
			Type:  "patch",
		},
		Changelog: ChangelogOpts{
			Output: "CHANGELOG.md",
		},
		Git: GitIdentity{
			UserName:  "Test User",
			UserEmail: "test@example.com",
		},
	}
}

func executeWithDefaults(opts ReleaseOptions) (*ReleaseResult, error) {
	deps := NewDeps(opts)
	return ExecuteRelease(opts, deps)
}

func TestExecuteRelease_DryRun(t *testing.T) {
	gittest.InitRepository(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: initial")
	gittest.Tag(t, "v1.0.0")

	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "feat: new feature")

	opts := defaultOpts(".")
	opts.DryRun = true
	opts.Bump.Force = false

	result, err := executeWithDefaults(opts)
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", result.CurrentVersion.String())
	assert.NotNil(t, result.NewVersion)
	assert.False(t, result.TagCreated)
	assert.False(t, result.ChangelogUpdated)
}

func TestExecuteRelease_NoChangesNoForce(t *testing.T) {
	gittest.InitRepository(t)

	gittest.Tag(t, "v1.0.0")

	opts := defaultOpts(".")
	opts.Bump.Force = false

	_, err := executeWithDefaults(opts)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no new commits found")
}

func TestExecuteRelease_DirtyRepo(t *testing.T) {
	gittest.InitRepository(t)

	gittest.Tag(t, "v1.0.0")
	gittest.WriteFile(t, "dirty.txt", "uncommitted", 0644)

	opts := defaultOpts(".")

	_, err := executeWithDefaults(opts)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "uncommitted changes")
}

func TestExecuteRelease_ForcedPatch(t *testing.T) {
	gittest.InitRepository(t)

	gittest.Tag(t, "v1.0.0")

	opts := defaultOpts(".")

	result, err := executeWithDefaults(opts)
	require.NoError(t, err)
	assert.Equal(t, "1.0.1", result.NewVersion.String())
	assert.True(t, result.ChangelogUpdated)
	assert.True(t, result.TagCreated)
	assert.FileExists(t, "CHANGELOG.md")

	assert.Contains(t, gittest.Tags(t), "v1.0.1")
	// The tag sits on the changelog commit, which is HEAD and contains CHANGELOG.md.
	assert.Equal(t, gitOut(t, "rev-parse", "HEAD"), gitOut(t, "rev-parse", "v1.0.1^{commit}"))
	assert.Equal(t, "chore: update changelog for v1.0.1", gitOut(t, "log", "-1", "--format=%s"))
	assert.Equal(t, "CHANGELOG.md", gitOut(t, "show", "--name-only", "--format=", "HEAD"))
}

func TestExecuteRelease_WithReleaseCommit(t *testing.T) {
	gittest.InitRepository(t)

	gittest.Tag(t, "v1.0.0")

	opts := defaultOpts(".")
	opts.ReleaseCommit = true

	result, err := executeWithDefaults(opts)
	require.NoError(t, err)
	assert.Equal(t, "1.0.1", result.NewVersion.String())
	assert.True(t, result.TagCreated)

	// The tag sits on the empty release commit, right after the changelog commit.
	assert.Equal(t, gitOut(t, "rev-parse", "HEAD"), gitOut(t, "rev-parse", "v1.0.1^{commit}"))
	assert.Equal(t, "v1.0.1 release", gitOut(t, "log", "-1", "--format=%s"))
	assert.Equal(t, "chore: update changelog for v1.0.1", gitOut(t, "log", "-1", "--format=%s", "HEAD~1"))
	assert.Empty(t, gitOut(t, "show", "--name-only", "--format=", "HEAD"), "the release commit is empty")
}

func gitOut(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", args...).Output()
	require.NoError(t, err)
	return strings.TrimSpace(string(out))
}

func TestExecuteRelease_CustomVersion(t *testing.T) {
	gittest.InitRepository(t)

	gittest.Tag(t, "v1.0.0")

	opts := defaultOpts(".")
	opts.Bump.CustomVersion = "2.0.0"

	result, err := executeWithDefaults(opts)
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", result.NewVersion.String())
	assert.True(t, result.TagCreated)
}

func TestExecuteRelease_CustomOutputPath(t *testing.T) {
	gittest.InitRepository(t)

	gittest.Tag(t, "v1.0.0")

	opts := defaultOpts(".")
	opts.Changelog.Output = "HISTORY.md"

	result, err := executeWithDefaults(opts)
	require.NoError(t, err)
	assert.True(t, result.ChangelogUpdated)
	assert.FileExists(t, "HISTORY.md")
}

func TestExecuteRelease_CustomGitMessage(t *testing.T) {
	gittest.InitRepository(t)

	gittest.Tag(t, "v1.0.0")

	opts := defaultOpts(".")
	opts.ReleaseCommit = true
	opts.Changelog.GitMessage = "custom release message"

	result, err := executeWithDefaults(opts)
	require.NoError(t, err)
	assert.True(t, result.TagCreated)

	svc := git.NewService(git.Config{Path: "."})
	commits, err := svc.GetCommitsSinceTag("v1.0.0")
	require.NoError(t, err)
	assert.Equal(t, "custom release message", commits[0].Message)
}

func TestExecuteRelease_Regenerate(t *testing.T) {
	gittest.InitRepository(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: first")
	gittest.Tag(t, "v1.0.0")

	changelogPath := filepath.Join(".", "CHANGELOG.md")
	err := os.WriteFile(changelogPath, []byte("# Old Changelog\n"), 0644)
	require.NoError(t, err)
	gittest.StageFile(t, "CHANGELOG.md")
	gittest.Commit(t, "docs: add changelog")

	opts := defaultOpts(".")
	opts.Changelog.Regenerate = true

	result, err := executeWithDefaults(opts)
	require.NoError(t, err)
	assert.True(t, result.ChangelogUpdated)

	content, err := os.ReadFile(changelogPath)
	require.NoError(t, err)
	assert.Contains(t, string(content), "# Changelog")
}

func TestExecuteRelease_DirectoryOutsideCwd(t *testing.T) {
	gittest.InitRepository(t)
	repoDir, err := os.Getwd()
	require.NoError(t, err)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: Rupert initial")
	gittest.Tag(t, "v1.0.0")
	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "feat: Gerald feature")

	elsewhere := t.TempDir()
	t.Chdir(elsewhere)

	result, err := executeWithDefaults(defaultOpts(repoDir))
	require.NoError(t, err)
	assert.True(t, result.TagCreated)

	assert.FileExists(t, filepath.Join(repoDir, "CHANGELOG.md"))
	assert.NoFileExists(t, filepath.Join(elsewhere, "CHANGELOG.md"))
}

func TestExecuteRelease_NoTerminalWithoutAutoApproveFails(t *testing.T) {
	gittest.InitRepository(t)
	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: Arthur initial")
	gittest.Tag(t, "v1.0.0")

	opts := defaultOpts(".")
	opts.AutoApprove = false

	result, err := executeWithDefaults(opts)
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "--auto-approve")

	tags := gittest.Tags(t)
	assert.NotContains(t, tags, "v1.0.1")
}

func TestExecuteRelease_UsesConfiguredTemplate(t *testing.T) {
	gittest.InitRepository(t)
	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: Rupert initial")
	gittest.Tag(t, "v1.0.0")
	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "feat: Gerald feature")

	opts := defaultOpts(".")
	opts.Changelog.Template = template.Must(template.New("t").Parse("CUSTOM {{range .Entries}}[{{.Version}}]{{end}}\n"))

	_, err := executeWithDefaults(opts)
	require.NoError(t, err)

	content, err := os.ReadFile("CHANGELOG.md")
	require.NoError(t, err)
	assert.Contains(t, string(content), "CUSTOM")
}

func TestExecuteRelease_PushFailureExplainsRecovery(t *testing.T) {
	gittest.InitRepository(t)
	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: Arthur initial")
	gittest.Tag(t, "v1.0.0")

	require.NoError(t, exec.Command("git", "remote", "remove", "origin").Run())

	opts := defaultOpts(".")
	opts.Push = true // no remote, so the push must fail

	result, err := executeWithDefaults(opts)
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "created locally")
	assert.Contains(t, err.Error(), "git push origin v1.0.1")
	assert.Contains(t, gittest.Tags(t), "v1.0.1")
}

func TestExecuteRelease_DryRunReportsInvalidBumpType(t *testing.T) {
	gittest.InitRepository(t)
	gittest.Tag(t, "v1.0.0")

	opts := defaultOpts(".")
	opts.DryRun = true
	opts.Bump.Force = true
	opts.Bump.Type = "nope"

	_, err := executeWithDefaults(opts)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid bump type")
}

func TestExecuteRelease_DryRunWithNoNewCommitsFailsLikeRealRun(t *testing.T) {
	gittest.InitRepository(t)
	gittest.Tag(t, "v1.0.0")

	opts := defaultOpts(".")
	opts.DryRun = true
	opts.Bump.Force = false

	_, err := executeWithDefaults(opts)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no new commits found since 1.0.0")
}

func TestExecuteRelease_DryRunFailsOnUntrackedFiles(t *testing.T) {
	gittest.InitRepository(t)
	gittest.Tag(t, "v1.0.0")
	gittest.WriteFile(t, "Arthur.txt", "untracked", 0644)

	opts := defaultOpts(".")
	opts.DryRun = true

	_, err := executeWithDefaults(opts)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "uncommitted changes")
}

// A tag on a branch not merged into HEAD is invisible to GetLatestTag, so it must be caught up front.
func TestExecuteRelease_TagOnOtherBranchIsRejected(t *testing.T) {
	gittest.InitRepository(t)
	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: Arthur initial")
	gittest.Tag(t, "v1.0.0")
	main := currentBranch(t)

	require.NoError(t, exec.Command("git", "checkout", "-q", "-b", "Rupert").Run())
	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "fix: Gerald")
	gittest.Tag(t, "v1.0.1")
	require.NoError(t, exec.Command("git", "checkout", "-q", main).Run())

	for _, dry := range []bool{true, false} {
		opts := defaultOpts(".")
		opts.DryRun = dry
		_, err := executeWithDefaults(opts)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "v1.0.1 already exists")
		assert.Contains(t, err.Error(), "another branch")
	}
	assert.NoFileExists(t, "CHANGELOG.md")
}

func currentBranch(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD").Output()
	require.NoError(t, err)
	return strings.TrimSpace(string(out))
}

func TestExecuteRelease_FailedCommitRestoresChangelog(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell hooks are not portable to Windows")
	}
	for _, tracked := range []bool{true, false} {
		gittest.InitRepository(t)
		gittest.WriteFile(t, "a.txt", "a", 0644)
		gittest.StageFile(t, "a.txt")
		if tracked {
			gittest.WriteFile(t, "CHANGELOG.md", "# Changelog\n", 0644)
			gittest.StageFile(t, "CHANGELOG.md")
		}
		gittest.Commit(t, "feat: Arthur initial")
		gittest.Tag(t, "v1.0.0")

		hook := filepath.Join(".git", "hooks", "pre-commit")
		require.NoError(t, os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0755))

		_, err := executeWithDefaults(defaultOpts("."))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "restored")

		out, err := exec.Command("git", "status", "--porcelain").Output()
		require.NoError(t, err)
		assert.Empty(t, strings.TrimSpace(string(out)))
		assert.NotContains(t, gittest.Tags(t), "v1.0.1")
		if tracked {
			content, err := os.ReadFile("CHANGELOG.md")
			require.NoError(t, err)
			assert.Equal(t, "# Changelog\n", string(content))
		} else {
			assert.NoFileExists(t, "CHANGELOG.md")
		}
	}
}

func TestRecoveryHints(t *testing.T) {
	assert.Equal(t, "git tag -a v1.0.1 -m 'Release v1.0.1'", tagHint("v1.0.1", GitIdentity{}))
	assert.Equal(t, "git tag -a v1.0.1 -m 'Release v1.0.1' -u ABCD1234", tagHint("v1.0.1", GitIdentity{SigningKey: "ABCD1234"}))
	assert.Equal(t, `git commit -m 'Rupert'\''s $release' --allow-empty`, commitHint("Rupert's $release", GitIdentity{}))
	assert.Equal(t, "git -c user.signingkey=ABCD1234 commit -m v1.0.1_release --allow-empty -S", commitHint("v1.0.1_release", GitIdentity{SigningKey: "ABCD1234"}))
	assert.NotContains(t, tagHint("v1.0.1", GitIdentity{}), "&&")
}

func TestRecoveryHints_ReproduceWhatShipRuns(t *testing.T) {
	id := GitIdentity{UserName: "Gerald Arthur", UserEmail: "gerald@example.com", SigningKey: "/keys/id_ed25519.pub"}

	assert.Equal(t,
		"git -c gpg.format=ssh -c 'user.name=Gerald Arthur' -c user.email=gerald@example.com tag -a v1.0.1 -m 'Release v1.0.1' -u /keys/id_ed25519.pub",
		tagHint("v1.0.1", id))
	assert.Equal(t,
		"git -c 'user.name=Gerald Arthur' -c user.email=gerald@example.com -c gpg.format=ssh -c user.signingkey=/keys/id_ed25519.pub commit -m 'v1.0.1 release' --allow-empty -S",
		commitHint("v1.0.1 release", id))

	gpg := GitIdentity{SigningKey: "ABCD1234"}
	assert.NotContains(t, tagHint("v1.0.1", gpg), "gpg.format")
	assert.NotContains(t, commitHint("m", gpg), "gpg.format")
}
