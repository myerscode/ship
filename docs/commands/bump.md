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

![ship bump: a dry run plans 1.1.0 to 1.2.0 from a feat commit, then ship bump asks for confirmation and creates the v1.2.0 tag](/ship/assets/gifs/bump.gif)

## How It Works

Analyzes commits since the last tag to determine the appropriate version bump:

| Commit | Bump | Example |
|--------|------|---------|
| Breaking change (`!` or `BREAKING CHANGE` footer) | Major | 1.0.0 → 2.0.0 |
| `feat:`, `feature:` | Minor | 1.0.0 → 1.1.0 |
| `fix:`, `bugfix:`, `perf:` | Patch | 1.0.0 → 1.0.1 |

Breaking-change footers are read in git trailer style only: the footer block is the trailing paragraph(s) made only of trailers, after a blank line. A prose line such as `Note: ...` is not a footer.

The highest priority bump wins. Commits that are not conventional commits, or whose type is not mapped to a bump level (for example `docs:` or `chore:`), count as a patch bump, not an error.

If there are no commits at all since the last tag, `bump` stops with `no new commits found since <version>`. The working tree must be clean: uncommitted changes and untracked files both block the bump (commit or ignore them, or run `git stash -u`). `--dry-run` applies the same checks as a real run.

With no tags, the current version is `0.0.0` and the first bump follows the commits: `fix` (or any patch-level commit) gives `v0.0.1`, `feat` gives `v0.1.0`, and a breaking change gives `v1.0.0`. A shallow clone is always an error, even when tags are visible, unless `allow-shallow` is set, because the history may be missing commits or tags. The error suggests `git fetch --unshallow --tags`. `bump` also fails when version tags exist but none are reachable from `HEAD`, instead of assuming `0.0.0`. See [Troubleshooting](../troubleshooting.md).

### Tags

New tags always use the `v` prefix (`v1.2.3`). When the repository has both `v1.2.3` and `1.2.3` style tags, the one reachable from `HEAD` is preferred. Two tags that differ only in build metadata (`1.2.3+a`, `1.2.3+b`) have equal precedence, so Ship picks one deterministically.

Before creating anything, `bump` checks that the new tag name is free under either prefix and on any branch. If `v1.3.0` or `1.3.0` already exists, even only on another branch, it stops with an error and changes nothing, `--dry-run` included. With `--push` it also checks that the `origin` remote exists. See [Troubleshooting](../troubleshooting.md#tag-already-exists).

Tags are created with the configured identity (`git-commit-user-name` and `git-commit-user-email`), so CI runners without a git identity work. Tag listing does not depend on your `column.ui` git setting, and commit parsing ignores `log.showSignature` and output encoding settings.

### Pre-releases

A pre-release version such as `2.0.0-rc.1` graduates to its plain core instead of bumping past it, unless a commit is breaking, and as long as the other commits do not call for a bigger bump than the pre-release already implies. The core implies a level: `X.0.0` implies major, `X.Y.0` minor, `X.Y.Z` patch.

| Current | Commits | Next |
|---------|---------|------|
| `2.0.0-rc.1` | `fix:` or `feat:` | `2.0.0` |
| `2.0.0-rc.1` | no new commits | `2.0.0` (the rc is promoted) |
| `2.0.0-rc.1` | breaking change | `3.0.0` (a breaking change always bumps major) |
| `2.1.0-rc.1` | breaking change | `3.0.0` |
| `2.0.0-rc.1` | `--force-bump --type patch` | `2.0.0` |

Ship only creates a pre-release tag when you ask for one with `--force-bump --bump-version 2.0.0-rc.1`.

These mappings are configurable via `bump-major-types`, `bump-minor-types`, and `bump-patch-types` in `.ship.yaml`. See [Configuration](../configuration.md) for details.

## Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--push` | | `false` | Push the tag only (`git push origin <tag>`) to the `origin` remote. The branch and changelog commit are not pushed |
| `--force-bump` | | `false` | Force bump regardless of commits |
| `--type` | `-t` | `patch` | Bump type with `--force-bump` (major, minor, patch) |
| `--bump-version` | | | Exact version to set with `--force-bump` |
| `--allow-shallow` | | `false` | Allow bumping in a shallow clone (also `allow-shallow` / `SHIP_ALLOW_SHALLOW`) |

`--type` and `--bump-version` are errors unless `--force-bump` is also set. The global `--signing-key` flag signs the tag; see [Configuration](../configuration.md#all-options).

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

Without a terminal (CI), pass `--auto-approve`; otherwise `bump` fails with `confirmation required but no interactive terminal is available`.
