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

The highest priority bump wins. If no relevant commits are found, defaults to patch.

These mappings are configurable via `bump-major-types`, `bump-minor-types`, and `bump-patch-types` in `.ship.yaml`. See [Configuration](../configuration.md) for details.

## Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--push` | | `false` | Push the tag only (`git push origin <tag>`) to the `origin` remote. The branch and changelog commit are not pushed |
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
