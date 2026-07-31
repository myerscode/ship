# Changelog Parser & Template System — Design

## Architecture

The feature adds two major internal capabilities (parser + template engine) and exposes them through new flags on the existing `ship changelog` command. No new top-level commands are introduced.

```
┌──────────────────────────────────────────────────────────┐
│  cmd/changelog.go                                        │
│  (new flags: --reformat, --validate, --show, --latest,   │
│   --diff, --format, --template)                          │
└──────────────┬───────────────────────────────────────────┘
               │
┌──────────────▼───────────────────────────────────────────┐
│  internal/services/changelog.go                          │
│  (orchestrates parse/generate/render/validate)           │
└──────────────┬───────────────────────────────────────────┘
               │
    ┌──────────┼──────────┬──────────────┐
    │          │          │              │
┌───▼───┐ ┌───▼───┐ ┌────▼────┐ ┌──────▼──────┐
│parser │ │genera-│ │template │ │  validate   │
│       │ │tor    │ │engine   │ │             │
└───────┘ └───────┘ └─────────┘ └─────────────┘
    internal/changelog/
```

---

## Data Model

### Parsed Structure

```go
// Changelog represents a fully parsed changelog file.
type Changelog struct {
    Header  string           // preamble text before first version entry
    Entries []ChangelogEntry // ordered newest-first
}

// ChangelogEntry already exists — reused as-is:
type ChangelogEntry struct {
    Version  *version.Version
    Date     string
    Sections map[string][]git.ConventionalCommit
}
```

For entries parsed from a file (not generated from git), the `ConventionalCommit` fields will be partially populated:
- `Description` — the list item text
- `Scope` — extracted if present (bold prefix pattern)
- `Hash` — extracted if a commit link is present
- `Type` — empty (not recoverable from changelog format)

### Template Data

```go
// ChangelogData is the root context passed to templates.
type ChangelogData struct {
    Header  string
    Entries []TemplateEntry
}

// TemplateEntry wraps ChangelogEntry with template-friendly accessors.
type TemplateEntry struct {
    Version  string // "1.2.3"
    Date     string // formatted date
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
    Author      string
    Breaking    bool
}
```

---

## Parser Design

### Approach

Line-by-line scanner using `bufio.Scanner`. No regex-heavy approach — just prefix matching:

```
"# "        → top-level heading (part of header)
"## ["      → version entry start
"### "      → section start
"- "        → commit/entry item
"  "        → continuation of previous item (body)
everything else → appended to current context (header or ignored)
```

### State Machine

```
START → reading header lines
     ↓ (on "## [")
IN_ENTRY → captured version + date
     ↓ (on "### ")
IN_SECTION → captured section name
     ↓ (on "- ")
IN_ITEM → captured description, extract scope/hash
     ↓ (on "  ")
IN_ITEM_BODY → append to body
     ↓ (on "## [" or "### " or "- " or EOF)
→ emit item, transition
```

### Entry Parsing

Version heading: `## [1.2.3] - January 2, 2025`
- Regex: `^## \[([^\]]+)\]\s*(?:-\s*(.+))?$`
- Captures: version string, optional date string

List item: `- **scope**: description ([abc12345](#/abc12345))`
- Extract scope from bold prefix pattern
- Extract hash from trailing link pattern
- Everything else is the description

### Error Handling

The parser is lenient by design:
- Unknown lines are skipped (not errors)
- Missing dates result in empty string (not error)
- Malformed version strings skip that entry with a warning
- Only return error for truly unreadable input (empty file, binary content)

---

## Template Engine Design

### Loading

```go
func LoadTemplate(path string) (*template.Template, error)
func DefaultTemplate() *template.Template
```

Resolution order:
1. `--template` flag path
2. `changelog-template` config value
3. Embedded default template

### Default Template

The default template is embedded via `//go:embed` and produces byte-for-byte identical output to the current `FormatMarkdown` function. Once validated, `FormatMarkdown` becomes a thin wrapper that calls the template engine.

### Function Map

```go
var funcMap = template.FuncMap{
    "truncate":   func(n int, s string) string { ... },
    "upper":      strings.ToUpper,
    "lower":      strings.ToLower,
    "dateFormat": func(format, date string) string { ... },
    "commitURL":  func(hash string) string { ... }, // uses repository-url config
    "sorted":     func(sections map[string][]Commit) []Section { ... },
    "join":       strings.Join,
}
```

### Rendering

```go
func Render(tmpl *template.Template, data ChangelogData) (string, error)
```

Renders to a `bytes.Buffer`, returns the string. Never writes directly to disk — the caller handles file I/O via `fsutil.WriteFile`.

---

## Command Design

All new functionality lives as flags on the existing `ship changelog` command:

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--reformat` | bool | false | Parse and re-render the changelog |
| `--validate` | bool | false | Check structural correctness |
| `--show` | string | "" | Print entry for a specific version |
| `--latest` | bool | false | Print the most recent entry |
| `--diff` | string | "" | Print entries between two versions (format: `v1..v2`) |
| `--format` | string | "markdown" | Output format: `markdown` or `json` |
| `--template` | string | "" | Path to custom Go template file |

Mutual exclusivity:
- `--reformat`, `--validate`, `--show`, `--latest`, `--diff` are mutually exclusive with each other and with the default generate/update behavior
- `--format` only applies to `--show`, `--latest`, `--diff`

### Validation Output

```
$ ship changelog --validate
✓ 12 version entries found
✗ Version 1.3.0 is missing from changelog (tag exists)
✗ Empty section "Bug Fixes" in version 2.0.0
✗ Versions not sorted: 1.1.0 appears before 1.2.0
✓ No duplicate versions

3 issues found
```

Exit code 0 if no issues, 1 if issues found.

---

## Migration Strategy

### Phase 1: Parser (no user-facing changes)

- Implement `changelog.Parse()`
- Property tests: round-trip with `FormatMarkdown`
- No changes to existing behavior

### Phase 2: Template Engine (backward-compatible)

- Implement template loading + rendering
- Default template produces identical output to current code
- Replace `FormatMarkdown` internals with template call
- Add `--template` flag and `changelog-template` config
- Existing users see no difference

### Phase 3: Smarter Updates (behavioral improvement)

- Replace `insertEntryIntoChangelog` with parse → modify → render
- Duplicate detection via parsed data
- Existing tests should continue to pass (same output)

### Phase 4: New Subcommands

- Add `--reformat`, `--validate`, `--show`, `--latest`, `--diff`
- Each can be implemented and released independently

---

## File Layout

```
internal/changelog/
├── parser.go            # Parse(content string) (*Changelog, error)
├── parser_test.go       # Unit + property tests
├── template.go          # Template loading, func map, Render()
├── template_test.go     # Custom template rendering tests
├── templates/
│   └── default.tmpl     # Embedded default template
├── validate.go          # Structural validation logic
├── validate_test.go
├── generator.go         # Existing — generates entries from git
├── markdown.go          # Existing — becomes thin wrapper over template
├── markdown_test.go     # Existing
└── file.go              # Existing — read/write

internal/support/config/
├── config.go            # Add changelog-template, changelog-date-format,
│                        #   changelog-header, repository-url
└── types.go             # Existing
```

---

## Configuration Additions

```yaml
# .ship.yaml

# Path to a custom Go template file for changelog rendering
changelog-template: ""

# Go time format string for entry dates
changelog-date-format: "January 2, 2006"

# Custom header preamble (replaces default Keep a Changelog text)
changelog-header: ""

# Repository URL for commit links in templates
repository-url: ""
```

Environment variables:
- `SHIP_CHANGELOG_TEMPLATE`
- `SHIP_CHANGELOG_DATE_FORMAT`
- `SHIP_CHANGELOG_HEADER`
- `SHIP_REPOSITORY_URL`

---

## Key Design Decisions

1. **Lenient parser** — tolerate formatting variations rather than rejecting files. Users have hand-edited changelogs; we should work with them, not against them.

2. **Template over code** — rendering logic lives in a template (even the default one). This ensures custom templates have access to the same power as the built-in renderer.

3. **No new commands** — everything hangs off `ship changelog` with flags. Keeps the CLI surface small and discoverable.

4. **Parsed entries use ConventionalCommit struct** — reuse the existing type even for parsed data. Fields that aren't recoverable from the changelog (like `Type`) are left empty. This avoids a parallel type hierarchy.

5. **Atomic writes** — template rendering writes to a temp file then renames. A bad template can't corrupt the changelog.

6. **Phase-based rollout** — parser first (risk-free), then template (backward-compatible), then new features. Each phase is independently valuable and testable.
