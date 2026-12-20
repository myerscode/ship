package git

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/myerscode/ship/internal/support/logger"
	"github.com/myerscode/ship/internal/version"
)

// commitDelimiter separates fields in git log output. Git rejects NUL in commit messages,
// so no subject, author or body can contain it; every field, the body included, is
// NUL-terminated so any message content (control characters too) parses safely.
const (
	commitDelimiter = "\x00"
	commitFields    = 6
)

// commitLogFormat is the git pretty-format string for parsing commits.
const commitLogFormat = "%H%x00%s%x00%an%x00%ae%x00%ad%x00%b%x00"

// logEncoding makes git re-encode messages to UTF-8 whatever i18n.logOutputEncoding says.
const logEncoding = "--encoding=UTF-8"

// Sentinel errors for a repository without usable version tags.
var (
	ErrNoTags       = errors.New("no tags found")
	ErrNoSemverTags = errors.New("no valid semantic version tags found")
	ErrNoCommits    = errors.New("repository has no commits")

	// ErrUnbornHead means the repository has version tags but the checked-out branch has no commit yet.
	ErrUnbornHead = errors.New("HEAD has no commits (an unborn or orphan branch) while the repository has version tags: check out a branch that has history")

	// errTagNotFound means no tag exists for a version; only this error may be read as the start of history.
	errTagNotFound = errors.New("tag not found")

	// ErrShallowClone and ErrUnreachableTags mean the latest version cannot be trusted, so
	// falling back to 0.0.0 would release a wrong version.
	ErrShallowClone    = errors.New("repository is a shallow clone, so version tags and commits may be missing: fetch full history and tags (git fetch --unshallow --tags) or set allow-shallow: true")
	ErrUnreachableTags = errors.New("version tags exist but none are reachable from HEAD: fetch the history that contains them (git fetch --tags --unshallow) or check out the right branch")
)

// MinGitVersion is the oldest git ship supports (rev-parse --is-shallow-repository, for-each-ref --merged).
const MinGitVersion = "2.15"

// Config holds all git-related configuration in one place.
type Config struct {
	Path       string
	SigningKey string
	UserName   string // tagger identity for annotated tags; empty uses git's own config
	UserEmail  string
	// AllowShallow lets ship run in a shallow clone, where a missing tag or commit range may be
	// an artefact of the truncated history. Off by default: ship refuses instead.
	AllowShallow bool
}

// Service provides all git operations. It is safe for concurrent use: its only mutable state
// is the lazily filled tag caches, which a mutex guards. Each method runs its own git processes,
// so a repository changed by another process while a Service lives can be seen stale in the
// cached tag lookups (the caches reset whenever this Service creates a tag).
type Service struct {
	config Config

	mu        sync.Mutex
	tagNames  map[string]bool // every tag name, filled on first use
	reachable map[string]bool // tag names merged into HEAD, filled on first use
}

// tagNameSet returns the names of all tags. The returned map is never modified afterwards.
func (s *Service) tagNameSet() (map[string]bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tagNamesLocked()
}

func (s *Service) tagNamesLocked() (map[string]bool, error) {
	if s.tagNames == nil {
		names, err := s.listTagNames()
		if err != nil {
			return nil, err
		}
		set := make(map[string]bool, len(names))
		for _, name := range names {
			set[name] = true
		}
		s.tagNames = set
	}
	return s.tagNames, nil
}

// reachableTags returns the names of the tags that are ancestors of HEAD. The returned map is
// never modified afterwards.
func (s *Service) reachableTags() (map[string]bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.reachable == nil {
		names, err := s.listTagNames("--merged", "HEAD")
		if err != nil {
			return nil, err
		}
		set := make(map[string]bool, len(names))
		for _, n := range names {
			set[n] = true
		}
		s.reachable = set
	}
	return s.reachable, nil
}

// resetTagCaches forgets the cached tag lookups after this service creates a tag.
func (s *Service) resetTagCaches() {
	s.mu.Lock()
	s.tagNames, s.reachable = nil, nil
	s.mu.Unlock()
}

// validSigningKey matches hex key IDs, email-style identifiers, SSH key paths (including Windows backslash paths), `KEYID!`
// and "ssh-ed25519 AAAA..." literals. The key is a single argv element, never a shell string.
var validSigningKey = regexp.MustCompile(`^[A-Za-z0-9._@<>+/\\~!: -]+$`)

// ValidateSigningKey returns an error if the key contains invalid characters.
func ValidateSigningKey(key string) error {
	if key != "" && (strings.HasPrefix(key, "-") || !validSigningKey.MatchString(key)) {
		return fmt.Errorf("invalid signing key %q: must contain only alphanumeric characters, spaces, and . _ + - @ < > / \\ ~ ! : and must not start with '-'", key)
	}
	return nil
}

// isSSHSigningKey reports whether the key is an SSH key (file path, .pub file, "ssh-..." or
// "key::" literal) rather than a GPG id, so git must be told to sign with gpg.format=ssh.
func isSSHSigningKey(key string) bool {
	return strings.ContainsAny(key, `/\`) || strings.HasSuffix(key, ".pub") ||
		strings.HasPrefix(key, "ssh-") || strings.HasPrefix(key, "key::")
}

// signingFormatArgs returns the -c option selecting the SSH signature format when needed.
func (s *Service) signingFormatArgs() []string {
	if isSSHSigningKey(s.config.SigningKey) {
		return []string{"-c", "gpg.format=ssh"}
	}
	return nil
}

// NewService creates a new git service with the given config.
func NewService(cfg Config) *Service {
	return &Service{config: cfg}
}

// tagRefInfo is a tag name with its creation time (Unix seconds).
type tagRefInfo struct {
	name    string
	created int64
}

// listTagRefs lists every tag, one per line, via plumbing so user config such as
// column.ui=always cannot change the layout the way it does for `git tag -l`.
func (s *Service) listTagRefs(extraArgs ...string) ([]tagRefInfo, error) {
	args := append([]string{"-C", s.config.Path, "for-each-ref", "--format=%(refname:lstrip=2)%00%(creatordate:unix)"}, extraArgs...)
	output, err := runGit(gitCmd(append(args, "refs/tags")...))
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}
	var refs []tagRefInfo
	for _, line := range strings.Split(string(output), "\n") {
		name, created, _ := strings.Cut(strings.TrimSpace(line), commitDelimiter)
		if name == "" {
			continue
		}
		unix, err := parseCreated(created)
		if err != nil {
			return nil, fmt.Errorf("failed to get tags: unreadable date %q for tag %s: %w", created, name, err)
		}
		refs = append(refs, tagRefInfo{name: name, created: unix})
	}
	return refs, nil
}

// parseCreated parses a %(creatordate:unix) value; a tag without a date (it points at a
// tree or blob) reads as 0.
func parseCreated(s string) (int64, error) {
	if s = strings.TrimSpace(s); s == "" {
		return 0, nil
	}
	return strconv.ParseInt(s, 10, 64)
}

// listTagNames returns just the tag names.
func (s *Service) listTagNames(extraArgs ...string) ([]string, error) {
	refs, err := s.listTagRefs(extraArgs...)
	names := make([]string, len(refs))
	for i, r := range refs {
		names[i] = r.name
	}
	return names, err
}

// listVersions returns the semver tags (restricted by extraArgs, e.g. --merged HEAD)
// sorted ascending by semver precedence, and whether git listed any tag at all.
// Tags of equal precedence (build metadata only) order by creation date, then name.
func (s *Service) listVersions(extraArgs ...string) ([]*version.Version, bool, error) {
	refs, err := s.listTagRefs(extraArgs...)
	if err != nil {
		return nil, false, err
	}
	if len(refs) == 0 {
		return []*version.Version{}, false, nil
	}

	type dated struct {
		v       *version.Version
		created int64
		name    string
	}
	var found []dated
	seen := make(map[string]bool)
	for _, ref := range refs {
		// v1.0.0 and 1.0.0 are the same version; keep one (resolveVersionTag prefers unprefixed).
		v, err := version.Parse(ref.name)
		if err != nil {
			logger.Debug("Ignoring tag that is not a usable semantic version", "tag", ref.name, "error", err)
			continue
		}
		if !seen[v.String()] {
			seen[v.String()] = true
			found = append(found, dated{v, ref.created, ref.name})
		}
	}

	// Sort in Go so ordering follows semver precedence rather than git's version:refname.
	sort.SliceStable(found, func(i, j int) bool {
		if c := found[i].v.Compare(found[j].v); c != 0 {
			return c < 0
		}
		if found[i].created != found[j].created {
			return found[i].created < found[j].created
		}
		return found[i].name < found[j].name
	})
	versions := make([]*version.Version, len(found))
	for i, d := range found {
		versions[i] = d.v
	}
	return versions, true, nil
}

// GetLatestTag returns the latest semantic version tag reachable from HEAD, so a
// hotfix branch is measured against its own ancestry rather than the repo-wide maximum.
func (s *Service) GetLatestTag() (*version.Version, error) {
	versions, anyTags, err := s.listVersions("--merged", "HEAD")
	if err != nil {
		// A repository with no commits yet has no tags; anything else is a real failure.
		if s.hasNoCommits() {
			return nil, ErrNoTags
		}
		return nil, err
	}
	if !anyTags {
		return nil, ErrNoTags
	}
	if len(versions) == 0 {
		return nil, ErrNoSemverTags
	}
	return versions[len(versions)-1], nil
}

// GetAllTags returns all semantic version tags sorted in ascending order.
func (s *Service) GetAllTags() ([]*version.Version, error) {
	if err := s.checkNotShallow(); err != nil {
		return nil, err
	}
	versions, _, err := s.listVersions()
	return versions, err
}

// GetAllCommits returns all commits in the repository.
func (s *Service) GetAllCommits() ([]Commit, error) {
	return s.parseCommitOutput(s.logCmd())
}

// logCmd builds a git log command for the given revision arguments. The trailing "--" makes
// git read them as revisions even when a tracked file has the same name (refs/tags/v1.0.0).
func (s *Service) logCmd(extra ...string) *exec.Cmd {
	args := append([]string{"-C", s.config.Path, "log"}, extra...)
	return gitCmd(append(args, "--pretty=format:"+commitLogFormat, logEncoding, "--date=short", "--")...)
}

// tagRef qualifies a tag name so a branch of the same name cannot be picked instead.
func tagRef(tag string) string { return "refs/tags/" + tag }

// GetCommitsSinceTag returns commits since the specified tag
func (s *Service) GetCommitsSinceTag(tag string) ([]Commit, error) {
	if tag == "" {
		return s.GetAllCommits()
	}
	return s.parseCommitOutput(s.logCmd(tagRef(tag) + "..HEAD"))
}

// GetCommitsSinceVersion returns commits since the given version, handling the v-prefix fallback.
// A 0.0.0 version without a tag means "no release yet" and returns every commit.
func (s *Service) GetCommitsSinceVersion(v *version.Version) ([]Commit, error) {
	tag, err := s.sinceTag(v)
	if err != nil {
		return nil, err
	}
	return s.GetCommitsSinceTag(tag)
}

// sinceTag resolves the tag to measure from, or "" for the start of history when v is an
// untagged 0.0.0.
func (s *Service) sinceTag(v *version.Version) (string, error) {
	tag, err := s.resolveVersionTag(v)
	if errors.Is(err, errTagNotFound) && v.Major == 0 && v.Minor == 0 && v.Patch == 0 && v.PreRelease == "" {
		return "", nil
	}
	return tag, err
}

// GetNonMergeCommitsSinceVersion is GetCommitsSinceVersion without merge commits.
func (s *Service) GetNonMergeCommitsSinceVersion(v *version.Version) ([]Commit, error) {
	tag, err := s.sinceTag(v)
	if err != nil {
		return nil, err
	}
	args := []string{"--no-merges"}
	if tag != "" {
		args = append(args, tagRef(tag)+"..HEAD")
	}
	return s.parseCommitOutput(s.logCmd(args...))
}

// GetCommitsUpToTag returns all commits up to the specified tag
func (s *Service) GetCommitsUpToTag(tag string) ([]Commit, error) {
	return s.parseCommitOutput(s.logCmd(tagRef(tag)))
}

// GetCommitsUpToVersion returns all commits up to the given version, handling the v-prefix fallback.
func (s *Service) GetCommitsUpToVersion(v *version.Version) ([]Commit, error) {
	tag, err := s.resolveVersionTag(v)
	if err != nil {
		return nil, err
	}
	return s.GetCommitsUpToTag(tag)
}

// GetCommitsBetweenTags returns commits between two tags (exclusive of fromTag, inclusive of toTag)
func (s *Service) GetCommitsBetweenTags(fromTag, toTag string) ([]Commit, error) {
	return s.parseCommitOutput(s.logCmd(tagRef(fromTag) + ".." + tagRef(toTag)))
}

// GetCommitsBetweenVersions returns commits between two versions, handling the v-prefix fallback.
func (s *Service) GetCommitsBetweenVersions(from, to *version.Version) ([]Commit, error) {
	fromTag, err := s.resolveVersionTag(from)
	if err != nil {
		return nil, err
	}
	toTag, err := s.resolveVersionTag(to)
	if err != nil {
		return nil, err
	}
	return s.GetCommitsBetweenTags(fromTag, toTag)
}

// IsClean returns true if the repository has no uncommitted changes
func (s *Service) IsClean() (bool, error) {
	cmd := gitCmd("-C", s.config.Path, "status", "--porcelain", "--untracked-files=normal")
	output, err := runGit(cmd)
	if err != nil {
		return false, fmt.Errorf("failed to check repository status: %w", err)
	}
	return strings.TrimSpace(string(output)) == "", nil
}

// AddFile adds a file to the git staging area
func (s *Service) AddFile(filename string) error {
	cmd := gitCmd("-C", s.config.Path, "add", "--", filename)
	if _, err := runGit(cmd); err != nil {
		return fmt.Errorf("failed to add file %s: %w", filename, err)
	}
	return nil
}

// CreateTag creates a new git tag
func (s *Service) CreateTag(tagName, message string) error {
	if err := ValidateSigningKey(s.config.SigningKey); err != nil {
		return err
	}
	if strings.HasPrefix(tagName, "-") {
		return fmt.Errorf("invalid tag name %q: must not start with '-'", tagName)
	}

	if err := s.checkTagFree(tagName); err != nil {
		return err
	}

	args := append([]string{"-C", s.config.Path}, s.signingFormatArgs()...)
	// Without an explicit identity a CI runner (user.useConfigOnly) fails after the changelog commit exists.
	if s.config.UserName != "" {
		args = append(args, "-c", "user.name="+s.config.UserName)
	}
	if s.config.UserEmail != "" {
		args = append(args, "-c", "user.email="+s.config.UserEmail)
	}
	args = append(args, "tag", "-a", tagName, "-m", message)
	if s.config.SigningKey != "" {
		args = append(args, "-u", s.config.SigningKey)
	}
	cmd := gitCmd(args...)
	if _, err := runGit(cmd); err != nil {
		return fmt.Errorf("failed to create tag %s: %w", tagName, err)
	}
	s.resetTagCaches()
	return nil
}

// checkTagFree refuses a version tag when its other form (v-prefixed or unprefixed) already
// exists anywhere in the repository, including branches HEAD cannot reach.
func (s *Service) checkTagFree(tagName string) error {
	v, err := version.Parse(tagName)
	if err != nil {
		return nil // not a version tag: git itself rejects a duplicate name
	}
	names, err := s.tagNameSet()
	if err != nil {
		return err
	}
	for _, name := range []string{v.String(), v.StringWithPrefix()} {
		// An identical name is left to git, which reports it with its own message.
		if name != tagName && names[name] {
			return fmt.Errorf("cannot create tag %s: tag %s already exists for version %s", tagName, name, v.String())
		}
	}
	return nil
}

// pushTimeout bounds `git push`; it is a variable so tests can shorten it.
var (
	pushTimeout   = 10 * time.Minute
	pushKillGrace = 5 * time.Second
)

// PushTag pushes a tag to the remote repository
func (s *Service) PushTag(tagName string) error {
	// A stalled network or credential helper must not hang a CI job until the runner gives up.
	ctx, cancel := context.WithTimeout(context.Background(), pushTimeout)
	defer cancel()
	cmd := gitCmdContext(ctx, "-C", s.config.Path, "push", "origin", tagRef(tagName))
	cmd.WaitDelay = pushKillGrace // helpers that outlive git must not keep the call open
	if _, err := runGit(cmd); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("failed to push tag %s: timed out after %s: %w", tagName, pushTimeout, err)
		}
		return fmt.Errorf("failed to push tag %s: %w", tagName, err)
	}
	return nil
}

// ValidateClean checks if the repository is in a clean state.
func (s *Service) ValidateClean() error {
	clean, err := s.IsClean()
	if err != nil {
		return err // IsClean already says "failed to check repository status"
	}
	if !clean {
		return fmt.Errorf("repository has uncommitted changes")
	}
	return nil
}

// GetCurrentVersion returns the current version from the latest tag, or 0.0.0 when the
// repository has no semver tags. Any other failure is returned.
func (s *Service) GetCurrentVersion() (*version.Version, error) {
	if err := s.checkNotShallow(); err != nil {
		return nil, err
	}
	v, err := s.GetLatestTag()
	if errors.Is(err, ErrNoTags) || errors.Is(err, ErrNoSemverTags) {
		if err := s.checkNoHiddenVersions(); err != nil {
			return nil, err
		}
		return version.New(0, 0, 0), nil
	}
	if err != nil {
		return nil, err
	}
	return v, nil
}

// checkNotShallow errors in a shallow clone unless Config.AllowShallow is set: even when some
// tag is reachable, a higher one may lie beyond the fetched depth and the planned version
// would already exist upstream.
func (s *Service) checkNotShallow() error {
	if s.config.AllowShallow {
		return nil
	}
	if out, err := runGit(gitCmd("-C", s.config.Path, "rev-parse", "--is-shallow-repository")); err == nil {
		return shallowError(string(out))
	}
	return nil
}

// checkNoHiddenVersions errors when a missing reachable version tag could be an artefact of
// an unrelated branch rather than a repository that was never released.
func (s *Service) checkNoHiddenVersions() error {
	if all, _, err := s.listVersions(); err == nil && len(all) > 0 {
		if s.hasNoCommits() {
			return ErrUnbornHead
		}
		return ErrUnreachableTags
	}
	return nil
}

// shallowError interprets `git rev-parse --is-shallow-repository` output. Git older than 2.15
// echoes the unknown flag and exits 0, which would silently disable shallow detection.
func shallowError(out string) error {
	switch out = strings.TrimSpace(out); out {
	case "true":
		return ErrShallowClone
	case "false":
		return nil
	}
	return fmt.Errorf("git rev-parse --is-shallow-repository gave unexpected output %q: ship requires git %s or newer", out, MinGitVersion)
}

// CreateVersionTag creates a version tag with a release message.
func (s *Service) CreateVersionTag(v *version.Version) error {
	tagName := v.StringWithPrefix()
	message := fmt.Sprintf("Release %s", tagName)
	return s.CreateTag(tagName, message)
}

// PushVersionTag pushes a version tag to the remote.
func (s *Service) PushVersionTag(v *version.Version) error {
	return s.PushTag(v.StringWithPrefix())
}

// TagInfo represents metadata about a git tag (author, date, hash).
type TagInfo struct {
	Tag         string // real tag name, including any prefix
	Author      string // author of the tagged commit
	AuthorEmail string
	Hash        string // short hash of the tagged commit
	Date        string // tag creation date (tagger date, or commit date for lightweight tags)
}

// tagHistoryFormat lists, per tag, the name, own and dereferenced object ids, the tagged
// commit's author, and the creation date (plus the tagged commit's date, for an annotated tag without a tagger line). The *-prefixed fields are only set for annotated tags.
const tagHistoryFormat = "%(refname:lstrip=2)%00%(objectname)%00%(*objectname)%00%(authorname)%00%(authoremail)%00%(*authorname)%00%(*authoremail)%00%(creatordate:iso-strict)%00%(creatordate:unix)%00%(*committerdate:iso-strict)"

// formatTagDate renders git's strict ISO date in the tagger's own zone with English month names,
// whatever LC_TIME says. An unreadable date is returned as git gave it.
func formatTagDate(iso string) string {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(iso))
	if err != nil {
		return iso
	}
	return t.Format("02 January 2006 at 15:04:05")
}

// GetTagHistory retrieves tag information sorted by version (latest first),
// using a single git invocation.
func (s *Service) GetTagHistory() ([]TagInfo, error) {
	output, err := runGit(gitCmd("-C", s.config.Path, "for-each-ref", "--format="+tagHistoryFormat, "refs/tags"))
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	type entry struct {
		v       *version.Version
		info    TagInfo
		created int64
	}
	byVersion := make(map[string]entry)
	var reachable map[string]bool // loaded only when a version has two tag names
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		f := strings.Split(line, commitDelimiter)
		if len(f) < 9 {
			continue
		}
		v, err := version.Parse(f[0])
		if err != nil {
			continue
		}
		// Annotated tags carry the commit in the dereferenced (*) fields.
		hash, author, email := f[1], f[3], f[4]
		if f[2] != "" {
			hash, author, email = f[2], f[5], f[6]
		}
		created, err := parseCreated(f[8])
		if err != nil {
			return nil, fmt.Errorf("failed to get tags: unreadable date %q for tag %s: %w", f[8], f[0], err)
		}
		date := f[7]
		if date == "" && len(f) > 9 {
			date = f[9] // an annotated tag without a tagger line: the commit date, as the changelog does
		}
		info := TagInfo{
			Tag:         f[0],
			Author:      author,
			AuthorEmail: strings.Trim(email, "<>"),
			Hash:        Commit{Hash: hash}.ShortHash(),
			Date:        formatTagDate(date),
		}
		// When v1.0.0 and 1.0.0 both exist keep the reachable one, else the unprefixed one.
		if prev, ok := byVersion[v.String()]; ok {
			if reachable == nil {
				if reachable, err = s.reachableTags(); err != nil {
					return nil, err
				}
			}
			if !preferTag(info.Tag, prev.info.Tag, v.String(), reachable) {
				continue
			}
		}
		byVersion[v.String()] = entry{v: v, info: info, created: created}
	}

	if len(byVersion) == 0 {
		return nil, nil
	}

	entries := make([]entry, 0, len(byVersion))
	for _, e := range byVersion {
		entries = append(entries, e)
	}
	// Latest first; equal precedence (build metadata only) orders by creation date, then name.
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if c := a.v.Compare(b.v); c != 0 {
			return c > 0
		}
		if a.created != b.created {
			return a.created > b.created
		}
		return a.info.Tag > b.info.Tag
	})

	tagInfos := make([]TagInfo, len(entries))
	for i, e := range entries {
		tagInfos[i] = e.info
	}
	return tagInfos, nil
}

// preferTag reports whether tag should replace current as the name for the version whose
// unprefixed form is plain: reachable from HEAD wins, then the unprefixed name.
func preferTag(tag, current, plain string, reachable map[string]bool) bool {
	if reachable[tag] != reachable[current] {
		return reachable[tag]
	}
	return tag == plain
}

// Commit stages and commits a file with the given user config.
// Uses git -c flags so the repository's local config is never mutated.
func (s *Service) Commit(filename, userName, userEmail, message string) error {
	if err := s.AddFile(filename); err != nil {
		return err // already "failed to add file ..."
	}
	// `commit --only` fails when the file is identical to HEAD, so skip an empty commit.
	_, err := runGit(gitCmd("-C", s.config.Path, "diff", "--cached", "--quiet", "--", filename))
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		logger.Info("Nothing to commit, file is unchanged", "file", filename)
		return nil
	case !errors.As(err, &exitErr) || exitErr.ExitCode() != 1:
		return fmt.Errorf("failed to check staged changes for %s: %w", filename, err)
	}
	return s.commitWithUser(userName, userEmail, message, false, filename)
}

// CommitEmpty creates an empty commit with the given user config.
// Uses git -c flags so the repository's local config is never mutated.
func (s *Service) CommitEmpty(userName, userEmail, message string) error {
	return s.commitWithUser(userName, userEmail, message, true, "")
}

// resolveVersionTag finds the actual git tag name for a version, checking both with and without v-prefix.
func (s *Service) resolveVersionTag(v *version.Version) (string, error) {
	names, err := s.tagNameSet()
	if err != nil {
		return "", err
	}

	tag := v.String()
	vTag := "v" + tag
	switch {
	case names[tag] && names[vTag]:
		// Both forms exist: prefer the one HEAD can reach, since the other may sit on an unmerged branch.
		reachable, err := s.reachableTags()
		if err != nil {
			return "", err
		}
		if !reachable[tag] && reachable[vTag] {
			return vTag, nil
		}
		return tag, nil
	case names[tag]:
		return tag, nil
	case names[vTag]:
		return vTag, nil
	}
	return "", fmt.Errorf("%w for version %s (tried %s and %s)", errTagNotFound, tag, tag, vTag)
}

// hasNoCommits reports whether the path is a repository whose HEAD does not exist yet.
func (s *Service) hasNoCommits() bool {
	_, headErr := runGit(gitCmd("-C", s.config.Path, "rev-parse", "--verify", "-q", "HEAD"))
	_, repoErr := runGit(gitCmd("-C", s.config.Path, "rev-parse", "--git-dir"))
	return headErr != nil && repoErr == nil
}

// parseCommitOutput runs a git log command and parses its output into commits.
func (s *Service) parseCommitOutput(cmd *exec.Cmd) ([]Commit, error) {
	output, err := runGit(cmd)
	if err != nil {
		if s.hasNoCommits() {
			return nil, ErrNoCommits
		}
		return nil, fmt.Errorf("failed to get commits: %w", err)
	}
	return parseCommitRecords(string(output)), nil
}

// parseCommitRecords parses git log output in commitLogFormat: a stream of NUL-terminated
// fields, commitFields per commit.
func parseCommitRecords(output string) []Commit {
	fields := strings.Split(output, commitDelimiter)
	commits := make([]Commit, 0, len(fields)/commitFields)
	for i := 0; i+commitFields <= len(fields); i += commitFields {
		f := fields[i : i+commitFields]
		commits = append(commits, Commit{
			Hash:        strings.TrimSpace(f[0]),
			Message:     f[1],
			Author:      f[2],
			AuthorEmail: f[3],
			Date:        f[4],
			Body:        strings.TrimSpace(f[5]),
		})
	}
	return commits
}

// commitWithUser creates a commit using git -c flags for user identity,
// avoiding permanent mutation of the repository's local git config.
func (s *Service) commitWithUser(userName, userEmail, message string, allowEmpty bool, onlyFile string) error {
	if err := ValidateSigningKey(s.config.SigningKey); err != nil {
		return err
	}

	args := []string{"-C", s.config.Path}
	// An empty identity would override git's own config with nothing; leave it to git instead.
	if userName != "" {
		args = append(args, "-c", "user.name="+userName)
	}
	if userEmail != "" {
		args = append(args, "-c", "user.email="+userEmail)
	}

	if s.config.SigningKey != "" {
		args = append(args, s.signingFormatArgs()...)
		args = append(args, "-c", fmt.Sprintf("user.signingkey=%s", s.config.SigningKey))
	}

	args = append(args, "commit", "-m", message)

	if allowEmpty {
		args = append(args, "--allow-empty")
	}

	if s.config.SigningKey != "" {
		args = append(args, "-S")
	}

	// --only limits the commit to onlyFile so other staged changes are left alone.
	if onlyFile != "" {
		args = append(args, "--only", "--", onlyFile)
	}

	cmd := gitCmd(args...)
	if _, err := runGit(cmd); err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}
	return nil
}
