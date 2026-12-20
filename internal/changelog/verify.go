package changelog

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/myerscode/ship/internal/git"
)

var spaceRunRegex = regexp.MustCompile(`\s+`)

// colonScopeNormRegex finds a "**scope:**" prefix, which a render writes as "**scope**:".
var colonScopeNormRegex = regexp.MustCompile(`^(- )?\*\*([^*:]+):\*\*\s*`)

// contentLine is one normalised content line with its 1-based line number in the source.
type contentLine struct {
	text string
	no   int
}

// normalise ignores indentation, list-marker style and the trailing linked
// commit reference (compared as fields), so a faithful re-render of the same
// content yields the same line.
func normalise(text string) string {
	text = strings.TrimSpace(text)
	if bulletRegex.MatchString(text) {
		text = "- " + text[2:]
	}
	text = colonScopeNormRegex.ReplaceAllString(text, "$1**$2**: ")
	text = strings.TrimSpace(hashLinkRegex.ReplaceAllString(text, ""))
	return spaceRunRegex.ReplaceAllString(text, " ")
}

// ContentLines returns the normalised non-blank, non-heading lines of a changelog.
func ContentLines(content string) []string {
	lines, _, _ := scanLines(content)
	var out []string
	for _, ln := range lines {
		if ln.heading != nil || ln.underline {
			continue
		}
		if text := normalise(ln.text); text != "" {
			out = append(out, text)
		}
	}
	return out
}

// entryBlocks holds the content lines of one entry, in file order, grouped by
// the section they sit in ("" for the text before the first section).
type entryBlocks map[string][]contentLine

// contentBlocks groups the content lines of a changelog the way the parser
// assigns them: index 0 is the header, then one element per entry.
func contentBlocks(content string) []entryBlocks {
	lines, _, _ := scanLines(content)
	blocks := []entryBlocks{{}}
	section := ""
	for i, ln := range lines {
		switch {
		case ln.underline:
			continue
		case ln.heading != nil:
			blocks = append(blocks, entryBlocks{})
			section = ""
			continue
		}
		text := normalise(ln.text)
		if text == "" {
			continue
		}
		if len(blocks) > 1 && !ln.fence && !ln.comment {
			if linkRefRegex.MatchString(ln.text) {
				continue
			}
			if name, ok := sectionName(ln.text); ok {
				section = name
				continue
			}
		}
		cur := blocks[len(blocks)-1]
		cur[section] = append(cur[section], contentLine{text, i + 1})
	}
	return blocks
}

// verifyOrder requires every content line of the original to appear, in the
// same order, in the same block of the same entry of the output. Extra lines in
// the output (a closing code fence) are allowed.
func verifyOrder(originalText, rendered string) error {
	in, out := contentBlocks(originalText), contentBlocks(rendered)
	if len(in) != len(out) {
		return fmt.Errorf("reformat would lose data: input has %d entries, output has %d", len(in)-1, len(out)-1)
	}
	for i := range in {
		where := "the header"
		if i > 0 {
			where = fmt.Sprintf("entry %d", i)
		}
		for name, lines := range in[i] {
			have, next := out[i][name], 0
			for _, l := range lines {
				for next < len(have) && have[next].text != l.text {
					next++
				}
				if next == len(have) {
					in := "before the first section"
					if name != "" {
						in = fmt.Sprintf("section %q", name)
					}
					return fmt.Errorf("reformat would lose data: line %d (%q) in %s %s would be dropped or moved (a custom template may not render it, or the renderer cannot reproduce it in place)", l.no, l.text, where, in)
				}
				next++
			}
		}
	}
	return nil
}

// htmlBlockTagRegex matches an opening or closing tag of an element that starts
// a CommonMark HTML block (types 1 and 6: div, table, details, pre, ...). Group 1
// is "/" for a closing tag and group 2 is "/" for a self-closing one.
var htmlBlockTagRegex = regexp.MustCompile(`</?(?:div|table|thead|tbody|tr|td|th|details|section|blockquote|center|figure|aside|article|header|footer|nav|fieldset|form|pre|script|style|textarea)\b[^>]*>`)

// htmlBlockDepthChange is the net number of block elements text opens.
func htmlBlockDepthChange(lower string) int {
	n := 0
	for _, tag := range htmlBlockTagRegex.FindAllString(lower, -1) {
		switch {
		case strings.HasPrefix(tag, "</"):
			n--
		case !strings.HasSuffix(tag, "/>"):
			n++
		}
	}
	return n
}

// verifyRawHTML refuses content the renderer cannot reproduce in place: a raw
// HTML block (a comment or <details>) that spans a list item or a heading,
// and text that follows the link-reference footer inside an entry.
func verifyRawHTML(content string) error {
	lines, _, _ := scanLines(content)
	var (
		openAt     int    // line number where the open HTML block started, 0 when none
		openText   string // the opening line
		comment    bool
		details    int
		footerSeen bool
		inEntry    bool
	)
	for i, ln := range lines {
		no := i + 1
		if ln.underline {
			continue
		}
		if ln.heading != nil {
			if openAt > 0 {
				return fmt.Errorf("reformat would move content: line %d starts an entry inside the raw HTML block opened at line %d (%q)", no, openAt, openText)
			}
			inEntry, footerSeen = true, false
			continue
		}
		if ln.fence || !inEntry {
			continue
		}
		text := ln.text
		_, isSection := sectionName(text)
		if openAt > 0 && (isSection || bulletRegex.MatchString(text)) {
			return fmt.Errorf("reformat would move content: line %d (%q) is inside the raw HTML block opened at line %d (%q) and the renderer cannot keep it in place", no, strings.TrimSpace(text), openAt, openText)
		}
		if linkRefRegex.MatchString(text) {
			footerSeen = true
			continue
		}
		if footerSeen && strings.TrimSpace(text) != "" {
			return fmt.Errorf("reformat would move content: line %d (%q) follows the link-reference footer and would be attached to the previous item", no, strings.TrimSpace(text))
		}
		lower := strings.ToLower(text)
		if comment {
			if strings.Contains(text, "-->") {
				comment = false
			}
		} else if idx := strings.LastIndex(text, "<!--"); idx >= 0 && !strings.Contains(text[idx:], "-->") {
			comment = true
			if openAt == 0 {
				openAt, openText = no, strings.TrimSpace(text)
			}
		}
		details += htmlBlockDepthChange(lower)
		if details < 0 {
			details = 0
		}
		if !comment && details == 0 {
			openAt = 0
		} else if openAt == 0 {
			openAt, openText = no, strings.TrimSpace(text)
		}
	}
	return nil
}

// orderedItemRegex matches an ordered-list marker at column 0.
var orderedItemRegex = regexp.MustCompile(`^\d{1,9}[.)](?:\s|$)`)

// tabBulletRegex matches a bullet marker followed by a tab, which the parser does not read as a bullet.
var tabBulletRegex = regexp.MustCompile(`^[-*+]\t`)

// verifySectionsAndRefs refuses what the model would merge or move: two
// sections of one entry with the same name (they would become one), and a
// link-reference definition inside an entry that is followed by another entry
// (the renderer collects references at the end of the file).
func verifySectionsAndRefs(content string) error {
	lines, _, _ := scanLines(content)
	var (
		entry   string
		seen    map[string]bool
		refLine int
		refText string
	)
	for i, ln := range lines {
		if ln.underline {
			continue
		}
		if ln.heading != nil {
			if refLine > 0 {
				return fmt.Errorf("reformat would move content: line %d (%q) is a link reference inside %s and would be moved to the end of the file", refLine, refText, entry)
			}
			entry, seen = ln.heading.version, map[string]bool{}
			continue
		}
		if ln.fence || ln.comment || seen == nil {
			continue
		}
		if linkRefRegex.MatchString(ln.text) {
			if refLine == 0 {
				refLine, refText = i+1, strings.TrimSpace(ln.text)
			}
			continue
		}
		if name, ok := sectionName(ln.text); ok {
			if seen[name] {
				return fmt.Errorf("reformat would merge sections: %q appears more than once in %s (line %d)", name, entry, i+1)
			}
			seen[name] = true
		}
	}
	return nil
}

// endsEntry reports whether only blank lines or the entry's end (a heading or
// a link reference) follow, so a paragraph before it is the entry's closing text.
func endsEntry(rest []line) bool {
	for _, ln := range rest {
		if ln.underline || strings.TrimSpace(ln.text) == "" {
			continue
		}
		return ln.heading != nil || linkRefRegex.MatchString(ln.text)
	}
	return true
}

// verifyItemBlocks refuses text after a list item that the renderer would
// pull into the item: an ordered list, a "-<tab>" bullet, or a closing
// paragraph after a blank line without the indent of the item's content.
// Prose in the middle of an entry stays attached to the preceding item, as documented.
func verifyItemBlocks(content string) error {
	lines, _, _ := scanLines(content)
	var (
		inItem bool
		blank  bool
	)
	for i, ln := range lines {
		if ln.underline || ln.heading != nil {
			inItem, blank = false, false
			continue
		}
		if ln.fence || ln.comment {
			blank = false
			continue
		}
		text := ln.text
		switch {
		case strings.TrimSpace(text) == "":
			blank = true
			continue
		case isSectionLine(text) || linkRefRegex.MatchString(text):
			inItem = false
		case bulletRegex.MatchString(text):
			inItem = true
		case inItem && (orderedItemRegex.MatchString(text) || tabBulletRegex.MatchString(text) || blank && indentWidth(text) < 2 && fenceMarker(text) == "" && endsEntry(lines[i+1:])):
			return fmt.Errorf("reformat would move content: line %d (%q) follows a list item as a separate block and would be nested into that item", i+1, strings.TrimSpace(text))
		}
		blank = false
	}
	return nil
}

// VerifyNoLoss checks that rendered still contains everything in original:
// the same entries, sections and item counts, the same footer, and every
// non-blank content line. It returns an error naming the first thing lost.
func VerifyNoLoss(original *Changelog, originalText, rendered string) error {
	reparsed, err := ParseQuiet(rendered)
	if err != nil {
		return fmt.Errorf("reformatted changelog failed verification: %w", err)
	}
	if len(reparsed.Entries) != len(original.Entries) {
		return fmt.Errorf("reformat would lose data: input has %d entries, output has %d", len(original.Entries), len(reparsed.Entries))
	}
	for i := range original.Entries {
		in, out := original.Entries[i], reparsed.Entries[i]
		if in.DisplayVersion() != out.DisplayVersion() {
			return fmt.Errorf("reformat would lose data: entry %d is %s, output has %s", i+1, in.DisplayVersion(), out.DisplayVersion())
		}
		if err := verifyEntryFields(in, out); err != nil {
			return err
		}
		for name, commits := range in.Sections {
			if _, ok := out.Sections[name]; !ok {
				return fmt.Errorf("reformat would lose data: section %q in %s was dropped from the output (is the template skipping empty sections?)", name, in.DisplayVersion())
			}
			if got := len(out.Sections[name]); got != len(commits) {
				return fmt.Errorf("reformat would lose data: section %q in %s has %d commits, output has %d", name, in.DisplayVersion(), len(commits), got)
			}
			for j, c := range commits {
				if err := verifyCommitFields(in.DisplayVersion(), name, c, out.Sections[name][j]); err != nil {
					return err
				}
			}
		}
	}
	if original.Footer != reparsed.Footer {
		return fmt.Errorf("reformat would lose data: link-reference footer would change (is the template dropping it?)")
	}

	if err := verifyRawHTML(originalText); err != nil {
		return err
	}
	if err := verifyItemBlocks(originalText); err != nil {
		return err
	}
	if err := verifySectionsAndRefs(originalText); err != nil {
		return err
	}
	if err := verifyOrder(originalText, rendered); err != nil {
		return err
	}
	return nil
}

// lossMessage words a mismatch: an empty output means the template dropped the
// value, anything else means it came out in a different form.
func lossMessage(what, where, in, out string) error {
	hint := "the template may be writing it in a different format"
	if out == "" {
		hint = "is the template dropping it?"
	}
	return fmt.Errorf("reformat would lose data: %s of %s was %q, output has %q (%s)", what, where, in, out, hint)
}

// verifyEntryFields checks the heading metadata survived the render.
func verifyEntryFields(in, out ChangelogEntry) error {
	for _, f := range []struct{ name, in, out string }{
		{"date", in.Date, out.Date},
		{"heading link", in.Link, out.Link},
		{"heading reference", in.Ref, out.Ref},
		{"heading suffix", in.Suffix, out.Suffix},
	} {
		if f.in != f.out {
			return lossMessage(f.name, in.DisplayVersion(), f.in, f.out)
		}
	}
	return nil
}

// verifyCommitFields checks a commit's description, scope, hash and link survived the render.
func verifyCommitFields(ver, section string, in, out git.ConventionalCommit) error {
	where := fmt.Sprintf("%q in %s / %s", in.Description, ver, section)
	for _, f := range []struct{ name, in, out string }{
		{"description", in.Description, out.Description},
		{"scope", in.Scope, out.Scope},
		{"commit hash", in.Hash, out.Hash},
		{"commit link", in.Link, out.Link},
	} {
		if f.in != f.out {
			return lossMessage(f.name, where, f.in, f.out)
		}
	}
	return nil
}
