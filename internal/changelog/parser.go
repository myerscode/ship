package changelog

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/support/logger"
	"github.com/myerscode/ship/internal/version"
)

// Changelog represents a fully parsed changelog file.
type Changelog struct {
	Header  string           // everything before the first version entry, verbatim
	Entries []ChangelogEntry // in file order (normally newest-first)
	Footer  string           // link-reference definitions ("[1.0.0]: https://...") found after the first entry
	BOM     bool             // the file started with a UTF-8 byte order mark
	EOL     string           // dominant line ending of the file ("\n" or "\r\n")

	// Trailer is the closing HTML comment block of the file (after the last entry and a
	// blank line), kept verbatim; empty when there is none. TrailerOffset is its byte
	// offset, or -1.
	Trailer       string
	TrailerOffset int

	// FooterOffset is the byte offset of the first footer line, or -1 when there is none.
	FooterOffset int
}

var (
	// atxHeadingRegex matches an ATX heading of level 1 to 3; the entry text follows.
	atxHeadingRegex = regexp.MustCompile(`^(#{1,3})[ \t]+(.*)$`)

	// setextUnderlineRegex matches the line under a Setext heading: "====" is level 1, "----" level 2.
	setextUnderlineRegex = regexp.MustCompile(`^(?:={3,}|-{3,})[ \t]*$`)

	// headingRegex matches the text of an entry heading in any supported style:
	//   [1.2.3] - 2025-01-02          [1.2.3](compare-url) (2025-01-02)
	//   [1.2.3][] - 2025-01-02        [1.2.3][ref]
	//   1.2.3 - 2025-01-02            [1.2.3] -- 2025-01-02
	// Captures: bracketed version, optional link, optional reference suffix,
	// unbracketed version, the remainder.
	headingRegex = regexp.MustCompile(`^(?:\[([^\]]+)\](?:\(([^)\s]*)\)|(\[[^\]]*\]))?|(v?\d+(?:\.\d+)+[^\s\[\]()]*|Unreleased))(.*)$`)

	// headingSuffixRegex splits trailing bracketed metadata such as "[YANKED]" off the date text.
	headingSuffixRegex = regexp.MustCompile(`^(.*?)\s*((?:\[[^\]]*\]\s*)+)$`)

	// linkRefRegex matches a markdown link-reference definition at column 0.
	linkRefRegex = regexp.MustCompile(`^\[[^\]]+\]:\s*\S`)

	// bulletRegex matches a list marker at column 0 (the template always writes "- ").
	bulletRegex = regexp.MustCompile(`^[-*+] `)

	// scopeRegex matches: **scope**: rest of description
	scopeRegex = regexp.MustCompile(`^\*\*([^*]+)\*\*:\s*(.+)$`)

	// colonScopeRegex matches the release-please / conventional-changelog style: **scope:** rest
	colonScopeRegex = regexp.MustCompile(`^\*\*([^*:]+):\*\*\s*(.+)$`)

	// scopeWordRegex is what a "**scope:**" word may look like.
	scopeWordRegex = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)

	// hashLinkRegex matches the trailing commit reference the template generates:
	// ([abc12345](url)) when a repository URL is set, or a bare (abc12345).
	// A bare hash must be exactly 8 hex digits so a description legitimately
	// ending in e.g. "(1234567)" is left alone.
	hashLinkRegex = regexp.MustCompile(`\s*\((?:\[([a-f0-9]{7,40})\]\(([^)]+)\)|([a-f0-9]{8}))\)\s*$`)

	// commitURLHashRegex extracts the full hash from a ".../commit/<hash>" link target.
	commitURLHashRegex = regexp.MustCompile(`/commit/([a-f0-9]{7,40})$`)
)

// proseLeads are bold lead-in words that are prose, never a commit scope.
var proseLeads = map[string]bool{"note": true, "warning": true, "important": true, "example": true, "tip": true}

// heading is the result of recognising an entry heading line.
type heading struct {
	level   int    // 1 to 3: the number of "#" (Setext "===" is 1, "---" is 2)
	version string // raw version text without brackets
	link    string
	ref     string // reference-style suffix such as "[]" or "[v1]"
	date    string
	suffix  string
}

// parseHeading recognises an entry heading line. It returns nil for any other line.
func parseHeading(line string) *heading {
	m := atxHeadingRegex.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	return parseHeadingText(m[2], len(m[1]))
}

// parseHeadingText recognises the text of a heading of the given level.
// Only a level 2 heading may carry a non-semver label (e.g. "v0.9"); at levels
// 1 and 3 (other tools' majors and patches) the text must be a semantic
// version or Unreleased, so ordinary "### Section" headings stay sections.
func parseHeadingText(text string, level int) *heading {
	m := headingRegex.FindStringSubmatch(text)
	if m == nil {
		return nil
	}
	h := &heading{level: level, version: m[1], link: m[2], ref: m[3]}
	if m[4] != "" {
		h.version = m[4]
	}
	if !isVersionLabel(h.version, level) {
		return nil
	}
	rest := m[5]
	if h.link != "" && !strings.ContainsAny(h.link, "/:#") {
		// "(2025-01-02)" directly after the version is a date, not a link target.
		rest = "(" + h.link + ")" + rest
		h.link = ""
	}
	if first, _ := utf8.DecodeRuneInString(rest); rest != "" && first != '(' && !unicode.IsSpace(first) {
		return nil
	}
	rest = strings.TrimSpace(rest)
	separated := false
	for _, sep := range []string{"--", "-", "\u2013", "\u2014"} {
		if strings.HasPrefix(rest, sep) {
			rest = strings.TrimSpace(strings.TrimPrefix(rest, sep))
			separated = true
			break
		}
	}
	if sm := headingSuffixRegex.FindStringSubmatch(rest); sm != nil {
		rest = sm[1]
		h.suffix = strings.TrimSpace(sm[2])
	}
	// Strip every enclosing pair so a re-render ("- <date>") reads back the same.
	for wrappedInParens(rest) {
		rest = strings.TrimSpace(rest[1 : len(rest)-1])
	}
	// What the parentheses held may itself end in brackets, which a re-render
	// would read back as suffix.
	if sm := headingSuffixRegex.FindStringSubmatch(rest); sm != nil {
		rest = sm[1]
		h.suffix = strings.TrimSpace(sm[2] + " " + h.suffix)
	}
	// A bare "1.0 Something" or "1.0 (Something)" is a heading about something
	// else: without brackets or a separator the tail must be a date.
	if m[4] != "" && !separated && rest != "" && !looksLikeDate(rest) {
		return nil
	}
	h.date = rest
	return h
}

var (
	versionLikeRegex = regexp.MustCompile(`^v?\d\S*$`)
	yearRegex        = regexp.MustCompile(`\b(?:19|20)\d{2}\b`)
)

// isVersionLabel reports whether text may be an entry's version: Unreleased, a
// semantic version (any level), or at level 2 a label that starts like a
// version ("v0.9"). Anything else ("Guidelines") is an ordinary heading.
func isVersionLabel(text string, level int) bool {
	if strings.EqualFold(text, "Unreleased") {
		return true
	}
	if _, err := version.Parse(text); err == nil {
		return true
	}
	return level == 2 && versionLikeRegex.MatchString(text)
}

// wrappedInParens reports whether the "(" at the start of s is closed by the
// ")" at its very end, so "(a) (b)" is not one wrapped group.
func wrappedInParens(s string) bool {
	if !strings.HasPrefix(s, "(") || !strings.HasSuffix(s, ")") {
		return false
	}
	depth := 0
	for i, r := range s {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i == len(s)-1
			}
		}
	}
	return false
}

// ComparableVersion is the entry's semantic version, or for a label such as
// "v0.9" the version it reads as ("0.9.0"). It is nil for Unreleased and for
// labels that are not version-like.
func (e ChangelogEntry) ComparableVersion() *version.Version {
	if e.Version != nil || e.Label == "" {
		return e.Version
	}
	core, rest := strings.TrimPrefix(e.Label, "v"), ""
	if i := strings.IndexAny(core, "-+"); i >= 0 {
		core, rest = core[:i], core[i:]
	}
	for strings.Count(core, ".") < 2 {
		core += ".0"
	}
	v, err := version.Parse(core + rest)
	if err != nil {
		return nil
	}
	return v
}

// looksLikeDate reports whether text is a date: it parses with a known layout
// or contains a four-digit year.
func looksLikeDate(text string) bool {
	if yearRegex.MatchString(text) {
		return true
	}
	_, ok := parseDate(text)
	return ok
}

// Parse parses a changelog markdown string into a structured Changelog.
// Everything the model does not capture is preserved verbatim where it can be:
// the header, link-reference footers, per-entry notes, and unrecognised lines
// inside a commit's body. Missing dates produce empty strings, and a heading
// whose version is not semver becomes an entry with a Label and a nil Version.
// Returns an error for binary content (containing null bytes).
func Parse(content string) (*Changelog, error) { return parse(content, true) }

// ParseQuiet is Parse without logging warnings, for re-parsing text already parsed once.
func ParseQuiet(content string) (*Changelog, error) { return parse(content, false) }

func parse(content string, warn bool) (*Changelog, error) {
	if strings.Contains(content, "\x00") {
		return nil, errors.New("content appears to be binary data, not a text changelog")
	}

	lines, bom, eol := scanLines(content)
	cl := &Changelog{Entries: []ChangelogEntry{}, BOM: bom, EOL: eol, FooterOffset: -1, TrailerOffset: -1}

	var (
		headerLines []string
		trailer     []string
		footer      []string
		entry       *ChangelogEntry
		notes       []string
		section     string
		item        *git.ConventionalCommit
		body        []string
		pending     int // blank lines seen since the last content line
	)

	flushItem := func() {
		if item == nil {
			return
		}
		item.Body = strings.Join(body, "\n")
		body = nil
		entry.Sections[section] = append(entry.Sections[section], *item)
		item = nil
	}
	flushEntry := func() {
		if entry == nil {
			return
		}
		flushItem()
		entry.Notes = strings.Join(notes, "\n")
		notes = nil
		cl.Entries = append(cl.Entries, *entry)
		entry, section = nil, ""
	}
	// addTo appends a content line to dst, restoring blank lines that preceded it
	// except at the very start, so notes and bodies carry no leading blank padding
	// (the template supplies it and a re-render stays byte-stable).
	addTo := func(dst []string, text string) []string {
		for ; pending > 0; pending-- {
			if len(dst) > 0 {
				dst = append(dst, "")
			}
		}
		return append(dst, text)
	}

	for _, ln := range lines {
		if ln.trailer {
			if cl.TrailerOffset < 0 {
				cl.TrailerOffset = ln.off
			}
			trailer = append(trailer, ln.text)
			continue
		}
		if ln.underline {
			continue
		}
		if ln.heading != nil {
			flushEntry()
			entry = newEntry(ln, warn)
			pending = 0
			continue
		}
		text := ln.text
		if entry == nil {
			headerLines = append(headerLines, text)
			continue
		}
		if strings.TrimSpace(text) == "" {
			pending++
			continue
		}
		switch {
		case !ln.fence && !ln.comment && linkRefRegex.MatchString(text):
			if cl.FooterOffset < 0 {
				cl.FooterOffset = ln.off
			}
			if len(footer) > 0 && pending > 0 {
				footer = append(footer, "") // keep the blank line between footer groups
			}
			footer = append(footer, text)
			pending = 0
		case !ln.fence && !ln.comment && isSectionLine(text):
			flushItem()
			section, _ = sectionName(text)
			if _, ok := entry.Sections[section]; !ok {
				entry.Sections[section] = []git.ConventionalCommit{}
			}
			pending = 0
		case !ln.fence && !ln.comment && section != "" && bulletRegex.MatchString(text):
			flushItem()
			c := parseListItem(text[2:])
			item = &c
			pending = 0
		case item != nil:
			// A blank line right under the bullet separates paragraphs of a loose
			// item; unlike notes, the body keeps it.
			if len(body) == 0 {
				for ; pending > 0; pending-- {
					body = append(body, "")
				}
			}
			body = addTo(body, stripBodyIndent(ln))
		default:
			notes = addTo(notes, text)
		}
	}
	flushEntry()

	cl.Header = strings.Join(headerLines, "\n")
	if len(headerLines) > 0 {
		cl.Header += "\n"
	}
	if len(footer) > 0 {
		cl.Footer = strings.Join(footer, "\n")
	}
	cl.Trailer = strings.TrimRight(strings.Join(trailer, "\n"), "\n \t")
	return cl, nil
}

// sectionName returns the name of a "### Name" section heading line.
func sectionName(text string) (string, bool) {
	if !strings.HasPrefix(text, "### ") {
		return "", false
	}
	name := strings.TrimSpace(strings.TrimPrefix(text, "### "))
	return name, name != ""
}

func isSectionLine(text string) bool { _, ok := sectionName(text); return ok }

// stripIndent removes the continuation indent the template writes (two spaces) or a tab.
func stripIndent(s string) string {
	switch {
	case strings.HasPrefix(s, "  "):
		return s[2:]
	case strings.HasPrefix(s, "\t"), strings.HasPrefix(s, " "):
		return s[1:]
	}
	return s
}

// stripBodyIndent removes the indent the renderer added to a body line. A line
// of a fenced block loses only its fence's own indent, so tabs in code survive.
func stripBodyIndent(ln line) string {
	if ln.fence {
		return strings.TrimPrefix(ln.text, ln.fenceStrip)
	}
	return stripIndent(ln.text)
}

// newEntry builds an empty entry from a heading line.
func newEntry(ln line, warn bool) *ChangelogEntry {
	h := ln.heading
	e := &ChangelogEntry{
		Date:     h.date,
		Link:     h.link,
		Ref:      h.ref,
		Level:    h.level,
		Suffix:   h.suffix,
		Offset:   ln.off,
		Sections: make(map[string][]git.ConventionalCommit),
	}
	// "Unreleased" and other non-semver strings get a nil Version.
	if !strings.EqualFold(h.version, "Unreleased") {
		v, err := version.Parse(h.version)
		if err == nil {
			e.Version = v
			if h.version != v.String() {
				e.Raw = h.version // keep "v1.2.0" so a footer reference to it still resolves
			}
		} else {
			e.Label = h.version
			if warn {
				logger.Warn("keeping non-semver version heading as label", "version", h.version, "error", err)
			}
		}
	}
	return e
}

// parseListItem extracts scope, hash, and description from a list item text.
// Expected patterns:
//   - **scope**: description ([hash](url))
//   - description ([hash](url))
//   - **scope**: description
//   - description
func parseListItem(text string) git.ConventionalCommit {
	commit := git.ConventionalCommit{}

	if loc := hashLinkRegex.FindStringSubmatchIndex(text); loc != nil {
		m := hashLinkRegex.FindStringSubmatch(text)
		commit.Hash = m[1] + m[3]
		// Prefer the full hash from the link target so a re-render keeps the link intact.
		if um := commitURLHashRegex.FindStringSubmatch(m[2]); um != nil && strings.HasPrefix(um[1], m[1]) {
			commit.Hash = um[1]
		}
		commit.Link = m[2]
		text = strings.TrimSpace(text[:loc[0]])
	}

	matches := scopeRegex.FindStringSubmatch(text)
	if matches == nil {
		matches = colonScopeRegex.FindStringSubmatch(text)
		// "**Note:** text" is prose, not a scope: only identifier-like words qualify.
		if matches != nil && (!scopeWordRegex.MatchString(matches[1]) || proseLeads[strings.ToLower(matches[1])]) {
			matches = nil
		}
	}
	if matches != nil {
		commit.Scope = matches[1]
		commit.Description = matches[2]
	} else {
		commit.Description = text
	}

	return commit
}
