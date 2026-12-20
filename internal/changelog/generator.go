package changelog

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/spf13/viper"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/version"
)

// ChangelogEntry represents a single changelog entry.
// Sections maps header names (e.g. "New Features", "Bug Fixes") to their commits.
type ChangelogEntry struct {
	Version  *version.Version
	Label    string // raw heading text for non-semver, non-Unreleased headings (e.g. "v0.9")
	Raw      string // heading text of a semver entry when it differs from Version (e.g. "v1.2.0")
	Date     string
	Link     string // link target from a "## [1.0.0](url)" heading
	Ref      string // reference-style suffix from a "## [1.0.0][]" heading
	RefDef   string // footer definition line for a reference-style heading, set by ResolveRef for show output
	Level    int    // heading level (number of "#") of a parsed entry; 0 renders as 2
	Suffix   string // trailing heading metadata such as "[YANKED]"
	Notes    string // verbatim lines between the heading and the first section
	Offset   int    // byte offset of the heading in the parsed file (parsed entries only)
	Sections map[string][]git.ConventionalCommit
}

// DisplayVersion is the heading text for the entry: its version, its label for
// non-semver headings, or "Unreleased".
func (e ChangelogEntry) DisplayVersion() string {
	switch {
	case e.Raw != "":
		return e.Raw
	case e.Version != nil:
		return e.Version.String()
	case e.Label != "":
		return e.Label
	}
	return "Unreleased"
}

// defaultDateLayout is the entry date layout when changelog-date-format is unset.
const defaultDateLayout = config.DefaultDateFormat

// dateLayout returns the configured changelog-date-format, or the default.
func dateLayout() string {
	if f := viper.GetString("changelog-date-format"); f != "" {
		return f
	}
	return defaultDateLayout
}

// Generator handles changelog generation
type Generator struct {
	git   *git.Service
	types config.TypeMapping
	tags  []*version.Version   // cached tags
	dates map[string]time.Time // cached tag dates by version string
	// Clock returns the current time. Defaults to time.Now if nil.
	// Override in tests to control date output.
	Clock func() time.Time
}

// NewGenerator creates a new changelog generator
func NewGenerator(gitSvc *git.Service, types config.TypeMapping) *Generator {
	if types == nil {
		types = config.ChangelogTypes()
	}
	return &Generator{git: gitSvc, types: types}
}

// now returns the current time using the configured clock or time.Now.
func (g *Generator) now() time.Time {
	if g.Clock != nil {
		return g.Clock()
	}
	return time.Now()
}

// getTags returns the tags reachable from HEAD, caching the result for the lifetime of the generator.
func (g *Generator) getTags() ([]*version.Version, error) {
	if g.tags != nil {
		return g.tags, nil
	}
	tags, err := g.git.GetReachableTags()
	if err != nil {
		return nil, err
	}
	g.tags = tags
	return g.tags, nil
}

// GenerateForAllTags generates changelog entries for all tags in reverse chronological order (newest first)
func (g *Generator) GenerateForAllTags() ([]ChangelogEntry, error) {
	tags, err := g.getTags()
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	if len(tags) == 0 {
		return []ChangelogEntry{}, nil
	}

	// Tags with no changelog-relevant commits are kept, because validation
	// reports a tag without an entry as missing from a regenerated file.
	idx := make([]int, 0, len(tags))
	for i := len(tags) - 1; i >= 0; i-- {
		idx = append(idx, i)
	}
	return g.entriesFor(tags, idx)
}

// entriesFor generates the entry for tags[i] for each i in idx and returns them
// in that order. The lazy caches are filled first; then the entries run on a few
// workers, because each one is a separate git log.
func (g *Generator) entriesFor(tags []*version.Version, idx []int) ([]ChangelogEntry, error) {
	if len(idx) == 0 {
		return []ChangelogEntry{}, nil
	}
	if err := g.git.LoadTagCache(); err != nil {
		return nil, err
	}
	if err := g.loadDates(); err != nil {
		return nil, err
	}
	entries := make([]ChangelogEntry, len(idx))
	errs := make([]error, len(idx))
	var failed atomic.Bool
	var wg sync.WaitGroup
	next := make(chan int)
	for w := 0; w < min(maxWorkers, len(idx)); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range next {
				i := idx[n]
				entries[n], errs[n] = g.generateEntryForTag(tags[i], previousTagFor(tags, i))
				if errs[n] != nil {
					failed.Store(true)
				}
			}
		}()
	}
	for n := range idx {
		if failed.Load() {
			break
		}
		next <- n
	}
	close(next)
	wg.Wait()
	for n, err := range errs {
		if err != nil {
			return nil, fmt.Errorf("failed to generate entry for tag %s: %w", tags[idx[n]].String(), err)
		}
	}
	return entries, nil
}

// maxWorkers bounds the git processes a full changelog run starts at once.
const maxWorkers = 8

// previousTagFor returns the tag a changelog entry for tags[i] is measured from:
// the previous tag of any kind for a pre-release, the previous stable tag for a
// stable release (so 1.3.0 lists everything since 1.2.0, not just since 1.3.0-beta.1).
// tags is sorted ascending; nil means the entry starts at the first commit.
func previousTagFor(tags []*version.Version, i int) *version.Version {
	for j := i - 1; j >= 0; j-- {
		if tags[i].PreRelease != "" || tags[j].PreRelease == "" {
			return tags[j]
		}
	}
	return nil
}

// GenerateForMissingTags generates entries (newest first) for every reachable
// tag whose version is not in skip, wherever it sits relative to the tags the
// changelog already has.
func (g *Generator) GenerateForMissingTags(skip map[string]bool) ([]ChangelogEntry, error) {
	tags, err := g.getTags()
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	var idx []int
	for i := len(tags) - 1; i >= 0; i-- {
		if !skip[tags[i].String()] {
			idx = append(idx, i)
		}
	}
	return g.entriesFor(tags, idx)
}

// GenerateForLatestTag generates changelog entry for the latest tag
func (g *Generator) GenerateForLatestTag() (*ChangelogEntry, error) {
	tags, err := g.getTags()
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	if len(tags) == 0 {
		return nil, fmt.Errorf("no tags to generate a changelog entry for")
	}

	latestTag := tags[len(tags)-1]
	previousTag := previousTagFor(tags, len(tags)-1)

	entry, err := g.generateEntryForTag(latestTag, previousTag)
	if err != nil {
		return nil, fmt.Errorf("failed to generate entry for latest tag: %w", err)
	}

	return &entry, nil
}

// isShipReleaseCommit reports whether the subject is one of ship's own release
// commits: "chore: update changelog for v1.2.3", "v1.2.3 release", or the
// changelog commit message (git-commit-message, default "docs: update CHANGELOG.md").
// They are left out of generated sections so regenerating matches updating.
func isShipReleaseCommit(message string) bool {
	subject, _, _ := strings.Cut(message, "\n")
	subject = strings.TrimSpace(subject)
	configured, _, _ := strings.Cut(viper.GetString("git-commit-message"), "\n")
	if subject == config.DefaultCommitMessage || (configured != "" && subject == strings.TrimSpace(configured)) {
		return true
	}
	if v, ok := strings.CutPrefix(subject, "chore: update changelog for v"); ok {
		_, err := version.Parse(v)
		return err == nil
	}
	if v, ok := strings.CutSuffix(subject, " release"); ok && strings.HasPrefix(v, "v") {
		_, err := version.Parse(v[1:])
		return err == nil
	}
	return false
}

// parseCommits converts raw git commits into parsed conventional commits,
// skipping ship's own release commits.
func parseCommits(commits []git.Commit) []git.ConventionalCommit {
	conventionalCommits := make([]git.ConventionalCommit, 0, len(commits))
	for _, commit := range commits {
		if isShipReleaseCommit(commit.Message) {
			continue
		}
		cc := git.ParseConventionalCommit(commit)
		cc.Description = neutraliseMarkdown(cc.Description)
		cc.Body = neutraliseMarkdown(cc.Body)
		conventionalCommits = append(conventionalCommits, *cc)
	}
	return conventionalCommits
}

// GenerateForUpcomingVersion generates changelog entry for an upcoming version based on commits since the latest tag
func (g *Generator) GenerateForUpcomingVersion(upcomingVersion *version.Version) (*ChangelogEntry, error) {
	tags, err := g.getTags()
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	// Like a tag, an upcoming stable release is measured from the last stable tag.
	var latestTag *version.Version
	for i := len(tags) - 1; i >= 0; i-- {
		if upcomingVersion.PreRelease != "" || tags[i].PreRelease == "" {
			latestTag = tags[i]
			break
		}
	}

	var commits []git.Commit
	if latestTag == nil {
		commits, err = g.git.GetAllCommits()
	} else {
		commits, err = g.git.GetCommitsSinceVersion(latestTag)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get commits since latest tag: %w", err)
	}

	entry := g.categoriseCommits(upcomingVersion, parseCommits(commits))
	return &entry, nil
}

// loadDates reads every tag date in one git call. It runs before the workers
// start, so tagDate only reads the map.
func (g *Generator) loadDates() error {
	if g.dates != nil {
		return nil
	}
	dates, err := g.git.GetTagDates()
	if err != nil {
		return err
	}
	g.dates = dates
	return nil
}

// tagDate returns when tag was created, from the dates loadDates read.
func (g *Generator) tagDate(tag *version.Version) (time.Time, error) {
	if t, ok := g.dates[tag.String()]; ok {
		return t, nil
	}
	return g.git.GetVersionTagDate(tag)
}

// generateEntryForTag generates a changelog entry for a specific tag
func (g *Generator) generateEntryForTag(tag *version.Version, previousTag *version.Version) (ChangelogEntry, error) {
	var commits []git.Commit
	var err error

	if previousTag == nil {
		commits, err = g.git.GetCommitsUpToVersion(tag)
	} else {
		commits, err = g.git.GetCommitsBetweenVersions(previousTag, tag)
	}

	if err != nil {
		return ChangelogEntry{}, fmt.Errorf("failed to get commits for tag %s: %w", tag.String(), err)
	}

	entry := g.categoriseCommits(tag, parseCommits(commits))
	tagDate, err := g.tagDate(tag)
	if err != nil {
		return ChangelogEntry{}, err
	}
	entry.Date = tagDate.Format(dateLayout())
	return entry, nil
}

// categoriseCommits sorts conventional commits into changelog sections
// using the type mapping. Breaking changes go to "Breaking Changes" unless their
// type is excluded via exclude-types.
func (g *Generator) categoriseCommits(v *version.Version, commits []git.ConventionalCommit) ChangelogEntry {
	entry := ChangelogEntry{
		Version:  v,
		Date:     g.now().Format(dateLayout()),
		Sections: make(map[string][]git.ConventionalCommit),
	}

	excluded := make(map[string]bool)
	for _, t := range config.StringList("exclude-types") {
		excluded[t] = true
	}

	for _, commit := range commits {
		// A type listed in exclude-types stays out of the changelog even when the
		// commit is breaking; it can still force a major bump (see DetermineBumpType).
		if excluded[commit.Type] {
			continue
		}
		if commit.Breaking {
			entry.Sections["Breaking Changes"] = append(entry.Sections["Breaking Changes"], commit)
			continue
		}

		header, exists := g.types[commit.Type]
		if !exists {
			continue
		}

		entry.Sections[header] = append(entry.Sections[header], commit)
	}

	return entry
}
