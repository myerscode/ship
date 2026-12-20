package changelog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"text/template"

	"github.com/myerscode/ship/internal/git"
)

// JSONEntry is a JSON-serializable representation of a changelog entry.
//
// notes is the free text between the heading and the first section; link and
// suffix are the heading's link target and trailing metadata such as "[YANKED]".
// items lists bullets that sit directly under the entry with no "###" section
// (a hand-written "## [1.0.0]" followed by "- fix"); the same text stays in notes.
type JSONEntry struct {
	Version  string        `json:"version"`
	Date     string        `json:"date"`
	Link     string        `json:"link,omitempty"`
	Suffix   string        `json:"suffix,omitempty"`
	Notes    string        `json:"notes,omitempty"`
	Items    []JSONCommit  `json:"items,omitempty"`
	Sections []JSONSection `json:"sections"`
}

// JSONSection is a JSON-serializable representation of a changelog section.
type JSONSection struct {
	Name    string       `json:"name"`
	Commits []JSONCommit `json:"commits"`
}

// JSONCommit is a JSON-serializable representation of a commit in the changelog.
type JSONCommit struct {
	Description string `json:"description"`
	Scope       string `json:"scope,omitempty"`
	Hash        string `json:"hash,omitempty"`
	Body        string `json:"body,omitempty"`
}

// EntryToJSON converts a ChangelogEntry to its JSON-friendly representation.
func EntryToJSON(entry *ChangelogEntry) JSONEntry {
	je := JSONEntry{
		Version:  entry.DisplayVersion(),
		Date:     entry.Date,
		Link:     entry.Link,
		Suffix:   entry.Suffix,
		Notes:    entry.Notes,
		Sections: []JSONSection{},
	}
	if je.Link == "" {
		je.Link = refTarget(entry.RefDef)
	}
	for _, c := range notesItems(entry.Notes) {
		je.Items = append(je.Items, JSONCommit{Description: c.Description, Scope: c.Scope, Hash: c.Hash, Body: c.Body})
	}

	// Use sectionOrder for consistent output
	rendered := make(map[string]bool)
	for _, name := range sectionOrder {
		commits, ok := entry.Sections[name]
		if !ok {
			continue
		}
		je.Sections = append(je.Sections, convertSectionToJSON(name, commits))
		rendered[name] = true
	}

	// Remaining sections alphabetically
	var extra []string
	for name := range entry.Sections {
		if !rendered[name] {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	for _, name := range extra {
		je.Sections = append(je.Sections, convertSectionToJSON(name, entry.Sections[name]))
	}

	return je
}

// EntriesToJSON converts a slice of ChangelogEntry to JSON-friendly representations.
func EntriesToJSON(entries []ChangelogEntry) []JSONEntry {
	result := make([]JSONEntry, 0, len(entries))
	for i := range entries {
		result = append(result, EntryToJSON(&entries[i]))
	}
	return result
}

// FormatJSON marshals a single entry to indented JSON.
func FormatJSON(entry *ChangelogEntry) (string, error) {
	return marshalJSON(EntryToJSON(entry))
}

// FormatEntriesJSON marshals multiple entries to indented JSON.
func FormatEntriesJSON(entries []ChangelogEntry) (string, error) {
	return marshalJSON(EntriesToJSON(entries))
}

// marshalJSON indents v and leaves <, > and & unescaped so descriptions stay readable.
// The result ends with one newline, like markdown output, so callers print it as is.
func marshalJSON(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// convertSectionToJSON converts a section name and its commits to a JSONSection.
func convertSectionToJSON(name string, commits []git.ConventionalCommit) JSONSection {
	js := JSONSection{Name: name, Commits: []JSONCommit{}}
	for _, c := range commits {
		js.Commits = append(js.Commits, JSONCommit{
			Description: c.Description,
			Scope:       c.Scope,
			Hash:        c.Hash,
			Body:        c.Body,
		})
	}
	return js
}

// FormatQueryOutput formats changelog query results as markdown or JSON based on the format string.
// Pass a single entry OR a slice of entries (not both).
// Supported formats: "markdown", "json". A nil tmpl uses the default template; JSON ignores it.
func FormatQueryOutput(entry *ChangelogEntry, entries []ChangelogEntry, format string, tmpl *template.Template) (string, error) {
	switch format {
	case "json":
		if entry != nil {
			return FormatJSON(entry)
		}
		return FormatEntriesJSON(entries)
	case "markdown":
		if entry != nil {
			entries = []ChangelogEntry{*entry}
		}
		return formatEntriesMarkdown(entries, tmpl)
	default:
		return "", fmt.Errorf("unknown format %q: supported formats are 'markdown' and 'json'", format)
	}
}

// formatEntriesMarkdown renders entries in their given order without the file
// preamble, so the output can be used directly as release notes.
func formatEntriesMarkdown(entries []ChangelogEntry, tmpl *template.Template) (string, error) {
	if tmpl == nil {
		tmpl = DefaultTemplate()
	}
	data := NewChangelogData("", entries)
	data.Header = ""
	// A reference-style heading needs its definition to stay a link.
	var defs []string
	for _, e := range entries {
		if e.RefDef != "" && !slices.Contains(defs, e.RefDef) {
			defs = append(defs, e.RefDef)
		}
	}
	data.Footer = strings.Join(defs, "\n")
	out, err := Render(tmpl, data)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(out, "\n") + "\n", nil
}

// notesItems extracts the top-level bullets from an entry's notes, with their
// indented continuation lines as the body. Bullets inside a code fence are text.
func notesItems(notes string) []git.ConventionalCommit {
	var (
		items []git.ConventionalCommit
		body  []string
		open  string
	)
	flush := func() {
		if len(items) > 0 {
			items[len(items)-1].Body = strings.TrimSpace(strings.Join(body, "\n"))
		}
		body = nil
	}
	for _, l := range strings.Split(notes, "\n") {
		delim, now := fenceStep(open, l)
		inFence := delim || open != ""
		open = now
		switch {
		case !inFence && bulletRegex.MatchString(l):
			flush()
			items = append(items, parseListItem(l[2:]))
		case len(items) > 0:
			body = append(body, stripIndent(l))
		}
	}
	flush()
	return items
}
