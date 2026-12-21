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

![ship release: a dry run previews the version, changelog, commit and tag, then the real release confirms, writes the changelog, commits it and tags v1.2.0](/ship/assets/gifs/release.gif)

## Process

1. Analyzes commits to determine new version
2. Updates CHANGELOG.md
3. Commits the changelog
4. Tags the commit (or creates a separate release commit with `--release-commit`)
5. Pushes only the tag with `git push origin <tag>` (with `--push`). The remote is always `origin`, and the branch and changelog commit are not pushed, so push them yourself.

## Pre-flight checks

Before changing anything, `release` checks that:

- the working tree is clean (untracked files always count, whatever `status.showUntrackedFiles` says)
- the new tag is free: neither `vX.Y.Z` nor `X.Y.Z` exists, on any branch
- the `origin` remote exists, when `--push` is set
- the changelog output file is not ignored by git (`git check-ignore`), because a release commit could never include it. The command fails up front with an error naming the file
- the repository is not a shallow clone, unless `--allow-shallow` (or `allow-shallow: true`) is set
- the signing key, if one is configured, contains only allowed characters (whether the key exists is not checked until git signs)

Each check also runs with `--dry-run`, so a preview fails where the real run would. A dry run renders the changelog in memory so template errors fail the preview, but it neither prints nor writes the entry (use `ship changelog --dry-run` to see it). A dry run with nothing to release exits non-zero with `no new commits found since <version>` (prefixed `failed to preview release:`), like `bump --dry-run`.

New tags always use the `v` prefix and are created with the configured `git-commit-user-name` and `git-commit-user-email`. From a pre-release such as `2.0.0-rc.1`, the release graduates to `2.0.0` (see [bump](bump.md#pre-releases)).

## Failures and recovery

The changelog is written atomically. If the release fails after the file was written, ship restores it exactly as it was before: if the file did not exist it is removed, otherwise its previous bytes and permissions are put back. If a step after the changelog commit fails (tagging, push), nothing is rolled back: the error says what was already done and gives the git command that finishes the release, for example `git -c user.name=... -c user.email=... tag -a v1.2.0 -m 'Release v1.2.0'` or `git push origin v1.2.0`.

Ship warns when `HEAD` is detached, since the release commit and tag would not belong to a branch.

## Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--push` | | `false` | Push the new tag (only the tag) to `origin` |
| `--force-bump` | | `false` | Force a bump regardless of commits |
| `--type` | `-t` | `patch` | Bump type with `--force-bump` (major, minor, patch) |
| `--bump-version` | | | Exact version with `--force-bump` (for example `2025.1.0`) |
| `--regenerate` | | `false` | Regenerate the entire changelog from all tags |
| `--output` | `-o` | `CHANGELOG.md` | Changelog file. Relative paths are resolved against `--directory`. The path must be inside the repository, otherwise the command fails before writing anything |
| `--template` | | | Go template file for rendering the changelog, overriding `changelog-template` for this run |
| `--allow-shallow` | | `false` | Allow releasing from a shallow clone |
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
