# Changelog Parser & Template System — Tasks

## Phase 1: Parser

- [x] 1.1 Define `Changelog` struct in `internal/changelog/parser.go`
  - Add `Header string` and `Entries []ChangelogEntry` fields
  - _Requirements: FR-1.1_

- [x] 1.2 Implement `Parse(content string) (*Changelog, error)`
  - Line-by-line scanner with state machine
  - Recognise `## [version] - date` headings
  - Recognise `### Section` headings
  - Parse `- item` lines with scope/hash extraction
  - Handle continuation lines (body text)
  - Preserve header preamble
  - _Requirements: FR-1.1, FR-1.2, FR-1.3, FR-1.4, FR-1.5, FR-1.6, FR-1.7_

- [x] 1.3 Add error handling for unparseable input
  - Return error for empty content or binary data
  - Log warnings for skipped malformed entries
  - _Requirements: FR-1.8_

- [x] 1.4 Write parser unit tests
  - Table-driven tests with realistic changelog snippets
  - Edge cases: empty file, header only, dateless entries, `[Unreleased]` section
  - Test scope extraction, hash extraction, body continuation
  - _Requirements: FR-1.1 through FR-1.8_

- [x] 1.5 Write round-trip property test
  - Generate entries → FormatMarkdown → Parse → compare
  - Verify parsed entries match original (modulo header text)
  - _Requirements: FR-1.9_

## Phase 2: Template Engine

- [x] 2.1 Create default template in `internal/changelog/templates/default.tmpl`
  - Embed via `//go:embed`
  - Must produce identical output to current `FormatMarkdown`
  - _Requirements: FR-2.1_

- [x] 2.2 Define `ChangelogData`, `TemplateEntry`, `TemplateSection`, `TemplateCommit` types
  - In `internal/changelog/template.go`
  - Provide conversion from `[]ChangelogEntry` to `ChangelogData`
  - _Requirements: FR-2.4_

- [x] 2.3 Implement template function map
  - `truncate`, `upper`, `lower`, `dateFormat`, `commitURL`, `sorted`, `join`
  - `commitURL` reads `repository-url` from config
  - _Requirements: FR-2.5, FR-2.6, FR-2.7_

- [x] 2.4 Implement `LoadTemplate(path string)` and `DefaultTemplate()`
  - Load from file path or fall back to embedded default
  - Apply function map
  - Return clear errors for template syntax issues
  - _Requirements: FR-2.2, FR-2.8, FR-2.9_

- [x] 2.5 Implement `Render(tmpl *template.Template, data ChangelogData) (string, error)`
  - Render to buffer, return string
  - Never write to disk directly
  - _Requirements: FR-2.4_

- [x] 2.6 Replace `FormatMarkdown` internals with template call
  - `FormatMarkdown` becomes a wrapper that uses `DefaultTemplate()` + `Render()`
  - Existing tests must still pass with identical output
  - _Requirements: FR-2.1, NFR-6_

- [x] 2.7 Add `--template` flag to changelog command
  - Bind to viper as `changelog-template`
  - Pass loaded template to changelog service
  - _Requirements: FR-2.2, FR-2.3, FR-2.9_

- [x] 2.8 Write template engine tests
  - Test default template produces identical output to old FormatMarkdown
  - Test custom template with all template functions
  - Test template error handling (bad syntax, missing fields)
  - _Requirements: FR-2.1 through FR-2.8_

## Phase 3: Smarter Updates

- [x] 3.1 Replace `insertEntryIntoChangelog` with parse-based approach
  - Parse existing file → prepend new entry → render via template
  - _Requirements: FR-6.1, FR-6.3, FR-6.4_

- [x] 3.2 Implement duplicate detection via parsed data
  - After parsing, check if version already exists in entries list
  - Remove old string-search approach
  - _Requirements: FR-6.2_

- [x] 3.3 Update existing update tests to verify new behavior
  - Same inputs/outputs as before (backward-compatible)
  - Add test for custom template rendering during update
  - _Requirements: FR-6.1 through FR-6.4_

## Phase 4: Reformat

- [x] 4.1 Implement reformat logic in changelog service
  - Parse existing file → re-render through active template
  - Verify no data loss (entry count preserved)
  - _Requirements: FR-3.1, FR-3.2_

- [x] 4.2 Add `--reformat` flag to changelog command
  - Mutually exclusive with generate/update behavior
  - Respects `--dry-run`, `--output`, `--auto-approve`
  - _Requirements: FR-3.1, FR-3.3, FR-3.4, FR-3.5_

- [x] 4.3 Write reformat tests
  - Test reformatting produces valid output
  - Test dry-run shows output without writing
  - Test with custom template

## Phase 5: Validate

- [x] 5.1 Implement validation logic in `internal/changelog/validate.go`
  - Check sort order (newest first)
  - Check for duplicate versions
  - Check for empty sections
  - Check dates are present and parseable
  - _Requirements: FR-4.2, FR-4.3, FR-4.5, FR-4.6_

- [x] 5.2 Implement tag cross-reference check
  - Compare parsed versions against git tags
  - Report versions with tags but no changelog entry
  - _Requirements: FR-4.4_

- [x] 5.3 Add `--validate` flag to changelog command
  - Output summary of issues
  - Exit non-zero if issues found
  - Respects `--output` for file path
  - _Requirements: FR-4.1, FR-4.7, FR-4.8_

- [x] 5.4 Write validation tests
  - Test each validation rule individually
  - Test combined output format
  - Test with clean changelog (no issues)

## Phase 6: Show / Query

- [x] 6.1 Implement version lookup in changelog service
  - Parse file, find entry by version string
  - Find latest entry (first in list)
  - Find range of entries between two versions
  - _Requirements: FR-5.1, FR-5.2, FR-5.3_

- [x] 6.2 Implement JSON output formatter
  - Marshal `ChangelogEntry` (or slice) to JSON
  - _Requirements: FR-5.5_

- [x] 6.3 Add `--show`, `--latest`, `--diff`, `--format` flags
  - Mutually exclusive with other modes
  - `--format` only applies to these query modes
  - _Requirements: FR-5.1 through FR-5.6_

- [x] 6.4 Write show/query tests
  - Test version lookup (found, not found)
  - Test latest extraction
  - Test diff range (inclusive)
  - Test JSON output format
  - Test markdown output format

## Phase 7: Configuration & Documentation

- [x] 7.1 Add new config keys to viper setup
  - `changelog-template`, `changelog-date-format`, `changelog-header`, `repository-url`
  - Set defaults, bind env vars
  - _Requirements: FR-7.1 through FR-7.6_

- [x] 7.2 Update `cmd/env.go` options list
  - Add new config keys to the env display table
  - _Requirements: FR-7.5_

- [x] 7.3 Update config templates
  - Add commented examples in `templates/full.yaml`
  - _Requirements: FR-7.1 through FR-7.4_

- [x] 7.4 Update `docs/commands/changelog.md`
  - Document all new flags
  - Add examples for reformat, validate, show, latest, diff
  - Document template syntax and available functions

- [x] 7.5 Update `docs/configuration.md`
  - Document new config keys with examples

- [x] 7.6 Update `README.md`
  - Add mention of template support and query features in changelog section
