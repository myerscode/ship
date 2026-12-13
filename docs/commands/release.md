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
5. Pushes the tag (with `--push`). Only the tag is pushed, not the branch: push the branch separately.

If a step after the changelog commit fails, the error says what was already done and which git command finishes the release. Nothing is rolled back.

## Flags

Inherits all flags from [bump](bump.md) and [changelog](changelog.md), plus:

| Flag | Default | Description |
|------|---------|-------------|
| `--release-commit` | `false` | Create a separate empty release commit and tag it |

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
