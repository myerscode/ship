package changelog

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/myerscode/ship/internal/git"
)

var spaceRunRegex = regexp.MustCompile(`\s+`)

// shortHashRegex matches a trailing bare 7 or 8 character hash, which a render without
// repository-url writes for a hash that was a link in the input.
var shortHashRegex = regexp.MustCompile(`\s*\([a-f0-9]{7,8}\)\s*$`)

// ContentLines returns the normalised non-blank, non-heading lines of a changelog.
// Normalisation ignores indentation, list-marker style and the trailing commit
// reference, so a faithful re-render of the same content yields the same lines.
func ContentLines(content string) []string {
	lines, _, _ := scanLines(content)
	var out []string
	for _, ln := range lines {
		if ln.heading != nil || ln.underline {
			continue
		}
		text := strings.TrimSpace(ln.text)
		if text == "" {
			continue
		}
		if bulletRegex.MatchString(text) {
			text = "- " + text[2:]
		}
		text = strings.TrimSpace(shortHashRegex.ReplaceAllString(hashLinkRegex.ReplaceAllString(text, ""), ""))
		out = append(out, spaceRunRegex.ReplaceAllString(text, " "))
	}
	return out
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

	have := map[string]int{}
	for _, l := range ContentLines(rendered) {
		have[l]++
	}
	for _, l := range ContentLines(originalText) {
		if have[l] == 0 {
			return fmt.Errorf("reformat would lose data: line %q is missing from the output (a custom template may not render it)", l)
		}
		have[l]--
	}
	return nil
}

// verifyEntryFields checks the heading metadata survived the render.
func verifyEntryFields(in, out ChangelogEntry) error {
	for _, f := range []struct{ name, in, out string }{
		{"date", in.Date, out.Date},
		{"heading link", in.Link, out.Link},
		{"heading suffix", in.Suffix, out.Suffix},
	} {
		if f.in != f.out {
			return fmt.Errorf("reformat would lose data: %s of %s was %q, output has %q (is the template dropping it?)", f.name, in.DisplayVersion(), f.in, f.out)
		}
	}
	return nil
}

// verifyCommitFields checks a commit's hash, scope and breaking flag survived the render.
// A hash may be shortened by the render, so one must be a prefix of the other.
func verifyCommitFields(ver, section string, in, out git.ConventionalCommit) error {
	where := fmt.Sprintf("%q in %s / %s", in.Description, ver, section)
	if in.Scope != out.Scope {
		return fmt.Errorf("reformat would lose data: scope of %s was %q, output has %q", where, in.Scope, out.Scope)
	}
	if in.Breaking != out.Breaking {
		return fmt.Errorf("reformat would lose data: breaking flag of %s would change", where)
	}
	if in.Hash != "" && out.Hash == "" && out.Description == in.Description+" ("+in.ShortHash()+")" {
		return nil // a bare 7-char hash is not re-parsed as a hash but is still in the text
	}
	if !strings.HasPrefix(in.Hash, out.Hash) && !strings.HasPrefix(out.Hash, in.Hash) || (in.Hash != "") != (out.Hash != "") {
		return fmt.Errorf("reformat would lose data: commit hash of %s was %q, output has %q (is the template dropping it?)", where, in.Hash, out.Hash)
	}
	return nil
}
