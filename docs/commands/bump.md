---
title: bump
description: Bump the version tag based on conventional commit analysis.
sidebar:
  order: 3
---

Bumps the version tag based on conventional commit analysis.

```bash
ship bump [flags]
```

## How It Works

Analyzes commits since the last tag to determine the appropriate version bump:

| Commit | Bump | Example |
|--------|------|---------|
| Breaking change (`!` or `BREAKING CHANGE` footer) | Major | 1.0.0 → 2.0.0 |
| `feat:`, `feature:` | Minor | 1.0.0 → 1.1.0 |
| `fix:`, `bugfix:`, `perf:` | Patch | 1.0.0 → 1.0.1 |

The highest priority bump wins. Commits that are not conventional commits, or whose type is not mapped to a bump level (for example `docs:` or `chore:`), count as a patch bump, not an error.

If there are no commits at all since the last tag, `bump` stops with `no new commits found since <version>`. The working tree must be clean: uncommitted changes and untracked files both block the bump (commit or ignore them, or run `git stash -u`). `--dry-run` applies the same checks as a real run.

With no tags, the current version is `0.0.0`, so the first bump produces `0.1.0`. In a shallow clone, or when version tags exist but none are reachable from `HEAD`, `bump` fails with an error asking you to fetch the missing history instead of assuming `0.0.0`. See [Troubleshooting](../troubleshooting.md).

These mappings are configurable via `bump-major-types`, `bump-minor-types`, and `bump-patch-types` in `.ship.yaml`. See [Configuration](../configuration.md) for details.

## Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--push` | | `false` | Push the tag only (`git push origin <tag>`) to the `origin` remote. The branch and changelog commit are not pushed |
| `--force-bump` | | `false` | Force bump regardless of commits |
| `--type` | `-t` | | Bump type with `--force-bump` (major, minor, patch) |
| `--bump-version` | | | Exact version to set with `--force-bump` |

`--type` and `--bump-version` are errors unless `--force-bump` is also set.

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
