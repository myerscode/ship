# changelog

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
