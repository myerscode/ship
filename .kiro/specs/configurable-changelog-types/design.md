# Design Document: Configurable Changelog Types

## Overview

This feature introduces a `TypeResolver` component that centralises the resolution of conventional commit type-to-changelog category mappings. Currently, the changelog generator (`categoriseCommits`) and the check command (`defaultCommitTypes`) each maintain their own hardcoded type lists. This design unifies them behind a single resolver that merges defaults, config file overrides, and CLI options with a clear precedence order.

The resolver produces a `TypeMapping` — a map from commit type strings to Keep a Changelog category names — consumed by both the changelog generator and the check command. Users configure it via `changelog-types` and `exclude-types` keys in `.ship.yaml`.

## Architecture

```mermaid
graph TD
    A[".ship.yaml"] -->|changelog-types, exclude-types| B[TypeResolver]
    C[CLI Flags] -->|--changelog-type, --exclude-type| B
    D[Default Mapping] --> B
    B -->|Resolved TypeMapping| E[Changelog Generator]
    B -->|Resolved TypeMapping| F[Check Command]
    E --> G[ChangelogEntry with categories]
    F --> H[Commit validation report]
```

**Precedence order (lowest to highest):**
1. Default mapping (built-in)
2. Config file (`changelog-types` / `exclude-types` in `.ship.yaml`)
3. CLI flags (`--changelog-type` / `--exclude-type`)

Exclusions are applied last — after all merges — so a type present in both `changelog-types` and `exclude-types` is excluded.

## Components and Interfaces

### TypeResolver (`internal/support/config/types.go`)

```go
package config

// Category represents a Keep a Changelog section name.
type Category string

const (
    CategoryAdded      Category = "Added"
    CategoryChanged    Category = "Changed"
    CategoryDeprecated Category = "Deprecated"
    CategoryRemoved    Category = "Removed"
    CategoryFixed      Category = "Fixed"
    CategorySecurity   Category = "Security"
)

// TypeMapping maps conventional commit type strings to changelog category names.
type TypeMapping map[string]Category

// TypeResolver resolves the final type mapping by merging defaults, config, and CLI.
type TypeResolver struct {
    defaults     TypeMapping
    configTypes  TypeMapping
    cliTypes     TypeMapping
    excludeTypes []string
}

// NewTypeResolver creates a resolver with the built-in default mapping.
func NewTypeResolver() *TypeResolver

// WithConfigTypes applies config file overrides.
func (r *TypeResolver) WithConfigTypes(types map[string]string) *TypeResolver

// WithCLITypes applies CLI flag overrides.
func (r *TypeResolver) WithCLITypes(types map[string]string) *TypeResolver

// WithExcludeTypes sets the list of types to exclude from the resolved mapping.
func (r *TypeResolver) WithExcludeTypes(types []string) *TypeResolver

// Resolve produces the final merged TypeMapping after applying precedence and exclusions.
func (r *TypeResolver) Resolve() TypeMapping

// AllowedTypes returns a sorted slice of all type strings in the resolved mapping.
// Useful for the check command's validation.
func (r *TypeResolver) AllowedTypes() []string
```

**Default mapping:**

| Commit Type | Category |
|---|---|
| `feat` | Added |
| `fix` | Fixed |
| `perf` | Changed |
| `refactor` | Changed |
| `security` | Security |

This matches the current `categoriseCommits` behaviour. Types not in the mapping (e.g., `docs`, `test`, `chore`, `ci`, `build`, `style`) are intentionally excluded from changelog output — they are non-user-facing.

### Updated Changelog Generator (`internal/changelog/generator.go`)

The `categoriseCommits` function gains a `TypeMapping` parameter instead of using hardcoded logic:

```go
// categoriseCommits sorts conventional commits into changelog categories
// using the provided type mapping. Breaking changes always map to Changed.
func categoriseCommits(v *version.Version, commits []git.ConventionalCommit, mapping config.TypeMapping) ChangelogEntry
```

The `Generator` struct stores the resolved mapping:

```go
type Generator struct {
    git     *git.Service
    mapping config.TypeMapping
}

func NewGenerator(gitSvc *git.Service, mapping config.TypeMapping) *Generator
```

The `ChangelogEntry` struct gains a `Custom` field for non-standard categories:

```go
type ChangelogEntry struct {
    Version    *version.Version
    Date       string
    Added      []git.ConventionalCommit
    Changed    []git.ConventionalCommit
    Deprecated []git.ConventionalCommit
    Removed    []git.ConventionalCommit
    Fixed      []git.ConventionalCommit
    Security   []git.ConventionalCommit
    Custom     map[string][]git.ConventionalCommit // custom category sections
}
```

### Updated Check Command (`cmd/check.go`)

The check command replaces `getCommitTypes()` with the TypeResolver:

```go
func runCheck(cmd *cobra.Command, args []string) error {
    resolver := config.NewTypeResolver().
        WithConfigTypes(viper.GetStringMapString("changelog-types")).
        WithExcludeTypes(viper.GetStringSlice("exclude-types"))

    mapping := resolver.Resolve()
    // ...
}
```

Commit classification becomes three-way:
- **Wanted**: type exists in resolved mapping → will appear in changelog
- **Ignored**: valid conventional commit but type not in mapping and not excluded → silently skipped
- **Violation**: does not conform to conventional commit format

### Helper: `GetTypeResolverFromConfig`

A convenience function in `internal/support/config` to build a resolver from the current viper state:

```go
// GetTypeResolverFromConfig builds a TypeResolver from the current viper configuration.
func GetTypeResolverFromConfig() *TypeResolver {
    r := NewTypeResolver()
    if types := viper.GetStringMapString("changelog-types"); len(types) > 0 {
        r.WithConfigTypes(types)
    }
    if excludes := viper.GetStringSlice("exclude-types"); len(excludes) > 0 {
        r.WithExcludeTypes(excludes)
    }
    return r
}
```

## Data Models

### Config File Schema (`.ship.yaml`)

```yaml
# Changelog Type Mapping
# Maps conventional commit types to Keep a Changelog categories.
# Merges with (and overrides) the built-in defaults:
#   feat → Added, fix → Fixed, perf → Changed, refactor → Changed, security → Security
changelog-types:
  docs: "Added"          # override: include docs commits under Added
  improvement: "Changed" # new type: map to Changed

# Exclude Types
# Types listed here are removed from the resolved mapping entirely.
# Commits with these types will not appear in the changelog.
exclude-types:
  - refactor
  - style
```

**Viper keys:**
- `changelog-types` — `map[string]string` (type → category)
- `exclude-types` — `[]string`

### Resolved TypeMapping (runtime)

After resolution with the config above, the mapping would be:

```
feat      → Added
fix       → Fixed
perf      → Changed
security  → Security
docs      → Added
improvement → Changed
```

(`refactor` removed by `exclude-types`)

### Check Command Output Model

```go
type CheckResult struct {
    Wanted     []CheckedCommit // type in resolved mapping
    Ignored    []CheckedCommit // valid conventional commit, type not in mapping
    Violations []CheckedCommit // not a conventional commit
}

type CheckedCommit struct {
    Hash    string
    Message string
    Type    string   // parsed type (empty for violations)
    Reason  string   // explanation for ignored/violation
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system — essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Merge semantics preserve defaults and apply overrides

*For any* default mapping and any config override map, the resolved mapping SHALL contain every default key not overridden (with its default value) and every config key (with the config value).

**Validates: Requirements 2.1, 2.3**

### Property 2: Precedence order is CLI > config > default

*For any* type key that has values defined at multiple levels (default, config, CLI), the resolved mapping SHALL contain the value from the highest-precedence source: CLI over config, config over default.

**Validates: Requirements 4.1, 4.2, 4.3**

### Property 3: Exclusion removes types from resolved mapping

*For any* set of excluded type strings, those types SHALL be absent from the resolved mapping regardless of whether they originated from the default mapping or from config overrides.

**Validates: Requirements 3.1, 3.2**

### Property 4: Breaking changes always map to Changed

*For any* conventional commit with `Breaking=true` and any arbitrary type string, the `categoriseCommits` function SHALL place that commit in the `Changed` category.

**Validates: Requirements 1.3**

### Property 5: Categorisation matches the resolved mapping

*For any* resolved TypeMapping and any set of conventional commits, each non-breaking commit whose type exists in the mapping SHALL appear in the category specified by the mapping, commits whose type is absent from the mapping SHALL appear in no category, and commits mapped to a custom (non-standard) category SHALL appear in the `Custom` map under that category name.

**Validates: Requirements 1.2, 2.2, 3.3**

### Property 6: Three-way commit classification

*For any* resolved TypeMapping and any commit message string: if the message does not conform to conventional commit format it SHALL be classified as a violation; if it conforms and its type is in the mapping it SHALL be classified as wanted; if it conforms and its type is not in the mapping it SHALL be classified as ignored.

**Validates: Requirements 5.2, 5.3, 5.4**

## Error Handling

| Scenario | Behaviour |
|---|---|
| Invalid category string in config (empty string) | Log a warning, skip that entry, use default for that type if one exists |
| Invalid type string in config (empty string) | Log a warning, skip that entry |
| `exclude-types` contains a type not in any mapping | No-op, silently ignored |
| Config file unreadable | Viper handles this — falls back to defaults with no error |
| CLI flag parse error | Cobra handles this — returns usage error before resolver runs |

The TypeResolver itself does not return errors. Invalid entries are skipped with a debug-level log message. This keeps the API simple and avoids breaking existing workflows when a config file has a typo.

## Testing Strategy

### Unit Tests (example-based)

- Default mapping returns the exact expected map (Req 1.1)
- Category values accept both standard names and custom strings (Req 2.4)
- Check command summary output format (Req 5.5)
- Integration: both generator and check command use the same resolver output (Req 6.1, 6.2)

### Property-Based Tests

Library: [`github.com/leanovate/gopter`](https://github.com/leanovate/gopter) (or `testing/quick` from stdlib for simpler cases)

Each property test runs a minimum of 100 iterations and is tagged with its design property reference.

| Test | Property | Generators |
|---|---|---|
| `TestMergeSemantics` | Property 1 | Random `map[string]string` for config, fixed defaults |
| `TestPrecedenceOrder` | Property 2 | Random mappings at 3 levels with overlapping keys |
| `TestExclusionRemovesTypes` | Property 3 | Random subset of default+config keys as excludes |
| `TestBreakingAlwaysChanged` | Property 4 | Random commit type strings, `Breaking=true` |
| `TestCategorisationMatchesMapping` | Property 5 | Random TypeMapping + random `[]ConventionalCommit` |
| `TestThreeWayClassification` | Property 6 | Random commit messages (conforming and non-conforming) + random mapping |

### Test File Location

- `internal/support/config/types_test.go` — Properties 1, 2, 3
- `internal/changelog/generator_test.go` — Properties 4, 5
- `cmd/check_test.go` — Property 6

