package changelog

import (
	"sort"

	"ship/internal/support/config"
)

// FormatMarkdown formats changelog entries as markdown
func FormatMarkdown(entries []ChangelogEntry) string {
	// Sort entries by version (newest first)
	// Nil-version entries (Unreleased) sort to the front
	// Sort a copy so the caller's slice is left untouched.
	entries = append([]ChangelogEntry(nil), entries...)
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Version == nil {
			return entries[j].Version != nil
		}
		if entries[j].Version == nil {
			return false
		}
		return entries[i].Version.IsGreaterThan(entries[j].Version)
	})

	data := NewChangelogData("", entries)
	tmpl := DefaultTemplate()
	result, err := Render(tmpl, data)
	if err != nil {
		// Fallback: this should never happen with the default template
		// but we don't want to break the function signature
		return ""
	}
	return result
}

// sectionOrder defines the rendering order for changelog sections.
// Known sections render in this order; unknown sections are appended alphabetically.
var sectionOrder = func() []string {
	headers := make([]string, 0)
	headers = append(headers, "Breaking Changes")
	for _, ct := range config.DefaultChangelogTypes {
		headers = append(headers, ct.Header)
	}
	return headers
}()
