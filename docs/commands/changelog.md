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
- If a changelog exists, adds an entry for the latest tag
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

The mapping is fully customisable via `changelog-types` and `exclude-types` in `.ship.yaml`. See [Configuration](../configuration.md) for details.

## Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--output` | `-o` | `CHANGELOG.md` | Output file path |
| `--regenerate` | | `false` | Regenerate entire changelog |
| `--commit` | | `false` | Auto-commit changelog to git |
| `--template` | | `""` | Path to custom Go template file |
| `--reformat` | | `false` | Reformat changelog through active template |
| `--validate` | | `false` | Validate structural correctness |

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

All version entries and their content are preserved — reformat only changes formatting, never data.

> **Note:** The data-loss check verifies that the same number of version entries exist before and after reformatting. It does not compare individual commit content. If you suspect data corruption, use `ship changelog --regenerate` to rebuild the changelog from git history (the source of truth).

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
✓ 12 version entries found
✗ Version 1.3.0 is missing from changelog (tag exists)
✗ Empty section "Bug Fixes" in version 2.0.0
✗ Versions not sorted: 1.1.0 appears before 1.2.0
✓ No duplicate versions

3 issues found
```

Exit code 0 if no issues, 1 if issues found. Useful in CI pipelines.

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

All show commands read from the path specified by `--output` (default `CHANGELOG.md`).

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
      .Hash         string      — full commit hash
      .ShortHash    string      — first 8 characters of hash
      .Author       string      — commit author
      .Breaking     bool        — true if breaking change
      .Body         string      — commit body text
```

### Available template functions

| Function | Signature | Description |
|----------|-----------|-------------|
| `truncate` | `truncate <n> <string>` | Truncate string to n characters |
| `upper` | `upper <string>` | Convert to uppercase |
| `lower` | `lower <string>` | Convert to lowercase |
| `dateFormat` | `dateFormat <format> <date>` | Reformat a date string using Go time format |
| `commitURL` | `commitURL <hash>` | Generate a commit URL using `repository-url` config |
| `sorted` | `sorted <sections>` | Sort sections alphabetically by name |
| `join` | `join <slice> <separator>` | Join a string slice with a separator |
| `splitLines` | `splitLines <string>` | Split a string into lines |

### Example custom template

```gotemplate
{{.Header}}{{range .Entries}}## [{{.Version}}] - {{dateFormat "2006-01-02" .Date}}

{{range sorted .Sections}}### {{.Name}}

{{range .Commits}}- {{if .Scope}}**{{.Scope}}**: {{end}}{{truncate 72 .Description}}{{if .Hash}} ([{{.ShortHash}}]({{commitURL .Hash}})){{end}}
{{end}}
{{end}}
{{end}}
```

This example:
- Formats dates as ISO 8601 (YYYY-MM-DD)
- Sorts sections alphabetically
- Truncates long descriptions to 72 characters
- Generates full commit URLs using the configured `repository-url`

### Related configuration

| Key | Env Var | Description |
|-----|---------|-------------|
| `changelog-template` | `SHIP_CHANGELOG_TEMPLATE` | Path to custom template file |
| `changelog-date-format` | `SHIP_CHANGELOG_DATE_FORMAT` | Go time format for entry dates |
| `changelog-header` | `SHIP_CHANGELOG_HEADER` | Custom preamble text |
| `repository-url` | `SHIP_REPOSITORY_URL` | Base URL for commit links |

See [Configuration](../configuration.md) for full details.
