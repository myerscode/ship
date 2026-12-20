package git

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/myerscode/ship/internal/version"

	"github.com/purpleclay/gitz/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTagDates_AnnotatedUsesTaggerDateLightweightUsesCommitDate(t *testing.T) {
	gittest.InitRepository(t)

	t.Setenv("GIT_COMMITTER_DATE", "2021-03-04T12:00:00Z")
	t.Setenv("GIT_AUTHOR_DATE", "2021-03-04T12:00:00Z")
	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: Rupert feature")
	require.NoError(t, exec.Command("git", "-c", "tag.gpgSign=false", "tag", "1.0.0").Run())

	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "fix: Gerald fix")
	t.Setenv("GIT_COMMITTER_DATE", "2022-05-06T08:00:00Z")
	require.NoError(t, exec.Command("git", "-c", "tag.gpgSign=false", "tag", "-a", "v1.1.0", "-m", "Arthur release").Run())

	svc := NewService(Config{Path: "."})
	dates, err := svc.GetTagDates()
	require.NoError(t, err)
	assert.True(t, dates["1.0.0"].Equal(time.Date(2021, 3, 4, 12, 0, 0, 0, time.UTC)), "lightweight tag: commit date")
	assert.True(t, dates["1.1.0"].Equal(time.Date(2022, 5, 6, 8, 0, 0, 0, time.UTC)), "annotated tag: tagger date")

	single, err := svc.GetVersionTagDate(version.New(1, 1, 0))
	require.NoError(t, err)
	assert.True(t, single.Equal(dates["1.1.0"]))
}

func TestParseTagDates_UsesLocalTimeZone(t *testing.T) {
	old := time.Local
	time.Local = time.FixedZone("Arthur", 10*60*60)
	t.Cleanup(func() { time.Local = old })

	// 23:30 at -05:00 is 15:30 the next day in the +10:00 local zone.
	recs := parseTagDates("v1.0.0\t2024-01-01T23:30:00-05:00\n")
	require.Equal(t, "v1.0.0", recs[0].name)
	assert.Equal(t, "2024-01-02", recs[0].date.Format("2006-01-02"))
	assert.Equal(t, time.Local, recs[0].date.Location())
}

func TestTagDates_TaggerlessAnnotatedTagFallsBackToTargetCommitDate(t *testing.T) {
	gittest.InitRepository(t)
	t.Setenv("GIT_COMMITTER_DATE", "2020-02-03T04:05:06Z")
	t.Setenv("GIT_AUTHOR_DATE", "2020-02-03T04:05:06Z")
	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: Rupert feature")

	head, err := exec.Command("git", "rev-parse", "HEAD").Output()
	require.NoError(t, err)
	obj := "object " + strings.TrimSpace(string(head)) + "\ntype commit\ntag v1.0.0\n\nArthur legacy tag\n"
	hash := exec.Command("git", "hash-object", "-t", "tag", "--literally", "-w", "--stdin")
	hash.Stdin = strings.NewReader(obj)
	tagObj, err := hash.Output()
	require.NoError(t, err)
	require.NoError(t, exec.Command("git", "update-ref", "refs/tags/v1.0.0", strings.TrimSpace(string(tagObj))).Run())

	want := time.Date(2020, 2, 3, 4, 5, 6, 0, time.UTC)
	svc := NewService(Config{Path: "."})
	dates, err := svc.GetTagDates()
	require.NoError(t, err)
	assert.True(t, dates["1.0.0"].Equal(want), "got %s", dates["1.0.0"])

	single, err := svc.GetVersionTagDate(version.New(1, 0, 0))
	require.NoError(t, err)
	assert.True(t, single.Equal(want), "got %s", single)
}

func TestGetTagDates_BothPrefixesUsesTagReachableFromHead(t *testing.T) {
	gittest.InitRepository(t)
	git := func(args ...string) {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-c", "tag.gpgSign=false"}, args...)...).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	commit := func(file, msg, date string) {
		t.Setenv("GIT_COMMITTER_DATE", date)
		t.Setenv("GIT_AUTHOR_DATE", date)
		gittest.WriteFile(t, file, file, 0644)
		gittest.StageFile(t, file)
		gittest.Commit(t, msg)
	}

	commit("a.txt", "feat: Rupert feature", "2024-01-01T10:00:00Z")
	git("tag", "v1.0.0")
	git("checkout", "-q", "-b", "gerald")
	commit("b.txt", "feat: Gerald feature", "2025-06-06T10:00:00Z")
	git("tag", "1.0.0")
	git("checkout", "-q", "-")

	svc := NewService(Config{Path: "."})
	dates, err := svc.GetTagDates()
	require.NoError(t, err)
	assert.True(t, dates["1.0.0"].Equal(time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)), "reachable v1.0.0, got %s", dates["1.0.0"])

	// Once both are reachable the unprefixed tag wins, as in resolveVersionTag.
	git("merge", "-q", "--no-edit", "gerald")
	svc = NewService(Config{Path: "."}) // reachability is cached per service
	dates, err = svc.GetTagDates()
	require.NoError(t, err)
	assert.True(t, dates["1.0.0"].Equal(time.Date(2025, 6, 6, 10, 0, 0, 0, time.UTC)), "both reachable, got %s", dates["1.0.0"])
}

func TestGetTagDates_ErrorCarriesGitStderr(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	_, err := NewService(Config{Path: dir}).GetTagDates()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not a git repository")
}

func TestLoadTagCache_FillsCacheWithoutError(t *testing.T) {
	gittest.InitRepository(t)
	svc := NewService(Config{Path: "."})
	require.NoError(t, svc.LoadTagCache())
	assert.NotNil(t, svc.tagNames)
}

func TestGetTagHistory_TaggerlessAnnotatedTagShowsTheCommitDate(t *testing.T) {
	gittest.InitRepository(t)
	t.Setenv("GIT_COMMITTER_DATE", "2020-02-03T04:05:06Z")
	t.Setenv("GIT_AUTHOR_DATE", "2020-02-03T04:05:06Z")
	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: Rupert feature")
	head, err := exec.Command("git", "rev-parse", "HEAD").Output()
	require.NoError(t, err)
	obj := "object " + strings.TrimSpace(string(head)) + "\ntype commit\ntag v1.0.0\n\nArthur legacy tag\n"
	hash := exec.Command("git", "hash-object", "-t", "tag", "--literally", "-w", "--stdin")
	hash.Stdin = strings.NewReader(obj)
	tagObj, err := hash.Output()
	require.NoError(t, err)
	require.NoError(t, exec.Command("git", "update-ref", "refs/tags/v1.0.0", strings.TrimSpace(string(tagObj))).Run())

	infos, err := NewService(Config{Path: "."}).GetTagHistory()

	require.NoError(t, err)
	require.Equal(t, []string{"v1.0.0"}, tagNamesOf(infos))
	assert.Contains(t, infos[0].Date, "03 February 2020")
}
