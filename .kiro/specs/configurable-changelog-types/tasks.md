# Implementation Plan: Configurable Changelog Types

## Overview

Implement a `TypeResolver` component that centralises conventional commit type-to-changelog category resolution, replacing hardcoded mappings in both the changelog generator and check command. The resolver merges defaults, config file overrides, and CLI options with clear precedence. Users configure it via `changelog-types` and `exclude-types` keys in `.ship.yaml`.

## Tasks

- [x] 1. Implement TypeResolver component
  - [x] 1.1 Create `internal/support/config/types.go` with `Category` constants, `TypeMapping` type, and `TypeResolver` struct
    - Define `Category` type and constants (Added, Changed, Deprecated, Removed, Fixed, Security)
    - Define `TypeMapping` as `map[string]Category`
    - Implement `TypeResolver` struct with `defaults`, `configTypes`, `cliTypes`, `excludeTypes` fields
    - Implement `NewTypeResolver()` returning resolver with built-in default mapping (feat→Added, fix→Fixed, perf→Changed, refactor→Changed, security→Security)
    - Implement `WithConfigTypes`, `WithCLITypes`, `WithExcludeTypes` builder methods
    - Implement `Resolve()` applying precedence: defaults < config < CLI, then exclusions last
    - Implement `AllowedTypes()` returning sorted slice of type strings from resolved mapping
    - _Requirements: 1.1, 2.1, 2.3, 2.4, 3.1, 3.2, 4.1, 4.2, 4.3_

  - [x] 1.2 Write property tests for TypeResolver merge semantics
    - **Property 1: Merge semantics preserve defaults and apply overrides**
    - **Validates: Requirements 2.1, 2.3**

  - [x] 1.3 Write property tests for TypeResolver precedence order
    - **Property 2: Precedence order is CLI > config > default**
    - **Validates: Requirements 4.1, 4.2, 4.3**

  - [x] 1.4 Write property tests for TypeResolver exclusion behaviour
    - **Property 3: Exclusion removes types from resolved mapping**
    - **Validates: Requirements 3.1, 3.2**

- [x] 2. Implement `GetTypeResolverFromConfig` helper
  - [x] 2.1 Add `GetTypeResolverFromConfig()` function to `internal/support/config/types.go`
    - Build a `TypeResolver` from current viper state (`changelog-types` and `exclude-types` keys)
    - Return the configured resolver ready for use by commands
    - _Requirements: 6.1, 6.2_

  - [x] 2.2 Write unit tests for `GetTypeResolverFromConfig`
    - Test with empty config (returns defaults)
    - Test with changelog-types set
    - Test with exclude-types set
    - Test with both set
    - _Requirements: 6.1, 6.2_

- [x] 3. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 4. Update changelog generator to use TypeMapping
  - [x] 4.1 Add `Custom` field to `ChangelogEntry` struct and update `categoriseCommits` signature
    - Add `Custom map[string][]git.ConventionalCommit` field to `ChangelogEntry`
    - Change `categoriseCommits` to accept a `config.TypeMapping` parameter
    - Implement categorisation using the mapping: breaking→Changed, mapped types→their category, unmapped types→skipped
    - Route non-standard category names to the `Custom` map
    - _Requirements: 1.2, 1.3, 2.2, 3.3_

  - [x] 4.2 Update `Generator` struct to store and use `TypeMapping`
    - Add `mapping config.TypeMapping` field to `Generator`
    - Update `NewGenerator` to accept `mapping config.TypeMapping` parameter
    - Update `generateEntryForTag` and `GenerateForUpcomingVersion` to pass mapping to `categoriseCommits`
    - _Requirements: 6.1, 6.2_

  - [x] 4.3 Update `FormatMarkdown` and `formatEntry` to render custom categories
    - Update `formatEntry` to iterate over `Custom` map and render each custom category as a `### CategoryName` section
    - Update `hasCommits` to check `Custom` map
    - _Requirements: 2.2_

  - [x] 4.4 Write property test for breaking changes always mapping to Changed
    - **Property 4: Breaking changes always map to Changed**
    - **Validates: Requirements 1.3**

  - [x] 4.5 Write property test for categorisation matching the resolved mapping
    - **Property 5: Categorisation matches the resolved mapping**
    - **Validates: Requirements 1.2, 2.2, 3.3**

- [x] 5. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 6. Update check command to use TypeResolver with three-way classification
  - [x] 6.1 Refactor `cmd/check.go` to use `TypeResolver` instead of `getCommitTypes()`
    - Remove `defaultCommitTypes` variable and `getCommitTypes()` function
    - Build resolver via `config.GetTypeResolverFromConfig()`
    - Classify commits into three categories: wanted (type in mapping), ignored (valid conventional commit but type not in mapping), violations (not conventional commit format)
    - _Requirements: 5.1, 5.2, 5.3, 5.4_

  - [x] 6.2 Update check command output to display three-way summary
    - Show wanted commits count, ignored commits count, and violations count
    - Display violations with hash and message (existing style)
    - Display ignored commits with their type and reason
    - _Requirements: 5.5_

  - [x] 6.3 Write property test for three-way commit classification
    - **Property 6: Three-way commit classification**
    - **Validates: Requirements 5.2, 5.3, 5.4**

- [x] 7. Wire TypeResolver into changelog and release commands
  - [x] 7.1 Update `internal/services/changelog.go` to pass `TypeMapping` to `Generator`
    - Update `NewChangelogService` to accept and forward `config.TypeMapping`
    - _Requirements: 6.1, 6.2_

  - [x] 7.2 Update `cmd/changelog.go` to build resolver and pass mapping to service
    - Build resolver via `config.GetTypeResolverFromConfig()`
    - Pass resolved mapping when creating `ChangelogService`
    - _Requirements: 6.1, 6.2_

  - [x] 7.3 Update `cmd/release.go` to build resolver and pass mapping to service
    - Build resolver via `config.GetTypeResolverFromConfig()`
    - Pass resolved mapping when creating `ChangelogService`
    - _Requirements: 6.1, 6.2_

- [x] 8. Update config templates with new keys
  - [x] 8.1 Add `changelog-types` and `exclude-types` examples to config templates
    - Update `internal/support/config/templates/full.yaml` with documented `changelog-types` and `exclude-types` sections
    - _Requirements: 2.1, 3.1_

- [x] 9. Final checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional and can be skipped for faster MVP
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties from the design document
- Unit tests validate specific examples and edge cases
- The `gopter` library or `testing/quick` from stdlib should be used for property-based tests as specified in the design
- The `TypeResolver` is the foundational component — all subsequent tasks depend on it

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1"] },
    { "id": 1, "tasks": ["1.2", "1.3", "1.4", "2.1"] },
    { "id": 2, "tasks": ["2.2", "4.1"] },
    { "id": 3, "tasks": ["4.2", "4.3", "4.4", "4.5"] },
    { "id": 4, "tasks": ["6.1", "7.1"] },
    { "id": 5, "tasks": ["6.2", "6.3", "7.2", "7.3"] },
    { "id": 6, "tasks": ["8.1"] }
  ]
}
```
