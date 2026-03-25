# bump

Bumps the version tag based on conventional commit analysis.

```bash
ship bump [flags]
```

## How It Works

Analyzes commits since the last tag:

| Commit | Bump | Example |
|--------|------|---------|
| `feat:` | Minor | 1.0.0 → 1.1.0 |
| `fix:`, `perf:` | Patch | 1.0.0 → 1.0.1 |
| `feat!:`, `BREAKING CHANGE:` | Major | 1.0.0 → 2.0.0 |

The highest priority bump wins. If no relevant commits are found, no bump is suggested.

## Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--push` | | `false` | Push tag to remote |
| `--force-bump` | | `false` | Force bump regardless of commits |
| `--type` | `-t` | `patch` | Bump type with `--force-bump` (major, minor, patch) |
| `--bump-version` | | | Exact version to set with `--force-bump` |

## Examples

```bash
# Preview
ship bump --dry-run

# Create tag locally
ship bump

# Create and push
ship bump --push

# Force a minor bump
ship bump --force-bump --type minor

# Force exact version
ship bump --force-bump --bump-version 2.0.0
```
