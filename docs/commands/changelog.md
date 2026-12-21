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

![ship changelog: creates CHANGELOG.md with an entry per tagged release after a confirmation prompt, then ship changelog --validate reports no issues](/ship/assets/gifs/changelog.gif)

## How It Works

- If no changelog exists, creates one with entries for all reachable tags. This needs at least one tag. With no tags in the repository it stops with `no tags found in repository — create some tags first using 'ship bump'`. If tags exist but none is reachable from `HEAD`, it writes a file containing only the header. For a first release use [`ship release`](release.md), which tags the new version and writes its entry in one step
- If a changelog exists, adds an entry for every reachable tag that is missing from the file, wherever that tag falls in the history, not just the latest tag. It works with a single tag
- Each new entry is inserted at its sorted position (descending semver), after an `## [Unreleased]` entry, so Unreleased stays on top
- Existing content is preserved
- When the file is already up to date, `update` logs `nothing to add: ...` at info level (hidden by `--silent`) and exits 0
- Use `--regenerate` to rebuild from scratch
- Only tags reachable from `HEAD` are used, for create, update and regenerate alike
- Entry dates are the tagger date of an annotated tag and the commit date of a lightweight tag. They use the local time zone (`TZ` is honoured), for historical tags and the upcoming version. When both `vX.Y.Z` and `X.Y.Z` exist, the date comes from the tag reachable from `HEAD`, the same form `bump` prefers
- Text taken from commit messages is neutralised when an entry is generated, so a commit body cannot break the file's structure: commit subjects and bodies are neutralised line by line, outside fenced code blocks. A backslash is added before a heading (`#` followed by a space or end of line), a line made only of `=` or `-` (a setext underline), a line starting with an HTML tag or `<!`, `<?`, `</`, and a line starting with `[` that has no `]` or contains `]:`. These are checked after any `>`, list or number prefix. Every `<!--` is rewritten to `&lt;!--`. Text parsed from an existing changelog is never escaped again
- A stable release (`1.2.0`) is measured from the previous stable tag, so it collects everything since `1.1.0` even when `1.2.0-rc.1` exists. A pre-release is measured from the previous tag of any kind
- Ship's own release commits (`chore: update changelog for vX.Y.Z`, `vX.Y.Z release`, the `changelog --commit` message and the configured `git-commit-message`) are left out of generated sections, so `--regenerate` matches what incremental updates produced. Only commits whose subject matches exactly are skipped, and the first two are recognised only with the `v` prefix (`chore: update changelog for 1.0.0` and `1.0.0 release` are kept)
- Writes are atomic: the file is replaced in one step, never left half written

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

`--reformat` and `--validate` are mutually exclusive, and neither can be combined with `--regenerate`. `--validate` cannot be combined with `--commit`. Each combination is an error. `--regenerate`, `--reformat`, `--validate` and the `show` flags `--latest` and `--format` are mode flags only: they are not configuration keys and are not read from `.ship.yaml` or `SHIP_` environment variables (see [CLI-only options](../configuration.md#cli-only-options)).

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

Reformat is idempotent: running it twice gives the same file. Reformat only changes formatting. Version entries, dates, sections, commit descriptions, scopes, hashes and bodies are preserved, along with the file header, a UTF-8 BOM and CRLF line endings. A file with no header stays without one, and the version text of each heading is kept as written (`## [v1.2]` stays `v1.2`). HTML comments (`<!-- ... -->`) are never parsed. A comment inside an entry is kept in place, indented under the preceding item. A comment block at the very end of the file, after a blank line (for example `<!-- generated by git-cliff -->`), is kept verbatim at the end of the file, and new entries from an update are inserted above it. An unclosed code fence is closed on reformat. A `[YANKED]` suffix on a version heading is kept.

Before writing, reformat re-parses its own output and compares it with what it read: versions, dates, links, suffixes, sections (by name and commit count), the order of commits within each section, commit descriptions, and hashes must all match. It refuses to write, and reports an error, if anything would be lost, for example a custom template that drops sections, commits or dates, or one that rewrites a date into another format. The date text is compared as written, so a reformat template must not reformat dates. Lines the parser does not recognise are attached to the preceding commit as body text, and bullet markers and unbracketed headings are normalised (`* x` becomes `- x`, `## 0.9.0` becomes `## [0.9.0]`, `**scope:**` becomes `**scope**:`, and a link text longer than 8 characters is shortened), so run with `--dry-run` first on hand-edited files. A bare hash stays bare: if `repository-url` is set and the file has bare hashes, reformat stops with `commit link ... was "", output has "<url>/commit/<hash>"`; unset `repository-url` for that run. Reformat also refuses when it would move or merge content. The errors are `reformat would move content: line N (…) is inside the raw HTML block opened at line M` (a `<!--` comment or `<details>` that contains a bullet, a `###` heading or an entry heading), `… follows a list item as a separate block and would be nested into that item` (an ordered list or a `-<tab>` bullet after an item), `… is a link reference inside <entry> and would be moved to the end of the file`, `… follows the link-reference footer and would be attached to the previous item`, and `reformat would merge sections: "X" appears more than once in <entry>`. The fields compared also include scopes, commit links, the footer, notes and body lines, and a template that drops a date, a section or an entry is refused. To rebuild from git history instead, use `ship changelog --regenerate`.

### What the parser recognises

The same parser backs `--reformat`, `--validate`, `show` and the update operation:

| Line | Recognised as |
|------|---------------|
| `## [1.2.3] - January 2, 2025` | Version entry with date. The date is optional |
| `## [1.2.3] - January 2, 2025 [YANKED]` | Version entry, `[YANKED]` suffix preserved |
| `## 1.2.3 - January 2, 2025` | Version entry with an unbracketed version |
| `## [1.2.3](url) (January 2, 2025)`, `## [1.2.3] -- January 2, 2025` | Version entry; the link target is kept and `--` or an en/em dash also works as the separator |
| `## [1.2.3]` at `#` or `###` level | Version entry. Headings at `h1` (conventional-changelog) and `h3` (standard-version) level are recognised as well as `h2` |
| `1.2.3 (2025-01-02)` followed by a `---` or `===` underline | Setext-style version heading |
| `## [1.2.3]` with `[1.2.3]: url` defined below | Reference-style link; the definition is kept by reformat and update. `show` resolves it: markdown output keeps the `[x][]` heading and appends the matching `[x]: url` definition, and JSON `link` holds the URL |
| `## [v0.8]` | Non-semver heading, kept as a label with a warning |
| `## [Unreleased]` | Entry without a version (`Unreleased` or `[unreleased]`; a bare lowercase `unreleased` is not an entry) |
| `### Section Name` | Section inside an entry |
| `- description`, `- **scope**: description`, `- **scope:** description` | Commit. Bullets may use `-`, `*` or `+`, and only count inside a `###` section. Both the `**scope**:` and `**scope:**` styles are read |
| `([abc1234](url))` at the end of a commit | Linked hash: 7 to 40 lowercase hex characters. When the link points at `/commit/<full-hash>`, the full hash is taken from the URL and the link is preserved |
| `(abc12345)` at the end of a commit | Bare hash, read only when it is exactly 8 lowercase hex characters. Anything else stays part of the description |
| Any other non-bullet line after a commit | Commit body, indented or not |
| `[1.0.0]: url` | Link-reference footer |

A heading such as `## 1.0 Something`, `## 1.2.3: foo`, `## [Guidelines]` or `## 2025 Plans` is not an entry; `## 1.0 - Something` is. A setext underline is rewritten as `#` (`===`) or `##` (`---`). Fenced code blocks and HTML comments are not parsed as headings or commits, and an unclosed fence runs to the end of the file instead of breaking parsing. The header is everything before the first version heading, including unbracketed ones such as `## 1.2.3`. Reformat keeps the header exactly as written, including any blank lines before the first entry. A file with no header stays headerless when reformatted; only a newly created file gets the default (or `changelog-header`) preamble. A custom template must emit a recognisable version heading, e.g. `## [version]` or `## version` (as in the example below), otherwise its output cannot be parsed back and later `update`, `reformat`, `validate` and `show` runs will not see the entries.

## Validate

Check a changelog file for structural correctness. Reports issues and exits non-zero if any are found.

Checks performed:

- Versions are sorted newest-first
- No duplicate version entries
- Every tag reachable from `HEAD` has a corresponding changelog entry (tags on unmerged branches are not checked, matching what generation uses)
- No empty sections (section heading with no items)
- Dates are present and parseable

`--validate` reads only the changelog file and git tags; it does not take a config key.

```bash
# Validate the default CHANGELOG.md
ship changelog --validate

# Validate a specific file
ship changelog --validate --output HISTORY.md
```

Example output:

```
10:36:13 INFO Validating changelog directory=/path/to/repo output=CHANGELOG.md dry-run=false commit=false
✓ 3 version entries found
✗ Duplicate version entry: 1.0.0
✗ Empty section "Bug Fixes" in version 1.0.0
✗ Version 1.1.0 is missing from changelog (tag exists)

3 issue(s) found
Error: 3 issue(s) found
```

With no issues the last line is `No issues found`. Exit code 0 if no issues, 1 if issues found. Useful in CI pipelines.

## Query (show subcommand)

![ship changelog show: the latest entry printed as markdown, then the 1.0.0 to 1.1.0 range printed as JSON](/ship/assets/gifs/changelog-show.gif)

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

A range needs both versions to exist in the changelog, and the first must not be newer than the second. Reversed ranges and missing versions are errors. Entries print newest-first by version whatever order the file keeps (`Unreleased` first, non-version labels last in file order), so `1.0.0..1.3.0` prints 1.3.0 first. Markdown sections come out in the canonical order too.

All show commands read from the path specified by `--output` (default `CHANGELOG.md`).

### JSON shape

A single version or `--latest` prints one object; a range prints an array of them. `sections` is an empty array (`[]`) when an entry has no `###` section. Characters such as `<` and `&` are not HTML-escaped. The output ends with a newline. `scope`, `hash` and `body` are omitted when empty, and so are an entry's `notes`, `items`, `link` and `suffix`. `items` lists bullets that sit directly under the heading with no `###` section; the same text also stays in `notes`. Sections come out in the canonical section order, then the rest alphabetically, not in file order. An empty section is kept with `"commits": []`.

```json
{
  "version": "1.1.0",
  "date": "December 14, 2026",
  "link": "https://github.com/myerscode/ship/compare/v1.0.0...v1.1.0",
  "suffix": "[YANKED]",
  "notes": "Text between the heading and the first section.",
  "items": [{ "description": "Bullet directly under the heading" }],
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
      .Link         string      — commit link target kept from a parsed changelog; empty for generated commits
  .Hashes     string            — heading marker: "##" unless the entry was parsed at another level (#, ###)
  .Link       string            — heading link target (e.g. compare URL), if the entry had one
  .Ref        string            — reference-style heading suffix ("[]" or "[v1]"), when the entry had one
  .Suffix     string            — trailing heading metadata, e.g. "[YANKED]"
  .Notes      string            — verbatim text between the heading and the first section
.Footer       string            — link-reference definitions. appended after the template output. A custom template may also place it itself with `.Footer`, on lines of its own; otherwise it is appended again
```

A custom template that hard-codes `##` changes the heading level of `#` and `###` entries. Reformat verification does not compare heading levels (it compares the items listed under [Reformat](#reformat)), so it passes.

### Available template functions

| Function | Signature | Description |
|----------|-----------|-------------|
| `truncate` | `truncate <n> <string>` | Truncate string to n characters |
| `upper` | `upper <string>` | Convert to uppercase |
| `lower` | `lower <string>` | Convert to lowercase |
| `dateFormat` | `dateFormat <format> <date>` | Reformat a date string using Go time format. Accepts dates in the configured `changelog-date-format` and in `January 2, 2006`, `2006-01-02`, `Jan 2, 2006`, `2 January 2006`, `02 Jan 2006`, `02/01/2006` or RFC 3339 form; anything else is returned unchanged |
| `commitURL` | `commitURL <hash>` | Generate a commit URL using `repository-url` config |
| `sorted` | `sorted <sections>` | Sort sections alphabetically by name |
| `join` | `join <slice> <separator>` | Join a string slice with a separator |
| `splitLines` | `splitLines <string>` | Split a string into lines |

### Example custom template

```gotemplate
{{.Header}}{{range .Entries}}## [{{.Version}}] - {{.Date}}

{{range sorted .Sections}}### {{.Name}}

{{range .Commits}}- {{if .Scope}}**{{.Scope}}**: {{end}}{{truncate 72 .Description}}{{if .Hash}} ({{if commitURL .Hash}}[{{.ShortHash}}]({{commitURL .Hash}}){{else}}{{.ShortHash}}{{end}}){{end}}
{{end}}
{{end}}
{{end}}
```

This example:
- Keeps the date text as written. Do not apply `dateFormat` to `.Date` in a template you use with `--reformat`, because reformat refuses to change dates; use `changelog-date-format` to choose the format of newly generated dates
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
