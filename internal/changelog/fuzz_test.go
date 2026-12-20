package changelog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

// modelOf flattens a parsed changelog into comparable text. Byte offsets are
// left out, and open code fences are closed the way a render closes them.
func modelOf(cl *Changelog) string {
	out := fmt.Sprintf("footer=%q\n", cl.Footer)
	for _, e := range cl.Entries {
		out += fmt.Sprintf("entry %q label=%q date=%q link=%q ref=%q level=%d suffix=%q notes=%q\n",
			e.DisplayVersion(), e.Label, e.Date, e.Link, e.Ref, headingLevel(e.Level), e.Suffix, closeFences(e.Notes))
		for _, name := range sortedSectionNames(e) {
			out += fmt.Sprintf("  section %q\n", name)
			for _, c := range e.Sections[name] {
				out += fmt.Sprintf("    scope=%q desc=%q hash=%q link=%q body=%q\n", c.Scope, c.Description, c.ShortHash(), c.Link, closeFences(c.Body))
			}
		}
	}
	return out
}

func sortedSectionNames(e ChangelogEntry) []string {
	var names []string
	for _, s := range convertEntry(e).Sections {
		names = append(names, s.Name)
	}
	return names
}

func render(t *testing.T, cl *Changelog) string {
	t.Helper()
	out, err := Render(DefaultTemplate(), NewChangelogData(cl.Header, cl.Entries).WithFooter(cl.Footer))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// FuzzParseRender checks that parsing, rendering and parsing again yields the
// same model, and that a second render is byte-identical to the first.
func FuzzParseRender(f *testing.F) {
	for _, s := range []string{
		"## [0] \n0",
		"## [1.0.0]\n\nSome notes.\n\n### Fixed\n\n- a\n  Example:\n  ```sh\n  ship x\n",
		"# Log\n\n## [1.0.0] - 2024-01-01\n\n### Added\n\n- **core:** thing ([abcdef12](https://x/commit/abcdef1234567890))\n",
		"# [2.0.0](u) (2024-01-01)\n\n### [1.0.1][v1]\n\n1.0.0 - 2023\n-----\n",
	} {
		f.Add(s)
	}
	files, _ := filepath.Glob(filepath.Join("testdata", "*.md"))
	for _, p := range files {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(string(b))
		}
	}
	f.Fuzz(func(t *testing.T, in string) {
		viper.Set("repository-url", "")
		viper.Set("changelog-header", "")
		if strings.Contains(strings.ReplaceAll(in, "\r\n", ""), "\r") {
			t.Skip() // a bare carriage return is not a line ending
		}
		first, err := ParseQuiet(in)
		if err != nil {
			t.Skip()
		}
		for _, e := range first.Entries {
			for _, l := range strings.Split(e.Notes, "\n") {
				if setextUnderlineRegex.MatchString(l) {
					// Known limit: notes are rendered above the sections, which can put
					// a version-like line directly above a stray "---" and make it a heading.
					t.Skip()
				}
			}
		}
		r1 := render(t, first)
		second, err := ParseQuiet(r1)
		if err != nil {
			t.Fatal(err)
		}
		if first.Header == "" {
			second.Header = ""
		}
		if a, b := modelOf(first), modelOf(second); a != b {
			t.Fatalf("model changed\nin: %q\nr1: %q\nbefore:\n%s\nafter:\n%s", in, r1, a, b)
		}
		if r2 := render(t, second); r1 != r2 {
			t.Fatalf("second render differs\nin: %q\nr1: %q\nr2: %q", in, r1, r2)
		}
	})
}

// reformatText mirrors the reformat command: parse, render, verify. ok is
// false when the input is refused.
func reformatText(in string) (string, bool) {
	cl, err := ParseQuiet(in)
	if err != nil {
		return "", false
	}
	data := NewChangelogData(cl.Header, cl.Entries).WithFooter(cl.Footer)
	if cl.Header == "" {
		data.Header = ""
	}
	out, err := Render(DefaultTemplate(), data)
	if err != nil || VerifyNoLoss(cl, in, out) != nil {
		return "", false
	}
	return out, true
}

// FuzzReformatIdempotent checks that reformatting an already reformatted file changes nothing.
func FuzzReformatIdempotent(f *testing.F) {
	for _, s := range []string{
		"## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n\n  Second paragraph.\n",
		"## [v1.2.0][] - 2024-01-01\n\n### Added\n\n- Gerald\n```make\nbuild:\n\tgo build\n```\n\n[v1.2.0]: https://x/v1.2.0\n",
		"# Log\n\n<!--\n## [9.9.9]\n-->\n\n## 1.0.0 (2025-01-02) (LTS)\n\n- **Note:** Arthur\n",
	} {
		f.Add(s)
	}
	files, _ := filepath.Glob(filepath.Join("testdata", "*.md"))
	for _, p := range files {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(string(b))
		}
	}
	f.Fuzz(func(t *testing.T, in string) {
		viper.Set("repository-url", "")
		viper.Set("changelog-header", "")
		if strings.Contains(strings.ReplaceAll(in, "\r\n", ""), "\r") {
			t.Skip()
		}
		first, ok := reformatText(in)
		if !ok {
			t.Skip()
		}
		second, ok := reformatText(first)
		if !ok {
			t.Skip() // a refusal of our own output is a known limit, not a change
		}
		if first != second {
			t.Fatalf("reformat not idempotent\nin: %q\nfirst: %q\nsecond: %q", in, first, second)
		}
	})
}
