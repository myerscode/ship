package changelog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"text/template"

	"github.com/myerscode/ship/internal/git"
)

// JSONEntry is a JSON-serializable representation of a changelog entry.
type JSONEntry struct {
	Version  string        `json:"version"`
	Date     string        `json:"date"`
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
		Sections: []JSONSection{},
	}

	// Use sectionOrder for consistent output
	rendered := make(map[string]bool)
	for _, name := range sectionOrder {
		commits, ok := entry.Sections[name]
		if !ok || len(commits) == 0 {
			continue
		}
		je.Sections = append(je.Sections, convertSectionToJSON(name, commits))
		rendered[name] = true
	}

	// Remaining sections alphabetically
	var extra []string
	for name := range entry.Sections {
		if !rendered[name] && len(entry.Sections[name]) > 0 {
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
func marshalJSON(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

// convertSectionToJSON converts a section name and its commits to a JSONSection.
func convertSectionToJSON(name string, commits []git.ConventionalCommit) JSONSection {
	js := JSONSection{Name: name}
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
	out, err := Render(tmpl, data)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(out, "\n") + "\n", nil
}
