# changelog

Generates or updates CHANGELOG.md following the [Keep a Changelog](https://keepachangelog.com/) format.

```bash
ship changelog [flags]
```

## How It Works

- If no changelog exists, creates one with entries for all tags
- If a changelog exists, adds an entry for the latest tag
- Existing content is preserved

### Commit Categorization

| Commit Type | Section |
|-------------|---------|
| `feat:` | Added |
| `fix:` | Fixed |
| `perf:`, `refactor:` | Changed |
| `security:` | Security |
| `feat!:`, `BREAKING CHANGE:` | Changed |

Types like `docs`, `test`, `chore`, `ci`, `build`, `style` are excluded.

## Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--output` | `-o` | `CHANGELOG.md` | Output file path |
| `--regenerate` | | `false` | Regenerate entire changelog |
| `--commit` | | `false` | Auto-commit changelog to git |

## Examples

```bash
# Preview
ship changelog --dry-run

# Generate/update
ship changelog

# Regenerate from scratch
ship changelog --regenerate

# Generate and commit
ship changelog --commit --auto-approve

# Custom output file
ship changelog --output HISTORY.md
```
