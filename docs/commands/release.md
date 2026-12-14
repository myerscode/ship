---
title: release
description: Complete release — version bump, changelog, commit, tag, and optional push.
sidebar:
  order: 2
---

Creates a complete release: version bump, changelog update, commit, tag, and optional push.

```bash
ship release [flags]
```

## Process

1. Analyzes commits to determine new version
2. Updates CHANGELOG.md
3. Commits the changelog
4. Tags the commit (or creates a separate release commit with `--release-commit`)
5. Pushes only the tag with `git push origin <tag>` (with `--push`). The remote is always `origin`, and the branch and changelog commit are not pushed, so push them yourself.

If a step after the changelog commit fails, the error says what was already done and which git command finishes the release. Nothing is rolled back.

## Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--push` | | `false` | Push the new tag (only the tag) to `origin` |
| `--force-bump` | | `false` | Force a bump regardless of commits |
| `--type` | `-t` | | Bump type with `--force-bump` (major, minor, patch) |
| `--bump-version` | | | Exact version with `--force-bump` (for example `2025.1.0`) |
| `--regenerate` | | `false` | Regenerate the entire changelog from all tags |
| `--output` | `-o` | `CHANGELOG.md` | Changelog file. Relative paths are resolved against `--directory`. The path must be inside the repository, otherwise the command fails before writing anything |
| `--release-commit` | | `false` | Create a separate empty release commit and tag it |

`--type` and `--bump-version` are errors without `--force-bump`. All [global flags](index.md#global-flags) apply. There is no `--commit` flag: `release` always commits the changelog.

## Examples

```bash
# Preview
ship release --dry-run

# Create and push
ship release --push --auto-approve

# Force a minor bump
ship release --force-bump --type minor --push

# With separate release commit
ship release --release-commit --push --auto-approve
```
