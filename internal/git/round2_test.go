package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/myerscode/ship/internal/version"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// run executes git in dir and fails the test on error.
func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.name=Rupert", "-c", "user.email=rupert@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)
	out, err := exec.Command("git", full...).CombinedOutput()
	require.NoError(t, err, string(out))
	return string(out)
}

// initMain creates an empty repository whose branch is main. `init -b` needs git 2.28 and ship
// supports 2.15, so the branch is named with symbolic-ref instead.
func initMain(t *testing.T, dir string) {
	t.Helper()
	run(t, dir, "init", "-q")
	run(t, dir, "symbolic-ref", "HEAD", "refs/heads/main")
}

// newRepo creates a repository with one commit on main.
func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	initMain(t, dir)
	run(t, dir, "config", "commit.gpgsign", "false")
	run(t, dir, "config", "tag.gpgsign", "false")
	run(t, dir, "config", "user.name", "Rupert") // CI runners have no identity git can guess
	run(t, dir, "config", "user.email", "rupert@example.com")
	run(t, dir, "commit", "-q", "--allow-empty", "-m", "feat: first")
	return dir
}

func TestGetCurrentVersion_UnreachableTagsError(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "v1.0.0")
	run(t, dir, "checkout", "-q", "--orphan", "gerald")
	run(t, dir, "commit", "-q", "--allow-empty", "-m", "feat: orphan")

	_, err := NewService(Config{Path: dir}).GetCurrentVersion()
	assert.ErrorIs(t, err, ErrUnreachableTags)
}

func TestGetCurrentVersion_ShallowCloneError(t *testing.T) {
	src := newRepo(t)
	run(t, src, "commit", "-q", "--allow-empty", "-m", "fix: second")
	dst := filepath.Join(t.TempDir(), "clone")
	out, err := exec.Command("git", "clone", "-q", "--depth", "1", "file://"+filepath.ToSlash(src), dst).CombinedOutput()
	require.NoError(t, err, string(out))

	_, err = NewService(Config{Path: dst}).GetCurrentVersion()
	assert.ErrorIs(t, err, ErrShallowClone)
}

// shallowClone returns a depth-limited clone of src.
func shallowClone(t *testing.T, src string, depth string) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "clone")
	out, err := exec.Command("git", "clone", "-q", "--depth", depth, "file://"+filepath.ToSlash(src), dst).CombinedOutput()
	require.NoError(t, err, string(out))
	return dst
}

func TestGetCurrentVersion_ShallowCloneWithReachableLowerTag(t *testing.T) {
	src := newRepo(t)
	run(t, src, "tag", "v1.1.0") // lies beyond the shallow depth
	run(t, src, "commit", "-q", "--allow-empty", "-m", "fix: Rupert")
	run(t, src, "tag", "v1.0.5")
	dst := shallowClone(t, src, "1")

	_, err := NewService(Config{Path: dst}).GetCurrentVersion()
	assert.ErrorIs(t, err, ErrShallowClone)
	assert.Contains(t, err.Error(), "git fetch --unshallow --tags")

	v, err := NewService(Config{Path: dst, AllowShallow: true}).GetCurrentVersion()
	require.NoError(t, err)
	assert.Equal(t, "1.0.5", v.String())
}

func TestGitCmd_IgnoresRepositoryEnvironment(t *testing.T) {
	released := newRepo(t)
	run(t, released, "tag", "v1.0.0")
	other := newRepo(t)
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	t.Setenv("GIT_WORK_TREE", other)

	v, err := NewService(Config{Path: released}).GetCurrentVersion()
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", v.String())
}

func TestGetCommitsSinceTag_ControlCharsInBody(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "1.0.0")
	run(t, dir, "commit", "-q", "--allow-empty", "-m", "fix: tiny", "-m", "Gerald wrote \x1e here\n\nBREAKING CHANGE: api removed")

	commits, err := NewService(Config{Path: dir}).GetCommitsSinceTag("1.0.0")
	require.NoError(t, err)
	require.Equal(t, []string{"fix: tiny"}, messages(commits))
	assert.True(t, ParseConventionalCommit(commits[0]).Breaking)
}

func TestParseConventionalCommit_BreakingOnlyInFooter(t *testing.T) {
	prose := Commit{Message: "fix: tiny", Body: "Rupert noted:\nBREAKING CHANGE: is a footer token.\n\nMore prose follows."}
	assert.False(t, ParseConventionalCommit(prose).Breaking)

	footer := Commit{Message: "fix: tiny", Body: "More prose.\n\nReviewed-by: Arthur\nBREAKING CHANGE: gone"}
	assert.True(t, ParseConventionalCommit(footer).Breaking)
}

func TestCommit_NothingStagedIsNoop(t *testing.T) {
	dir := newRepo(t)
	svc := NewService(Config{Path: dir})
	require.NoError(t, os.WriteFile(filepath.Join(dir, "CHANGELOG.md"), []byte("# Changes"), 0o644))

	require.NoError(t, svc.Commit("CHANGELOG.md", "Rupert", "rupert@example.com", "docs: changelog"))
	before := run(t, dir, "rev-parse", "HEAD")
	require.NoError(t, svc.Commit("CHANGELOG.md", "Rupert", "rupert@example.com", "docs: changelog"))
	assert.Equal(t, before, run(t, dir, "rev-parse", "HEAD"))
}

func TestGetTagHistory_TagNameSharedWithBranch(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "v1.0.0")
	run(t, dir, "branch", "v1.0.0")

	infos, err := NewService(Config{Path: dir}).GetTagHistory()
	require.NoError(t, err)
	assert.Equal(t, []string{"v1.0.0"}, tagNamesOf(infos))
}

func TestCreateTag_ErrorIncludesGitStderrOnce(t *testing.T) {
	dir := newRepo(t)
	svc := NewService(Config{Path: dir})
	require.NoError(t, svc.CreateTag("v1.0.0", "Release"))

	err := svc.CreateTag("v1.0.0", "Release")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
	assert.Equal(t, 1, strings.Count(err.Error(), "failed to create tag"))
}

func TestDetermineBumpType_IgnoresTypeCase(t *testing.T) {
	commits := []ConventionalCommit{{Type: "Feat", Valid: true}}
	assert.Equal(t, "minor", DetermineBumpType(commits, nil, []string{"feat"}))
}

func TestGetNonMergeCommitsSinceVersion(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "1.0.0")
	run(t, dir, "checkout", "-q", "-b", "gerald")
	run(t, dir, "commit", "-q", "--allow-empty", "-m", "fix: gerald")
	run(t, dir, "checkout", "-q", "main")
	run(t, dir, "commit", "-q", "--allow-empty", "-m", "fix: arthur")
	run(t, dir, "merge", "-q", "--no-ff", "-m", "Merge branch gerald", "gerald")

	commits, err := NewService(Config{Path: dir}).GetNonMergeCommitsSinceVersion(version.New(1, 0, 0))
	require.NoError(t, err)
	var subjects []string
	for _, c := range commits {
		subjects = append(subjects, c.Message)
	}
	assert.ElementsMatch(t, []string{"fix: gerald", "fix: arthur"}, subjects)
}

func TestGetAllCommits_EmptyRepository(t *testing.T) {
	dir := t.TempDir()
	run(t, dir, "init", "-q")

	_, err := NewService(Config{Path: dir}).GetAllCommits()
	assert.ErrorIs(t, err, ErrNoCommits)
}

func TestGetCommitsSinceVersion_TagSharedWithBranch(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "1.0.0")
	run(t, dir, "commit", "-q", "--allow-empty", "-m", "fix: arthur")
	run(t, dir, "branch", "1.0.0") // same name as the tag, at a later commit

	commits, err := NewService(Config{Path: dir}).GetCommitsSinceVersion(version.New(1, 0, 0))
	require.NoError(t, err)
	require.NotEmpty(t, commits)
	assert.Equal(t, "fix: arthur", commits[0].Message)
}

func TestGetCommitsSinceVersion_RealZeroTag(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "v0.0.0")
	run(t, dir, "commit", "-q", "--allow-empty", "-m", "fix: gerald")
	svc := NewService(Config{Path: dir})

	commits, err := svc.GetCommitsSinceVersion(version.New(0, 0, 0))
	require.NoError(t, err)
	require.NotEmpty(t, commits)
	assert.Equal(t, "fix: gerald", commits[0].Message)
	for _, c := range commits {
		assert.NotEqual(t, "feat: first", c.Message, "commits before the v0.0.0 tag are excluded")
	}
}

func TestPushTag_TagSharedWithBranch(t *testing.T) {
	remote := t.TempDir()
	run(t, remote, "init", "-q", "--bare")
	dir := newRepo(t)
	run(t, dir, "remote", "add", "origin", remote)
	run(t, dir, "branch", "1.0.0")
	svc := NewService(Config{Path: dir})
	require.NoError(t, svc.CreateTag("1.0.0", "Release"))

	require.NoError(t, svc.PushTag("1.0.0"))
	assert.Contains(t, run(t, remote, "tag", "-l"), "1.0.0")
}

func TestGetTagHistory_TagOfAnnotatedTag(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "-a", "1.0.0", "-m", "Release")
	run(t, dir, "tag", "-a", "2.0.0", "-m", "Alias", "1.0.0")
	head := run(t, dir, "rev-parse", "HEAD")

	infos, err := NewService(Config{Path: dir}).GetTagHistory()
	require.NoError(t, err)
	require.NotEmpty(t, infos)
	assert.Equal(t, "2.0.0", infos[0].Tag)
	assert.Equal(t, head[:8], infos[0].Hash)
	assert.Equal(t, "Rupert", infos[0].Author)
}

// userGitConfig gives git a global config holding the given lines, through a private HOME.
func userGitConfig(t *testing.T, lines string) {
	t.Helper()
	home := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(home, ".gitconfig"), []byte(lines), 0o600))
	for _, k := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME"} {
		t.Setenv(k, home)
	}
}

func TestTagListing_IgnoresColumnConfig(t *testing.T) {
	userGitConfig(t, "[column]\n\tui = always\n")
	dir := newRepo(t)
	run(t, dir, "tag", "v1.0.0")
	run(t, dir, "tag", "v1.1.0")
	run(t, dir, "tag", "v1.2.0")

	svc := NewService(Config{Path: dir})
	latest, err := svc.GetLatestTag()
	require.NoError(t, err)
	assert.Equal(t, "1.2.0", latest.String())

	all, err := svc.GetAllTags()
	require.NoError(t, err)
	assert.Equal(t, []string{"1.0.0", "1.1.0", "1.2.0"}, versionStrings(all))

	_, err = svc.resolveVersionTag(version.New(1, 1, 0))
	assert.NoError(t, err)
}

func TestLog_IgnoresShowSignatureAndLogEncoding(t *testing.T) {
	if _, err := exec.LookPath("ssh-keygen"); err != nil {
		t.Skip("ssh-keygen not available")
	}
	keyDir := t.TempDir()
	key := filepath.Join(keyDir, "id")
	out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "rupert@example.com", "-f", key).CombinedOutput()
	require.NoError(t, err, string(out))
	pub, err := os.ReadFile(key + ".pub")
	require.NoError(t, err)
	signers := filepath.Join(keyDir, "allowed")
	require.NoError(t, os.WriteFile(signers, []byte("rupert@example.com "+string(pub)), 0o600))
	userGitConfig(t, "[log]\n\tshowSignature = true\n[i18n]\n\tlogOutputEncoding = ISO-8859-1\n"+
		"[gpg]\n\tformat = ssh\n[gpg \"ssh\"]\n\tallowedSignersFile = "+filepath.ToSlash(signers)+"\n")

	dir := newRepo(t)
	run(t, dir, "-c", "user.signingkey="+key+".pub", "commit", "-q", "-S", "--allow-empty", "-m", "fix: Gerald café")

	commits, err := NewService(Config{Path: dir}).GetAllCommits()
	require.NoError(t, err)
	assert.Equal(t, []string{"fix: Gerald café", "feat: first"}, messages(commits))
	assert.Regexp(t, `^[0-9a-f]{40}$`, commits[0].Hash)
	assert.Equal(t, "Rupert", commits[0].Author)
}

func TestCreateTag_UsesConfiguredIdentity(t *testing.T) {
	userGitConfig(t, "[user]\n\tuseConfigOnly = true\n")
	dir := newRepo(t)
	run(t, dir, "config", "--unset", "user.name") // newRepo sets one for CI; this test needs none
	run(t, dir, "config", "--unset", "user.email")
	// The test helper sets an identity per call; without one git must refuse.
	svc := NewService(Config{Path: dir})
	require.Error(t, svc.CreateTag("v1.0.0", "Release v1.0.0"))

	svc = NewService(Config{Path: dir, UserName: "Arthur", UserEmail: "arthur@example.com"})
	require.NoError(t, svc.CreateTag("v1.0.0", "Release v1.0.0"))
	assert.Contains(t, run(t, dir, "cat-file", "-p", "refs/tags/v1.0.0"), "tagger Arthur <arthur@example.com>")
}

func TestResolveVersionTag_PrefersReachableForm(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "v1.0.0")
	run(t, dir, "checkout", "-q", "-b", "gerald")
	run(t, dir, "commit", "-q", "--allow-empty", "-m", "fix: elsewhere")
	run(t, dir, "tag", "1.0.0")
	run(t, dir, "checkout", "-q", "main")
	want := strings.TrimSpace(run(t, dir, "rev-parse", "--short=8", "v1.0.0^{commit}"))

	svc := NewService(Config{Path: dir})
	tag, err := svc.resolveVersionTag(version.New(1, 0, 0))
	require.NoError(t, err)
	assert.Equal(t, "v1.0.0", tag)

	history, err := svc.GetTagHistory()
	require.NoError(t, err)
	assert.Equal(t, []string{"v1.0.0"}, tagNamesOf(history))
	assert.Equal(t, want, history[0].Hash)
}

func TestCreateVersionTag_RefusesExistingOtherPrefix(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "checkout", "-q", "-b", "gerald")
	run(t, dir, "commit", "-q", "--allow-empty", "-m", "feat: elsewhere")
	run(t, dir, "tag", "1.1.0")
	run(t, dir, "checkout", "-q", "main")

	svc := NewService(Config{Path: dir, UserName: "Arthur", UserEmail: "arthur@example.com"})
	err := svc.CreateVersionTag(version.New(1, 1, 0))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "tag 1.1.0 already exists")

	require.NoError(t, svc.CreateVersionTag(version.New(1, 2, 0)))
}

func TestTags_BuildMetadataTiesBreakByCreationDate(t *testing.T) {
	dir := newRepo(t)
	t.Setenv("GIT_COMMITTER_DATE", "2024-01-01T10:00:00Z")
	run(t, dir, "tag", "-a", "-m", "b", "v1.0.0+b")
	t.Setenv("GIT_COMMITTER_DATE", "2024-02-01T10:00:00Z")
	run(t, dir, "tag", "-a", "-m", "a", "v1.0.0+a")

	svc := NewService(Config{Path: dir})
	all, err := svc.GetAllTags()
	require.NoError(t, err)
	assert.Equal(t, []string{"1.0.0+b", "1.0.0+a"}, versionStrings(all))

	history, err := svc.GetTagHistory()
	require.NoError(t, err)
	assert.Equal(t, []string{"v1.0.0+a", "v1.0.0+b"}, tagNamesOf(history))
}

func TestParseConventionalCommit_BreakingBeforeTrailers(t *testing.T) {
	tests := map[string]string{
		"trailer after":    "BREAKING CHANGE: gone\n\nCo-authored-by: Arthur <a@example.com>",
		"squash separator": "* feat: Rupert\n\nBREAKING CHANGE: gone\n\n---------\n\nCo-authored-by: Arthur <a@example.com>",
		"two trailers":     "Prose.\n\nBREAKING CHANGE: gone\n\nReviewed-by: Gerald\n\nCo-authored-by: Arthur <a@example.com>",
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			cc := ParseConventionalCommit(Commit{Message: "fix: tiny", Body: body})
			assert.True(t, cc.Breaking)
			assert.Contains(t, cc.Footer, "Co-authored-by")
			assert.NotContains(t, cc.Body, "BREAKING")
		})
	}

	prose := Commit{Message: "fix: tiny", Body: "BREAKING CHANGE: in prose\n\nSome closing words.\n\nCo-authored-by: Arthur <a@example.com>"}
	assert.False(t, ParseConventionalCommit(prose).Breaking)
}

func TestIsClean_SeesUntrackedWhenConfiguredToHideThem(t *testing.T) {
	userGitConfig(t, "[status]\n\tshowUntrackedFiles = no\n")
	dir := newRepo(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "new.txt"), []byte("x"), 0o644))

	clean, err := NewService(Config{Path: dir}).IsClean()
	require.NoError(t, err)
	assert.False(t, clean)
}

func TestSigning_SSHKeyNeedsNoGpgFormatConfig(t *testing.T) {
	if _, err := exec.LookPath("ssh-keygen"); err != nil {
		t.Skip("ssh-keygen not available")
	}
	userGitConfig(t, "")
	key := filepath.Join(t.TempDir(), "id")
	out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", key).CombinedOutput()
	require.NoError(t, err, string(out))

	dir := newRepo(t)
	svc := NewService(Config{Path: dir, SigningKey: key + ".pub", UserName: "Arthur", UserEmail: "arthur@example.com"})
	require.NoError(t, svc.CreateTag("v1.0.0", "Release v1.0.0"))
	assert.Contains(t, run(t, dir, "cat-file", "-p", "refs/tags/v1.0.0"), "BEGIN SSH SIGNATURE")

	require.NoError(t, svc.CommitEmpty("Arthur", "arthur@example.com", "chore: signed"))
	assert.Contains(t, run(t, dir, "cat-file", "-p", "HEAD"), "BEGIN SSH SIGNATURE")
}

func TestIsSSHSigningKey(t *testing.T) {
	for key, want := range map[string]bool{
		"/home/rupert/.ssh/id_ed25519": true, "~/key.pub": true, "ssh-ed25519 AAAA": true, "key::ssh-ed25519 AAAA": true,
		"ABCD1234": false, "rupert@example.com": false, "ABCD1234!": false, "": false,
	} {
		assert.Equal(t, want, isSSHSigningKey(key), key)
	}
}

func TestShallowError(t *testing.T) {
	assert.ErrorIs(t, shallowError("true\n"), ErrShallowClone)
	assert.NoError(t, shallowError("false\n"))
	err := shallowError("--is-shallow-repository\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "git "+MinGitVersion)
}

func TestValidateClean_ErrorPrefixOnce(t *testing.T) {
	err := NewService(Config{Path: t.TempDir()}).ValidateClean()
	require.Error(t, err)
	assert.Equal(t, 1, strings.Count(err.Error(), "failed to check repository status"))
}

func TestGitEnv_NarrowsLocale(t *testing.T) {
	got := gitEnv([]string{"PATH=/bin", "LC_ALL=de_DE.UTF-8", "LANGUAGE=de", "LC_MESSAGES=de_DE", "LC_CTYPE=en_GB.UTF-8", "GIT_DIR=/x"})
	assert.Equal(t, []string{"PATH=/bin", "LC_CTYPE=en_GB.UTF-8", "LC_MESSAGES=C"}, got)
}

func TestSinceTag_OnlyAMissingTagMeansStartOfHistory(t *testing.T) {
	zero := version.New(0, 0, 0)

	tag, err := NewService(Config{Path: newRepo(t)}).sinceTag(zero)
	require.NoError(t, err)
	assert.Empty(t, tag)

	_, err = NewService(Config{Path: newRepo(t)}).sinceTag(version.New(1, 0, 0))
	assert.ErrorIs(t, err, errTagNotFound)

	_, err = NewService(Config{Path: t.TempDir()}).sinceTag(zero)
	require.Error(t, err, "a git failure must not read as an unreleased repository")
	assert.NotErrorIs(t, err, errTagNotFound)
}

func TestReachableTags_PropagatesGitErrors(t *testing.T) {
	_, err := NewService(Config{Path: t.TempDir()}).reachableTags()
	assert.Error(t, err)
}

func TestParseCreated(t *testing.T) {
	got, err := parseCreated(" 1700000000 ")
	require.NoError(t, err)
	assert.Equal(t, int64(1700000000), got)

	got, err = parseCreated("")
	require.NoError(t, err)
	assert.Zero(t, got)

	_, err = parseCreated("yesterday")
	assert.Error(t, err)
}

func TestResolveVersionTag_SafeForConcurrentUse(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "v1.0.0")
	run(t, dir, "tag", "1.0.0")
	run(t, dir, "tag", "v1.1.0")
	svc := NewService(Config{Path: dir})

	var wg sync.WaitGroup
	got := make([]string, 8)
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i], _ = svc.resolveVersionTag(version.New(1, i%2, 0))
		}()
	}
	wg.Wait()

	for i, name := range got {
		want := "1.0.0"
		if i%2 == 1 {
			want = "v1.1.0"
		}
		assert.Equal(t, want, name)
	}
}

func TestCreateTag_RefreshesTagCaches(t *testing.T) {
	dir := newRepo(t)
	svc := NewService(Config{Path: dir})
	_, err := svc.resolveVersionTag(version.New(1, 0, 0))
	require.ErrorIs(t, err, errTagNotFound)

	require.NoError(t, svc.CreateTag("v1.0.0", "Release v1.0.0"))

	name, err := svc.resolveVersionTag(version.New(1, 0, 0))
	require.NoError(t, err)
	assert.Equal(t, "v1.0.0", name)
}

func TestGetCurrentVersion_UnbornBranchWithTags(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "v1.0.0")
	run(t, dir, "checkout", "-q", "--orphan", "arthur")

	_, err := NewService(Config{Path: dir}).GetCurrentVersion()

	assert.ErrorIs(t, err, ErrUnbornHead)
}

func TestGetCommits_TrackedFileNamedLikeATagRef(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "v1.0.0")
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "refs", "tags"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "refs", "tags", "v1.0.0"), []byte("Rupert\n"), 0o600))
	run(t, dir, "add", ".")
	run(t, dir, "commit", "-q", "-m", "fix: Gerald adds a confusing file")
	svc := NewService(Config{Path: dir})

	since, err := svc.GetCommitsSinceTag("v1.0.0")
	require.NoError(t, err)
	require.NotEmpty(t, since)
	assert.Equal(t, "fix: Gerald adds a confusing file", since[0].Message)

	upTo, err := svc.GetCommitsUpToTag("v1.0.0")
	require.NoError(t, err)
	assert.Equal(t, "feat: first", upTo[0].Message)
}

func TestCommit_IgnoredFileErrorHasOnePrefix(t *testing.T) {
	dir := newRepo(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("Gerald.md\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Gerald.md"), []byte("x\n"), 0o600))

	err := NewService(Config{Path: dir}).Commit("Gerald.md", "Rupert", "rupert@example.com", "docs: Gerald")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to add file Gerald.md")
	assert.NotContains(t, err.Error(), "failed to add file to git")
}

func TestCommit_NotARepositoryFails(t *testing.T) {
	err := NewService(Config{Path: t.TempDir()}).Commit("Gerald.md", "Rupert", "rupert@example.com", "docs: Gerald")

	assert.Error(t, err)
}

func TestGetTagHistory_DateIgnoresLocale(t *testing.T) {
	t.Setenv("LC_TIME", "fr_FR.UTF-8")
	dir := newRepo(t)
	cmd := exec.Command("git", "-C", dir, "-c", "user.name=Rupert", "-c", "user.email=rupert@example.com", "-c", "tag.gpgsign=false", "tag", "-a", "v1.0.0", "-m", "Release")
	cmd.Env = append(os.Environ(), "GIT_COMMITTER_DATE=2026-12-20T17:32:01+0000")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))

	infos, err := NewService(Config{Path: dir}).GetTagHistory()

	require.NoError(t, err)
	require.NotEmpty(t, infos)
	assert.Equal(t, "20 December 2026 at 17:32:01", infos[0].Date)
}

func TestFormatTagDate(t *testing.T) {
	assert.Equal(t, "01 January 2024 at 09:05:00", formatTagDate("2024-01-01T09:05:00+05:30"))
	assert.Equal(t, "garbage", formatTagDate("garbage"))
}

func TestCreateTag_RejectsOptionLikeName(t *testing.T) {
	dir := newRepo(t)

	err := NewService(Config{Path: dir}).CreateTag("--delete", "x")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "must not start with '-'")
}

func TestCommitEmpty_EmptyIdentityKeepsGitConfig(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "config", "user.name", "Arthur")
	run(t, dir, "config", "user.email", "arthur@example.com")

	require.NoError(t, NewService(Config{Path: dir}).CommitEmpty("", "", "chore: Gerald"))

	assert.Equal(t, "Arthur\n", run(t, dir, "log", "-1", "--format=%an"))
}

func TestPushTag_TimesOutOnAStalledPush(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell hooks are not portable to Windows")
	}
	origin := t.TempDir()
	run(t, origin, "init", "-q", "--bare")
	dir := newRepo(t)
	run(t, dir, "remote", "add", "origin", origin)
	run(t, dir, "tag", "v1.0.0")
	hook := filepath.Join(dir, ".git", "hooks", "pre-push")
	require.NoError(t, os.WriteFile(hook, []byte("#!/bin/sh\nsleep 30\n"), 0o755))
	oldTimeout, oldGrace := pushTimeout, pushKillGrace
	pushTimeout, pushKillGrace = 300*time.Millisecond, 500*time.Millisecond
	t.Cleanup(func() { pushTimeout, pushKillGrace = oldTimeout, oldGrace })

	err := NewService(Config{Path: dir}).PushTag("v1.0.0")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "timed out")
}

func TestPushTag_Success(t *testing.T) {
	origin := t.TempDir()
	run(t, origin, "init", "-q", "--bare")
	dir := newRepo(t)
	run(t, dir, "remote", "add", "origin", origin)
	run(t, dir, "tag", "v1.0.0")

	require.NoError(t, NewService(Config{Path: dir}).PushTag("v1.0.0"))

	assert.Contains(t, run(t, origin, "tag", "-l"), "v1.0.0")
}

func TestPushTag_FailureNamesTheTag(t *testing.T) {
	dir := newRepo(t)
	run(t, dir, "tag", "v1.0.0")

	err := NewService(Config{Path: dir}).PushTag("v1.0.0")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to push tag v1.0.0")
}

func TestRequireOrigin(t *testing.T) {
	dir := newRepo(t)
	svc := NewService(Config{Path: dir})

	err := svc.RequireOrigin()
	require.Error(t, err)
	assert.Contains(t, err.Error(), `no remote named "origin"`)

	run(t, dir, "remote", "add", "origin", t.TempDir())
	assert.NoError(t, svc.RequireOrigin())
}
