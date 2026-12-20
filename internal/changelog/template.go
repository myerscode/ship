package changelog

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/template"
	"time"

	"github.com/spf13/viper"

	"github.com/myerscode/ship/internal/git"
)

// templateFuncMap returns the function map available to changelog templates.
func templateFuncMap() template.FuncMap {
	return template.FuncMap{
		"truncate": func(n int, s string) string {
			if r := []rune(s); n >= 0 && len(r) > n {
				return string(r[:n])
			}
			return s
		},
		"upper": strings.ToUpper,
		"lower": strings.ToLower,
		"dateFormat": func(format, date string) string {
			// The configured changelog-date-format comes first: it is how ship wrote the date.
			formats := []string{
				dateLayout(),
				"January 2, 2006",
				"2006-01-02",
				"Jan 2, 2006",
				"02 Jan 2006",
				"2006-01-02T15:04:05Z07:00",
			}
			for _, f := range formats {
				t, err := time.Parse(f, date)
				if err == nil {
					return t.Format(format)
				}
			}
			return date
		},
		"commitURL": func(hash string) string {
			repoURL := viper.GetString("repository-url")
			if repoURL == "" {
				return ""
			}
			return fmt.Sprintf("%s/commit/%s", strings.TrimRight(repoURL, "/"), hash)
		},
		"sorted": func(sections []TemplateSection) []TemplateSection {
			result := make([]TemplateSection, len(sections))
			copy(result, sections)
			sort.Slice(result, func(i, j int) bool {
				return result[i].Name < result[j].Name
			})
			return result
		},
		"join":       strings.Join,
		"splitLines": func(s string) []string { return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") },
	}
}

// DefaultTemplate returns the built-in embedded changelog template.
func DefaultTemplate() *template.Template {
	tmpl, err := template.New("changelog").Funcs(templateFuncMap()).Parse(defaultTemplateStr)
	if err != nil {
		// This should never happen since the embedded template is tested
		panic(fmt.Sprintf("failed to parse embedded default template: %v", err))
	}
	return tmpl
}

// LoadTemplate loads a custom changelog template from the given file path.
// If path is empty, returns the default template.
// Returns clear errors for template syntax issues.
func LoadTemplate(path string) (*template.Template, error) {
	if path == "" {
		return DefaultTemplate(), nil
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read template file %q: %w", path, err)
	}
	tmpl, err := template.New("changelog").Funcs(templateFuncMap()).Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("template syntax error in %q: %w", path, err)
	}
	return tmpl, nil
}

// defaultHeader is the standard Keep a Changelog preamble used when no custom header is provided.
const defaultHeader = `# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

`

// ChangelogData is the root context passed to templates.
type ChangelogData struct {
	Header  string
	Entries []TemplateEntry
	// Footer holds link-reference definitions; Render appends it after the
	// template output so custom templates cannot drop it.
	Footer string
}

// TemplateEntry wraps ChangelogEntry with template-friendly accessors.
type TemplateEntry struct {
	Version  string // "1.2.3"
	Date     string // formatted date
	Hashes   string // heading marker: "##" unless the entry was parsed at another level
	Link     string // link target of the heading, when the entry had one
	Ref      string // reference-style suffix of the heading ("[]" or "[v1]"), when the entry had one
	Suffix   string // trailing heading metadata such as "[YANKED]"
	Notes    string // verbatim text between the heading and the first section
	Sections []TemplateSection
}

// TemplateSection provides ordered iteration (maps don't have stable order in templates).
type TemplateSection struct {
	Name    string
	Commits []TemplateCommit
}

// TemplateCommit exposes commit fields for template use.
type TemplateCommit struct {
	Description string
	Scope       string
	Hash        string
	ShortHash   string // first 8 chars
	Link        string // commit link target kept from a parsed changelog, empty for generated commits
	Author      string
	Breaking    bool
	Body        string
}

// NewChangelogData converts a header and slice of ChangelogEntry into the template-friendly ChangelogData.
func NewChangelogData(header string, entries []ChangelogEntry) ChangelogData {
	if header == "" {
		// Check for configured custom header, fall back to default
		if configured := viper.GetString("changelog-header"); configured != "" {
			// End with exactly one blank line so the first heading never glues onto the header.
			header = strings.TrimRight(configured, "\r\n") + "\n\n"
		} else {
			header = defaultHeader
		}
	}

	templateEntries := make([]TemplateEntry, 0, len(entries))
	for _, entry := range entries {
		templateEntries = append(templateEntries, convertEntry(entry))
	}

	return ChangelogData{
		Header:  header,
		Entries: templateEntries,
	}
}

// WithFooter returns data with the given link-reference footer attached.
func (d ChangelogData) WithFooter(footer string) ChangelogData {
	d.Footer = footer
	return d
}

// headingLevel is the heading level to render: a parsed level of 1 to 3, else 2.
func headingLevel(l int) int {
	if l < 1 || l > 3 {
		return 2
	}
	return l
}

// convertEntry converts a single ChangelogEntry to a TemplateEntry with ordered sections.
func convertEntry(entry ChangelogEntry) TemplateEntry {
	te := TemplateEntry{
		Version: entry.DisplayVersion(),
		Hashes:  strings.Repeat("#", headingLevel(entry.Level)),
		Date:    entry.Date,
		Link:    entry.Link,
		Ref:     entry.Ref,
		Suffix:  entry.Suffix,
		Notes:   closeFences(entry.Notes),
	}

	// Render known sections in sectionOrder first
	rendered := make(map[string]bool)
	for _, name := range sectionOrder {
		commits, ok := entry.Sections[name]
		if !ok {
			continue
		}
		te.Sections = append(te.Sections, TemplateSection{
			Name:    name,
			Commits: convertCommits(commits),
		})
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
		te.Sections = append(te.Sections, TemplateSection{
			Name:    name,
			Commits: convertCommits(entry.Sections[name]),
		})
	}

	return te
}

// convertCommits converts a slice of git.ConventionalCommit to []TemplateCommit.
func convertCommits(commits []git.ConventionalCommit) []TemplateCommit {
	result := make([]TemplateCommit, 0, len(commits))
	for _, c := range commits {
		result = append(result, convertCommit(c))
	}
	return result
}

// convertCommit converts a single git.ConventionalCommit to a TemplateCommit.
func convertCommit(c git.ConventionalCommit) TemplateCommit {
	return TemplateCommit{
		Description: c.Description,
		Scope:       c.Scope,
		Hash:        c.Hash,
		ShortHash:   c.ShortHash(),
		Link:        c.Link,
		Author:      c.Author,
		Breaking:    c.Breaking,
		Body:        closeFences(c.Body),
	}
}

// containsBlock reports whether block appears in text on lines of its own.
func containsBlock(text, block string) bool {
	return strings.Contains("\n"+text+"\n", "\n"+block+"\n")
}

// Render executes the given template with the provided data and returns the rendered string.
// It never writes to disk directly — the caller handles file I/O.
func Render(tmpl *template.Template, data ChangelogData) (string, error) {
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("template rendering failed: %w", err)
	}
	out := buf.String()
	// A template that renders {{.Footer}} itself, wherever it puts it, already has it.
	if data.Footer != "" && !containsBlock(out, data.Footer) {
		out = strings.TrimRight(out, "\n") + "\n\n" + data.Footer + "\n"
	}
	return out, nil
}
