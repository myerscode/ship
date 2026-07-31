# Changelog Parser & Template System — Requirements

## Overview

Ship currently generates changelogs by writing markdown from structured data, but cannot read existing changelogs back into that structure. A parser would close this loop, enabling reformatting, validation, version extraction, and smarter updates. Paired with a template system, users gain full control over their changelog format.

## Goals

1. Parse existing Keep a Changelog formatted markdown into structured data
2. Replace fragile string-based changelog updates with parse → modify → render
3. Allow users to customise changelog output via Go templates
4. Provide utility subcommands for querying and validating changelogs

---

## Functional Requirements

### FR-1: Changelog Parser

| ID | Requirement |
|----|-------------|
| FR-1.1 | Parse a changelog file into a structured representation (`Changelog` with `Header` + `[]ChangelogEntry`) |
| FR-1.2 | Recognise version headings in the format `## [x.y.z] - <date>` and `## [x.y.z]` (dateless) |
| FR-1.3 | Recognise section headings in the format `### <Section Name>` |
| FR-1.4 | Parse list items under sections as individual entries (commit descriptions) |
| FR-1.5 | Preserve the header preamble (text before the first `## [...]` heading) |
| FR-1.6 | Handle changelogs with no entries (header only) |
| FR-1.7 | Handle changelogs with an `## [Unreleased]` section |
| FR-1.8 | Return a meaningful error if the file is not valid markdown or has no recognisable structure |
| FR-1.9 | Round-trip property: `Parse(FormatMarkdown(entries))` produces equivalent entries to the input |

### FR-2: Template System

| ID | Requirement |
|----|-------------|
| FR-2.1 | Ship with a default embedded template that produces identical output to the current `FormatMarkdown` |
| FR-2.2 | Allow a custom template file path via `--template` flag on the changelog command |
| FR-2.3 | Allow a custom template file path via `changelog-template` in `.ship.yaml` |
| FR-2.4 | Template receives the full `ChangelogData` context (header, entries with version/date/sections/commits) |
| FR-2.5 | Provide template functions: `truncate`, `upper`, `lower`, `dateFormat`, `commitURL`, `sorted` |
| FR-2.6 | `commitURL` function requires a `repository-url` config value; omit link if not configured |
| FR-2.7 | `dateFormat` accepts a Go time format string and reformats the entry date |
| FR-2.8 | Template errors (syntax, missing fields) produce clear error messages with line numbers where possible |
| FR-2.9 | Precedence: `--template` flag > `changelog-template` config > built-in default |

### FR-3: Reformat Command

| ID | Requirement |
|----|-------------|
| FR-3.1 | `ship changelog --reformat` parses the existing changelog and re-renders it through the active template |
| FR-3.2 | Reformat preserves all version entries and their content (no data loss) |
| FR-3.3 | Reformat respects `--dry-run` (show output without writing) |
| FR-3.4 | Reformat respects `--output` for the target file path |
| FR-3.5 | Reformat prompts for confirmation before overwriting (respects `--auto-approve`) |

### FR-4: Validate Command

| ID | Requirement |
|----|-------------|
| FR-4.1 | `ship changelog --validate` checks structural correctness of the changelog file |
| FR-4.2 | Validate checks: versions are sorted newest-first |
| FR-4.3 | Validate checks: no duplicate version entries |
| FR-4.4 | Validate checks: every tagged version has a corresponding changelog entry (compares with git tags) |
| FR-4.5 | Validate checks: no empty sections (section heading with no items) |
| FR-4.6 | Validate checks: dates are present and parseable |
| FR-4.7 | Validate outputs a summary of issues found; exits non-zero if any issues |
| FR-4.8 | Validate respects `--output` for which file to check |

### FR-5: Show / Query Commands

| ID | Requirement |
|----|-------------|
| FR-5.1 | `ship changelog --show <version>` prints the entry for a specific version |
| FR-5.2 | `ship changelog --latest` prints the most recent version entry |
| FR-5.3 | `ship changelog --diff <from>..<to>` prints entries between two versions (inclusive) |
| FR-5.4 | `--format markdown` (default) outputs as rendered markdown |
| FR-5.5 | `--format json` outputs the parsed entry/entries as JSON |
| FR-5.6 | Show/query commands read from `--output` path (default `CHANGELOG.md`) |

### FR-6: Smarter Updates

| ID | Requirement |
|----|-------------|
| FR-6.1 | The existing `updateExistingChangelog` logic is replaced with: parse → prepend entry → render |
| FR-6.2 | Duplicate version detection uses parsed data (not string search) |
| FR-6.3 | The rendered output uses the active template (default or custom) |
| FR-6.4 | Existing changelog entries are preserved exactly (parsed and re-rendered) |

### FR-7: Configuration

| ID | Requirement |
|----|-------------|
| FR-7.1 | `changelog-template` config key: path to a custom Go template file |
| FR-7.2 | `changelog-date-format` config key: Go time format string for entry dates (default: `"January 2, 2006"`) |
| FR-7.3 | `changelog-header` config key: custom preamble text to use instead of the default Keep a Changelog header |
| FR-7.4 | `repository-url` config key: base URL for commit links in templates (e.g., `https://github.com/user/repo`) |
| FR-7.5 | All config options available as env vars with `SHIP_` prefix |
| FR-7.6 | All config options available as CLI flags where applicable |

---

## Non-Functional Requirements

| ID | Requirement |
|----|-------------|
| NFR-1 | Parser handles changelogs up to 10MB without excessive memory usage |
| NFR-2 | Parser is tolerant of minor formatting variations (extra whitespace, missing blank lines between sections) |
| NFR-3 | Template rendering errors never produce a partially-written file (write to temp, then rename) |
| NFR-4 | All new functionality has test coverage (unit tests for parser, property tests for round-trip) |
| NFR-5 | No new external dependencies — use Go stdlib `text/template` and existing packages |
| NFR-6 | Feature is backward-compatible: existing users see no change without opting in to new flags |

---

## Out of Scope

- HTML output format (markdown and JSON only)
- GUI/TUI for browsing changelog entries
- Automatic PR number / JIRA ticket extraction from commit messages (could be added later via template functions)
- Changelog merge tool for resolving git conflicts (future consideration)
