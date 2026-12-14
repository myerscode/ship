---
title: changelog
description: Generate or update CHANGELOG.md in Keep a Changelog format.
sidebar:
  order: 4
---

Generates or updates CHANGELOG.md following the [Keep a Changelog](https://keepachangelog.com/) format.

```bash
ship changelog [flags]
```

## How It Works

- If no changelog exists, creates one with entries for all tags
- If a changelog exists, adds an entry for every tag newer than the newest versioned entry that is missing from the file, not just the latest tag
- New entries are inserted after an `## [Unreleased]` entry, so Unreleased stays on top
- Existing content is preserved
- Use `--regenerate` to rebuild from scratch

### Commit Categorisation

Commits are grouped into sections based on the resolved type mapping. The built-in defaults are:

| Commit Type | Changelog Section |
|---|---|
| `feat`, `feature` | New Features |
| `fix`, `bugfix` | Bug Fixes |
| `perf` | Performance Improvements |
| `refactor` | Refactors |
| `test`, `tests` | Tests |
| `build`, `ci` | Build System |
| `doc`, `docs` | Documentation Changes |
| `style` | Code Style Changes |
| `chore` | Chores |
| `other` | Other Changes |
| `feat!`, `BREAKING CHANGE` | Breaking Changes |

Breaking commits (a `!` after the type, or a `BREAKING CHANGE:` footer) are listed under **Breaking Changes** instead of their type's section. A type listed in `exclude-types` stays excluded even when the commit is breaking.

The mapping is fully customisable via `changelog-types` and `exclude-types` in `.ship.yaml`. See [Configuration](../configuration.md) for details.

## Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--output` | `-o` | `CHANGELOG.md` | Changelog file path. Relative paths are resolved against `--directory`; the path must be inside the repository |
| `--regenerate` | | `false` | Regenerate entire changelog |
| `--commit` | | `false` | Auto-commit changelog to git |
| `--template` | | `""` | Path to custom Go template file |
| `--reformat` | | `false` | Reformat changelog through active template |
| `--validate` | | `false` | Validate structural correctness |

`--output` and `--template` are persistent flags, so they also work on subcommands such as `show`, where `--template` renders the markdown output (JSON is unaffected).

The `--reformat` and `--validate` flags are mutually exclusive with each other and with the default generate/update behaviour.

## Examples

```bash
# Preview what would be generated
ship changelog --dry-run

# Generate or update
ship changelog

# Regenerate from scratch
ship changelog --regenerate

# Generate and commit
ship changelog --commit --auto-approve

# Custom output file
ship changelog --output HISTORY.md
```

## Reformat

Parse an existing changelog and re-render it through the active template. Useful for standardising formatting after hand-edits or when switching to a custom template.

```bash
# Reformat using the default template
ship changelog --reformat

# Reformat with a custom template
ship changelog --reformat --template path/to/template.tmpl

# Preview the reformatted output
ship changelog --reformat --dry-run

# Reformat without confirmation prompt
ship changelog --reformat --auto-approve
```

Reformat only changes formatting. Version entries, dates, sections, commit descriptions, scopes, hashes and bodies are preserved, along with the file header, a UTF-8 BOM and CRLF line endings. A `[YANKED]` suffix on a version heading is kept.

Reformat refuses to write, and reports an error, if the result would lose anything the parser read, for example a custom template that drops sections or commits. Lines the parser does not recognise are attached to the preceding commit as body text, and bullet markers and unbracketed headings are normalised (`* x` becomes `- x`, `## 0.9.0` becomes `## [0.9.0]`), so run with `--dry-run` first on hand-edited files. To rebuild from git history instead, use `ship changelog --regenerate`.

### What the parser recognises

The same parser backs `--reformat`, `--validate`, `show` and the update operation:

| Line | Recognised as |
|------|---------------|
| `## [1.2.3] - January 2, 2025` | Version entry with date. The date is optional |
| `## [1.2.3] - January 2, 2025 [YANKED]` | Version entry, `[YANKED]` suffix preserved |
| `## 1.2.3 - January 2, 2025` | Version entry with an unbracketed version |
| `## [1.2.3](url) (January 2, 2025)`, `## [1.2.3] -- January 2, 2025` | Version entry; the link target is kept and `--` or an en/em dash also works as the separator |
| `## [v0.8]` | Non-semver heading, kept as a label with a warning |
| `## [Unreleased]` | Entry without a version (case-insensitive) |
| `### Section Name` | Section inside an entry |
| `- description`, `- **scope**: description` | Commit. Bullets may use `-`, `*` or `+`, and only count inside a `###` section. A trailing `([abc1234](url))` or an 8-digit `(abc12345)` is read as the hash |
| Any other non-bullet line after a commit | Commit body, indented or not |
| `[1.0.0]: url` | Link-reference footer |

Fenced code blocks are not parsed as headings or commits. Anything before the first `## [` heading is the header. A custom template must emit a recognisable version heading, e.g. `## [version]` or `## version` (as in the example below), otherwise its output cannot be parsed back and later `update`, `reformat`, `validate` and `show` runs will not see the entries.

## Validate

Check a changelog file for structural correctness. Reports issues and exits non-zero if any are found.

Checks performed:

- Versions are sorted newest-first
- No duplicate version entries
- Every tagged version has a corresponding changelog entry (compares with git tags)
- No empty sections (section heading with no items)
- Dates are present and parseable

```bash
# Validate the default CHANGELOG.md
ship changelog --validate

# Validate a specific file
ship changelog --validate --output HISTORY.md
```

Example output:

```
10:36:13 INFO Starting changelog generation directory=. output=CHANGELOG.md dry-run=false commit=false
✓ 3 version entries found
✗ Duplicate version entry: 1.0.0
✗ Empty section "Bug Fixes" in version 1.0.0
✗ Version 1.1.0 is missing from changelog (tag exists)

3 issue(s) found
Error: 3 issue(s) found
```

With no issues the last line is `No issues found`. Exit code 0 if no issues, 1 if issues found. Useful in CI pipelines.

## Query (show subcommand)

Extract specific entries from the changelog without modifying the file.

```bash
ship changelog show [version | from..to] [flags]
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--latest` | `false` | Show the most recent entry |
| `--format` | `markdown` | Output format: `markdown` or `json` |
| `--output`, `-o` | `CHANGELOG.md` | Changelog file to read (inherited from `changelog`) |
| `--template` | | Template used for markdown output, entries only with no header (inherited from `changelog`) |

### Show a specific version

```bash
# Print the 1.2.0 entry as markdown
ship changelog show 1.2.0

# Print as JSON
ship changelog show 1.2.0 --format json
```

### Show the latest entry

```bash
# Print the most recent version entry
ship changelog show --latest

# As JSON (useful for piping to other tools)
ship changelog show --latest --format json
```

### Show a range of versions

Print all entries between two versions (inclusive):

```bash
# Show entries from 1.0.0 to 1.3.0
ship changelog show 1.0.0..1.3.0

# As JSON
ship changelog show 1.0.0..1.3.0 --format json
```

A range needs both versions to exist in the changelog, and the first must not be newer than the second. Reversed ranges and missing versions are errors.

All show commands read from the path specified by `--output` (default `CHANGELOG.md`).

### JSON shape

A single version or `--latest` prints one object; a range prints an array of them. `sections` is an empty array (`[]`) when an entry has no commits. Characters such as `<` and `&` are not HTML-escaped. `scope`, `hash` and `body` are omitted when empty.

```json
{
  "version": "1.1.0",
  "date": "December 14, 2026",
  "sections": [
    {
      "name": "Bug Fixes",
      "commits": [
        { "description": "Gerald", "hash": "b0343e16" }
      ]
    }
  ]
}
```

## Template System

Ship uses Go's `text/template` for changelog rendering. A default embedded template is used unless overridden.

### Template resolution order

1. `--template` flag (highest priority)
2. `changelog-template` config value in `.ship.yaml`
3. Built-in default template

### Using a custom template

```bash
# Render with a custom template
ship changelog --template path/to/changelog.tmpl

# Reformat existing changelog through a custom template
ship changelog --reformat --template path/to/changelog.tmpl
```

Or set it in `.ship.yaml`:

```yaml
changelog-template: .templates/changelog.tmpl
```

### Template data

Templates receive a `ChangelogData` context with the following structure:

```
.Header       string            — preamble text before entries
.Entries      []TemplateEntry   — version entries (newest first)
  .Version    string            — e.g. "1.2.3"
  .Date       string            — formatted date string
  .Sections   []TemplateSection — grouped commits
    .Name     string            — section name (e.g. "New Features")
    .Commits  []TemplateCommit  — list of commits
      .Description  string      — commit message
      .Scope        string      — scope (e.g. "parser")
      .Hash         string      — full commit hash (when generated from git; reformat/show use whatever hash the file contains, usually 8 characters)
      .ShortHash    string      — first 8 characters of hash
      .Author       string      — commit author
      .Breaking     bool        — true if breaking change
      .Body         string      — commit body text
  .Link       string            — heading link target (e.g. compare URL), if the entry had one
  .Suffix     string            — trailing heading metadata, e.g. "[YANKED]"
  .Notes      string            — verbatim text between the heading and the first section
.Footer       string            — link-reference definitions, appended after the template output
```

### Available template functions

| Function | Signature | Description |
|----------|-----------|-------------|
| `truncate` | `truncate <n> <string>` | Truncate string to n characters |
| `upper` | `upper <string>` | Convert to uppercase |
| `lower` | `lower <string>` | Convert to lowercase |
| `dateFormat` | `dateFormat <format> <date>` | Reformat a date string using Go time format. Accepts dates in the configured `changelog-date-format` and in `January 2, 2006`, `2006-01-02`, `Jan 2, 2006`, `02 Jan 2006` or RFC 3339 form; anything else is returned unchanged |
| `commitURL` | `commitURL <hash>` | Generate a commit URL using `repository-url` config |
| `sorted` | `sorted <sections>` | Sort sections alphabetically by name |
| `join` | `join <slice> <separator>` | Join a string slice with a separator |
| `splitLines` | `splitLines <string>` | Split a string into lines |

### Example custom template

```gotemplate
{{.Header}}{{range .Entries}}## [{{.Version}}] - {{dateFormat "2006-01-02" .Date}}

{{range sorted .Sections}}### {{.Name}}

{{range .Commits}}- {{if .Scope}}**{{.Scope}}**: {{end}}{{truncate 72 .Description}}{{if .Hash}} ({{if commitURL .Hash}}[{{.ShortHash}}]({{commitURL .Hash}}){{else}}{{.ShortHash}}{{end}}){{end}}
{{end}}
{{end}}
{{end}}
```

This example:
- Formats dates as ISO 8601 (YYYY-MM-DD)
- Sorts sections alphabetically
- Truncates long descriptions to 72 characters
- Generates full commit URLs using the configured `repository-url`, and falls back to the plain short hash when it is not set (`commitURL` returns an empty string then)

### Related configuration

| Key | Env Var | Description |
|-----|---------|-------------|
| `changelog-template` | `SHIP_CHANGELOG_TEMPLATE` | Path to custom template file |
| `changelog-date-format` | `SHIP_CHANGELOG_DATE_FORMAT` | Go time format for entry dates |
| `changelog-header` | `SHIP_CHANGELOG_HEADER` | Custom preamble text |
| `repository-url` | `SHIP_REPOSITORY_URL` | Base URL for commit links |

See [Configuration](../configuration.md) for full details.
