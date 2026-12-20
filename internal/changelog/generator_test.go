package changelog

import (
	"fmt"
	"math/rand"
	"os/exec"
	"reflect"
	"testing"
	"testing/quick"
	"time"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/version"

	"github.com/purpleclay/gitz/gittest"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestGenerator(t *testing.T) *Generator {
	t.Helper()
	gittest.InitRepository(t)
	svc := git.NewService(git.Config{Path: "."})
	return NewGenerator(svc, nil)
}

func TestGenerateForAllTags_NoTags(t *testing.T) {
	gen := newTestGenerator(t)
	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestGenerateForAllTags_SingleTag(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: initial feature")
	gittest.Tag(t, "v1.0.0")

	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	assert.Equal(t, []string{"1.0.0"}, versionsOf(entries))
	assert.Equal(t, []string{"initial feature"}, sectionDescs(entries[0], "New Features"))
}

func TestGenerateForAllTags_MultipleTags(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: first feature")
	gittest.Tag(t, "v1.0.0")

	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "fix: a bug fix")
	gittest.Tag(t, "v1.0.1")

	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	// Newest first
	require.Equal(t, []string{"1.0.1", "1.0.0"}, versionsOf(entries))
	assert.Equal(t, []string{"a bug fix"}, sectionDescs(entries[0], "Bug Fixes"))
	assert.Equal(t, []string{"first feature"}, sectionDescs(entries[1], "New Features"))
}

func TestGenerateForLatestTag_OneTag(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: something")
	gittest.Tag(t, "v1.0.0")

	entry, err := gen.GenerateForLatestTag()
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", entry.Version.String())
	assert.Equal(t, "something", entry.Sections["New Features"][0].Description)
}

func TestGenerateForMissingTags_SkipsPresentAnywhere(t *testing.T) {
	gen := newTestGenerator(t)

	for _, tag := range []string{"v1.0.0", "v1.1.0", "v2.0.0"} {
		gittest.WriteFile(t, tag+".txt", tag, 0644)
		gittest.StageFile(t, tag+".txt")
		gittest.Commit(t, "feat: "+tag)
		gittest.Tag(t, tag)
	}

	entries, err := gen.GenerateForMissingTags(map[string]bool{"1.1.0": true})
	require.NoError(t, err)
	var got []string
	for _, e := range entries {
		got = append(got, e.Version.String())
	}
	assert.Equal(t, []string{"2.0.0", "1.0.0"}, got)
}

func TestGenerateForLatestTag_Success(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: first")
	gittest.Tag(t, "v1.0.0")

	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "fix: second")
	gittest.Tag(t, "v1.0.1")

	entry, err := gen.GenerateForLatestTag()
	require.NoError(t, err)
	assert.Equal(t, "1.0.1", entry.Version.String())
	assert.Equal(t, []string{"second"}, sectionDescs(*entry, "Bug Fixes"))
}

func TestGenerateForUpcomingVersion(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: tagged feature")
	gittest.Tag(t, "v1.0.0")

	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "feat: upcoming feature")
	gittest.WriteFile(t, "c.txt", "c", 0644)
	gittest.StageFile(t, "c.txt")
	gittest.Commit(t, "fix: upcoming fix")

	upcoming := version.New(1, 1, 0)
	entry, err := gen.GenerateForUpcomingVersion(upcoming)
	require.NoError(t, err)
	assert.Equal(t, "1.1.0", entry.Version.String())
	assert.Equal(t, []string{"upcoming feature"}, sectionDescs(*entry, "New Features"))
	assert.Equal(t, []string{"upcoming fix"}, sectionDescs(*entry, "Bug Fixes"))
}

func TestGenerateForUpcomingVersion_NoTags(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: first ever")

	upcoming := version.New(1, 0, 0)
	entry, err := gen.GenerateForUpcomingVersion(upcoming)
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", entry.Version.String())
	assert.Equal(t, []string{"first ever"}, sectionDescs(*entry, "New Features"))
}

func TestCommitCategorization(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: a feature")
	gittest.Tag(t, "v1.0.0")

	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "feat!: breaking change")
	gittest.WriteFile(t, "c.txt", "c", 0644)
	gittest.StageFile(t, "c.txt")
	gittest.Commit(t, "perf: speed improvement")
	gittest.WriteFile(t, "d.txt", "d", 0644)
	gittest.StageFile(t, "d.txt")
	gittest.Commit(t, "refactor: restructure code")
	gittest.WriteFile(t, "e.txt", "e", 0644)
	gittest.StageFile(t, "e.txt")
	gittest.Commit(t, "docs: update readme")
	gittest.WriteFile(t, "f.txt", "f", 0644)
	gittest.StageFile(t, "f.txt")
	gittest.Commit(t, "fix: a bug")

	upcoming := version.New(2, 0, 0)
	entry, err := gen.GenerateForUpcomingVersion(upcoming)
	require.NoError(t, err)

	// Breaking -> Breaking Changes
	assert.Equal(t, []string{"breaking change"}, sectionDescs(*entry, "Breaking Changes"))
	// perf -> Performance Improvements
	assert.Equal(t, []string{"speed improvement"}, sectionDescs(*entry, "Performance Improvements"))
	// refactor -> Refactors
	assert.Equal(t, []string{"restructure code"}, sectionDescs(*entry, "Refactors"))
	// fix -> Bug Fixes
	assert.Equal(t, []string{"a bug"}, sectionDescs(*entry, "Bug Fixes"))
	// docs -> Documentation Changes
	assert.Equal(t, []string{"update readme"}, sectionDescs(*entry, "Documentation Changes"))
}

func TestGenerateForAllTags_MixedPrefixes(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: first feature")
	gittest.Tag(t, "1.0.0")

	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "fix: a bug fix")
	gittest.Tag(t, "v1.0.1")

	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	assert.Equal(t, []string{"1.0.1", "1.0.0"}, versionsOf(entries))
}

func TestCategoriseCommits(t *testing.T) {
	v := version.New(1, 0, 0)
	gen := &Generator{types: config.ChangelogTypes()}

	commits := []git.ConventionalCommit{
		{Type: "feat", Description: "new feature"},
		{Type: "fix", Description: "bug fix"},
		{Type: "perf", Description: "speed up"},
		{Type: "refactor", Description: "restructure"},
		{Type: "feat", Breaking: true, Description: "breaking"},
		{Type: "docs", Description: "update readme"},
		{Type: "chore", Description: "update deps"},
	}

	entry := gen.categoriseCommits(v, commits)

	assert.Equal(t, v, entry.Version)
	assert.NotEmpty(t, entry.Date)

	// feat -> New Features (only the non-breaking one)
	assert.Equal(t, []string{"new feature"}, sectionDescs(entry, "New Features"))

	// breaking -> Breaking Changes
	assert.Equal(t, []string{"breaking"}, sectionDescs(entry, "Breaking Changes"))

	// fix -> Bug Fixes
	assert.Equal(t, []string{"bug fix"}, sectionDescs(entry, "Bug Fixes"))

	// perf -> Performance Improvements
	assert.Equal(t, []string{"speed up"}, sectionDescs(entry, "Performance Improvements"))

	// refactor -> Refactors
	assert.Equal(t, []string{"restructure"}, sectionDescs(entry, "Refactors"))

	// docs -> Documentation Changes
	assert.Equal(t, []string{"update readme"}, sectionDescs(entry, "Documentation Changes"))

	// chore -> Chores
	assert.Equal(t, []string{"update deps"}, sectionDescs(entry, "Chores"))
}

func TestBreakingAlwaysBreakingChanges(t *testing.T) {
	// Property 4: For any conventional commit with Breaking=true and any arbitrary
	// type string, categoriseCommits SHALL place that commit in "Breaking Changes".

	f := func(commitType string, header string) bool {
		if commitType == "" {
			return true
		}

		v := version.New(1, 0, 0)
		types := config.TypeMapping{commitType: header}
		gen := &Generator{types: types}

		commit := git.ConventionalCommit{
			Type:        commitType,
			Breaking:    true,
			Description: "some breaking change",
		}

		entry := gen.categoriseCommits(v, []git.ConventionalCommit{commit})

		// Must appear in Breaking Changes
		if len(entry.Sections["Breaking Changes"]) != 1 {
			return false
		}

		// Must NOT appear in any other section
		for header, commits := range entry.Sections {
			if header != "Breaking Changes" && len(commits) > 0 {
				return false
			}
		}

		return true
	}

	cfg := &quick.Config{MaxCount: 100}
	if err := quick.Check(f, cfg); err != nil {
		t.Errorf("Property violated: breaking changes must always map to Breaking Changes: %v", err)
	}
}

// randomTypeMapping generates random TypeMapping values for property tests.
type randomTypeMapping config.TypeMapping

func (randomTypeMapping) Generate(r *rand.Rand, size int) reflect.Value {
	typeKeys := []string{"feat", "fix", "perf", "refactor", "docs", "ci", "build", "test", "chore", "style", "improvement", "deps"}
	headers := []string{"New Features", "Bug Fixes", "Performance Improvements", "Refactors", "Documentation Changes", "Build System", "Dependencies", "Infrastructure"}

	m := make(config.TypeMapping)
	count := r.Intn(size + 1)
	for i := 0; i < count; i++ {
		k := typeKeys[r.Intn(len(typeKeys))]
		m[k] = headers[r.Intn(len(headers))]
	}
	return reflect.ValueOf(randomTypeMapping(m))
}

// randomCommitSlice generates random slices of non-breaking ConventionalCommits.
type randomCommitSlice []git.ConventionalCommit

func (randomCommitSlice) Generate(r *rand.Rand, size int) reflect.Value {
	typeKeys := []string{"feat", "fix", "perf", "refactor", "docs", "ci", "build", "test", "chore", "style", "improvement", "deps", "unknown", "misc"}

	count := r.Intn(size + 1)
	commits := make([]git.ConventionalCommit, count)
	for i := 0; i < count; i++ {
		commits[i] = git.ConventionalCommit{
			Type:        typeKeys[r.Intn(len(typeKeys))],
			Breaking:    false,
			Description: "commit description",
		}
	}
	return reflect.ValueOf(randomCommitSlice(commits))
}

// TestCategorisationMatchesMapping verifies Property 5: Categorisation matches the resolved mapping.
func TestCategorisationMatchesMapping(t *testing.T) {
	f := func(mapping randomTypeMapping, commits randomCommitSlice) bool {
		v := version.New(1, 0, 0)
		gen := &Generator{types: config.TypeMapping(mapping)}

		entry := gen.categoriseCommits(v, []git.ConventionalCommit(commits))

		// Count expected commits per header
		expectedCounts := make(map[string]int)
		for _, commit := range commits {
			header, exists := mapping[commit.Type]
			if exists {
				expectedCounts[header]++
			}
		}

		// Verify counts match
		for header, expectedCount := range expectedCounts {
			if len(entry.Sections[header]) != expectedCount {
				return false
			}
		}

		// Verify no unexpected sections
		for header, sectionCommits := range entry.Sections {
			if expectedCounts[header] == 0 && len(sectionCommits) > 0 {
				return false
			}
		}

		return true
	}

	cfg := &quick.Config{MaxCount: 100}
	if err := quick.Check(f, cfg); err != nil {
		t.Errorf("Property violated: categorisation must match the resolved mapping: %v", err)
	}
}

func TestCategoriseCommits_UsesClockForDate(t *testing.T) {
	fixedTime := time.Date(2025, time.March, 15, 0, 0, 0, 0, time.UTC)
	gen := &Generator{
		types: config.ChangelogTypes(),
		Clock: func() time.Time { return fixedTime },
	}

	commits := []git.ConventionalCommit{
		{Type: "feat", Description: "new thing"},
	}

	entry := gen.categoriseCommits(version.New(1, 0, 0), commits)

	assert.Equal(t, "March 15, 2025", entry.Date)
}

func TestCategoriseCommits_DefaultsToTimeNow(t *testing.T) {
	gen := &Generator{types: config.ChangelogTypes()}
	before := time.Now()

	commits := []git.ConventionalCommit{
		{Type: "feat", Description: "new thing"},
	}

	entry := gen.categoriseCommits(version.New(1, 0, 0), commits)

	// Today's date, read between two clock reads so a midnight rollover cannot flake it.
	after := time.Now()
	assert.Contains(t, []string{before.Format("January 2, 2006"), after.Format("January 2, 2006")}, entry.Date)
}

func TestGenerateForAllTags_UsesTagDateNotClock(t *testing.T) {
	gen := newTestGenerator(t)
	gen.Clock = func() time.Time { return time.Date(2030, 6, 1, 0, 0, 0, 0, time.UTC) }

	t.Setenv("GIT_COMMITTER_DATE", "2021-03-04T12:00:00Z")
	t.Setenv("GIT_AUTHOR_DATE", "2021-03-04T12:00:00Z")
	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: Rupert feature")
	gittest.Tag(t, "v1.0.0")

	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	require.Equal(t, []string{"1.0.0"}, versionsOf(entries))
	assert.Equal(t, "March 4, 2021", entries[0].Date)
}

func TestGenerateForAllTags_KeepsTagsWithoutRelevantCommits(t *testing.T) {
	gen := newTestGenerator(t)

	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: Rupert feature")
	gittest.Tag(t, "v1.0.0")

	gittest.WriteFile(t, "b.txt", "b", 0644)
	gittest.StageFile(t, "b.txt")
	gittest.Commit(t, "chore: Gerald housekeeping")
	gittest.Tag(t, "v1.0.1")

	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	require.Equal(t, []string{"1.0.1", "1.0.0"}, versionsOf(entries))

	tags, err := gen.git.GetAllTags()
	require.NoError(t, err)
	cl := &Changelog{Entries: entries}
	assert.False(t, ValidateWithTags(cl, tags).HasIssues(), "every tag has an entry, so validate agrees with regenerate")
}

func TestCategoriseCommits_UsesConfiguredDateFormat(t *testing.T) {
	viper.Set("changelog-date-format", "02/01/2006")
	t.Cleanup(func() { viper.Set("changelog-date-format", "") })

	gen := &Generator{types: config.ChangelogTypes(), Clock: func() time.Time { return time.Date(2025, 3, 9, 0, 0, 0, 0, time.UTC) }}
	entry := gen.categoriseCommits(version.New(1, 0, 0), nil)
	assert.Equal(t, "09/03/2025", entry.Date)

	cl := &Changelog{Entries: []ChangelogEntry{entry}}
	assert.False(t, Validate(cl).HasIssues(), "validate accepts the configured format")
}

func TestCategoriseCommits_ExcludedTypeStaysExcludedWhenBreaking(t *testing.T) {
	viper.Set("exclude-types", []string{"chore"})
	t.Cleanup(func() { viper.Set("exclude-types", nil) })

	gen := NewGenerator(nil, nil)
	entry := gen.categoriseCommits(version.New(2, 0, 0), []git.ConventionalCommit{
		{Type: "chore", Description: "Rupert housekeeping", Breaking: true},
		{Type: "feat", Description: "Gerald feature", Breaking: true},
	})

	assert.Equal(t, []string{"Gerald feature"}, sectionDescs(entry, "Breaking Changes"))
}

func TestGenerate_IgnoresTagsNotReachableFromHead(t *testing.T) {
	gen := newTestGenerator(t)
	commit := func(file, msg string) {
		gittest.WriteFile(t, file, msg, 0644)
		gittest.StageFile(t, file)
		gittest.Commit(t, msg)
	}
	commit("a.txt", "feat: Rupert")
	gittest.Tag(t, "v1.0.0")
	require.NoError(t, exec.Command("git", "checkout", "-q", "-b", "gerald").Run())
	commit("b.txt", "feat: Gerald")
	gittest.Tag(t, "v1.5.0")
	require.NoError(t, exec.Command("git", "checkout", "-q", "-").Run())
	commit("c.txt", "fix: Arthur")
	gittest.Tag(t, "v1.0.1")

	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	assert.Equal(t, []string{"1.0.1", "1.0.0"}, versionsOf(entries), "the unmerged v1.5.0 is left out")

	latest, err := gen.GenerateForLatestTag()
	require.NoError(t, err)
	assert.Equal(t, "1.0.1", latest.Version.String())
}

func TestIsShipReleaseCommit(t *testing.T) {
	for _, m := range []string{"chore: update changelog for v1.2.3", "v1.2.3 release", "v2.0.0-rc.1 release", "chore: update changelog for v1.0.0-beta.1"} {
		assert.True(t, isShipReleaseCommit(m), m)
	}
	for _, m := range []string{"chore: update changelog for Rupert", "chore: update changelog for v1.2", "1.2.3 release", "vGerald release", "feat: v1.2.3 release", "chore: update changelog for v1.2.3 again"} {
		assert.False(t, isShipReleaseCommit(m), m)
	}
}

func TestIsShipReleaseCommit_ChangelogCommitMessage(t *testing.T) {
	assert.True(t, isShipReleaseCommit("docs: update CHANGELOG.md"), "default message")
	assert.False(t, isShipReleaseCommit("docs: Rupert notes"))

	viper.Set("git-commit-message", "chore: Gerald changelog")
	t.Cleanup(func() { viper.Set("git-commit-message", "") })
	assert.True(t, isShipReleaseCommit("chore: Gerald changelog\n\nbody"), "configured message")
	assert.False(t, isShipReleaseCommit("chore: Arthur changelog"))
}

func TestGenerate_ExcludesShipReleaseCommits(t *testing.T) {
	gen := newTestGenerator(t)
	for i, msg := range []string{"feat: Rupert", "chore: update changelog for v1.0.0", "v1.0.0 release", "fix: Gerald"} {
		name := fmt.Sprintf("f%d.txt", i)
		gittest.WriteFile(t, name, msg, 0644)
		gittest.StageFile(t, name)
		gittest.Commit(t, msg)
	}
	gittest.Tag(t, "v1.0.0")

	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	require.Equal(t, []string{"1.0.0"}, versionsOf(entries))
	var descriptions []string
	for _, commits := range entries[0].Sections {
		for _, c := range commits {
			descriptions = append(descriptions, c.Description)
		}
	}
	assert.Contains(t, descriptions, "Rupert")
	assert.Contains(t, descriptions, "Gerald")
	assert.NotContains(t, descriptions, "update changelog for v1.0.0")
	assert.NotContains(t, descriptions, "v1.0.0 release")
}

func TestGenerateForAllTags_DatesUseLocalTimeZone(t *testing.T) {
	old := time.Local
	time.Local = time.FixedZone("Rupert", 14*60*60)
	t.Cleanup(func() { time.Local = old })

	gen := newTestGenerator(t)
	t.Setenv("GIT_COMMITTER_DATE", "2021-03-04T20:00:00Z")
	t.Setenv("GIT_AUTHOR_DATE", "2021-03-04T20:00:00Z")
	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: Gerald")
	gittest.Tag(t, "v1.0.0")

	viper.Set("changelog-date-format", "2006-01-02")
	t.Cleanup(func() { viper.Set("changelog-date-format", "") })
	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	require.Equal(t, []string{"1.0.0"}, versionsOf(entries))
	assert.Equal(t, "2021-03-05", entries[0].Date, "20:00Z is already the next day at +14:00")
}

// versionsOf lists each entry's heading text in order.
func versionsOf(entries []ChangelogEntry) []string {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.DisplayVersion())
	}
	return out
}

// sectionDescs lists the descriptions in one section of an entry.
func sectionDescs(e ChangelogEntry, section string) []string {
	var out []string
	for _, c := range e.Sections[section] {
		out = append(out, c.Description)
	}
	return out
}

func descriptionsOf(e ChangelogEntry) []string {
	var out []string
	for _, commits := range e.Sections {
		for _, c := range commits {
			out = append(out, c.Description)
		}
	}
	return out
}

func TestGenerate_StableMeasuredFromPreviousStableTag(t *testing.T) {
	gen := newTestGenerator(t)
	for i, step := range []struct{ msg, tag string }{
		{"feat: Rupert one", "v1.0.0"},
		{"feat: Gerald beta work", "v1.1.0-beta.1"},
		{"fix: Arthur final fix", "v1.1.0"},
	} {
		name := fmt.Sprintf("f%d.txt", i)
		gittest.WriteFile(t, name, step.msg, 0644)
		gittest.StageFile(t, name)
		gittest.Commit(t, step.msg)
		gittest.Tag(t, step.tag)
	}
	gittest.WriteFile(t, "later.txt", "x", 0644)
	gittest.StageFile(t, "later.txt")
	gittest.Commit(t, "feat: Rupert later")

	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	require.Equal(t, []string{"1.1.0", "1.1.0-beta.1", "1.0.0"}, versionsOf(entries))
	assert.ElementsMatch(t, []string{"Gerald beta work", "Arthur final fix"}, descriptionsOf(entries[0]))
	assert.Equal(t, []string{"Gerald beta work"}, descriptionsOf(entries[1]), "a pre-release is measured from the previous tag of any kind")

	latest, err := gen.GenerateForLatestTag()
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"Gerald beta work", "Arthur final fix"}, descriptionsOf(*latest))

	upcoming, err := gen.GenerateForUpcomingVersion(version.New(1, 2, 0))
	require.NoError(t, err)
	assert.Equal(t, []string{"Rupert later"}, descriptionsOf(*upcoming))
}

func TestGenerateForAllTags_ManyTagsKeepOrderAndCommits(t *testing.T) {
	gen := newTestGenerator(t)
	const n = 25
	for i := 1; i <= n; i++ {
		name := fmt.Sprintf("f%d.txt", i)
		gittest.WriteFile(t, name, "x", 0644)
		gittest.StageFile(t, name)
		gittest.Commit(t, fmt.Sprintf("feat: Arthur change %d", i))
		gittest.Tag(t, fmt.Sprintf("v1.%d.0", i))
	}
	entries, err := gen.GenerateForAllTags()
	require.NoError(t, err)
	require.Equal(t, fmt.Sprintf("1.%d.0", n), entries[0].Version.String())
	require.Equal(t, "1.1.0", entries[len(entries)-1].Version.String())
	for k, e := range entries {
		i := n - k
		assert.Equal(t, fmt.Sprintf("1.%d.0", i), e.Version.String())
		assert.Contains(t, descriptionsOf(e), fmt.Sprintf("Arthur change %d", i))
	}
}

func TestEntriesFor_ReportsFirstEntryAndWorkerErrors(t *testing.T) {
	gen := newTestGenerator(t)
	gittest.WriteFile(t, "a.txt", "a", 0644)
	gittest.StageFile(t, "a.txt")
	gittest.Commit(t, "feat: Rupert")
	gittest.Tag(t, "v1.0.0")

	real, ghost := version.New(1, 0, 0), version.New(7, 0, 0)

	_, err := gen.entriesFor([]*version.Version{ghost, real}, []int{0, 1})
	require.Error(t, err, "first entry fails")
	assert.Contains(t, err.Error(), "7.0.0")

	_, err = gen.entriesFor([]*version.Version{real, ghost}, []int{0, 1})
	require.Error(t, err, "a worker entry fails")
	assert.Contains(t, err.Error(), "7.0.0")

	entries, err := gen.entriesFor([]*version.Version{real}, []int{0})
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", entries[0].DisplayVersion())
}
