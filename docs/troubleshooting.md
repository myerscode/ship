---
title: Troubleshooting
description: Diagnose and resolve common Ship issues.
sidebar:
  order: 4
---

## Debug Logging

```bash
ship --debug bump --dry-run
```

## Common Issues

Ship needs git 2.15 or newer, or 2.34 or newer to sign with an SSH key.

### Non-conventional commits

Commits that are not conventional commits (or have an unmapped type such as `docs:`) are not an error. They produce a patch bump. Run `ship check` to list them.

### No new commits found since a version

```
Error: no new commits found since 1.1.0
```

There is nothing to release: no commits exist after the latest tag. Make a commit, or use `--force-bump` to tag anyway.

### Repository not clean

```
Error: repository validation failed: repository has uncommitted changes
```

`release` reports the same cause as `release failed: repository has uncommitted changes` (`failed to preview release: ...` with `--dry-run`).

Modified, staged and untracked files all count, whatever `status.showUntrackedFiles` is set to. Commit or ignore them, or stash them including untracked files. `--dry-run` fails the same way.

```bash
git stash -u
ship bump
git stash pop
```

### `--type` or `--bump-version` is rejected

Both only apply with `--force-bump`:

```bash
ship bump --force-bump --type minor
```

### No tags found

No action is needed. With no tags the current version is `0.0.0`. The first release follows your commits: `fix` gives `v0.0.1`, `feat` gives `v0.1.0`, and a breaking change gives `v1.0.0`. See [bump](commands/bump.md#how-it-works).

### Shallow clone or unreachable tags

Ship stops, instead of assuming `0.0.0`, when the repository is a shallow clone (always, unless `allow-shallow: true`, `SHIP_ALLOW_SHALLOW=true` or `--allow-shallow` is set), or when version tags exist but none are reachable from `HEAD`. This is common in CI, where checkouts fetch one commit. Fetch the history and tags:

```bash
git fetch --unshallow --tags
```

In GitHub Actions, use `fetch-depth: 0` on `actions/checkout`. If tags exist on another branch, check out the branch that contains them.

### Empty repository

A repository with no commits has nothing to release. Make a first commit, then run ship again.

### Git command failed

When a git command fails, the error includes git's own stderr output, so the cause (permissions, missing remote, rejected push) is shown in the message. `ship --debug` logs ship's own steps (such as commit analysis), not the git commands it runs.

### Tag already exists

Ship refuses to create a tag when `vX.Y.Z` or `X.Y.Z` already exists, on any branch, before it changes anything. Find out what the tag is before touching it, because it may be a release published from another branch:

```bash
git tag --contains v1.1.0          # commits/tags that include it
git branch -a --contains v1.1.0    # branches that contain it
git log -1 v1.1.0
```

If the tag is a release from another branch, do not delete it: merge or rebase that branch so its history is reachable from `HEAD`, or release a different version with `--force-bump --bump-version`. Delete a tag only when you are sure it was created by mistake and was never published or used:

```bash
git tag -d v1.1.0
git push origin :refs/tags/v1.1.0   # only if it was pushed and nobody depends on it
```

### Failure part way through a release

If committing the changelog fails, Ship restores the file to its previous content. If a later step fails (tag or push), the error says what was done and which git command finishes the release; nothing is rolled back.

### Detached HEAD warning

Ship warns when `HEAD` is detached (common in CI checkouts of a tag or a commit). The release commit and tag would not belong to a branch. Check out the branch first, for example `git switch main`.

### Tags in CI without a git identity

Tags are created with `git-commit-user-name` and `git-commit-user-email`, so set them and CI works without any `git config user.*`:

```bash
export SHIP_GIT_COMMIT_USER_NAME="Release Bot"
export SHIP_GIT_COMMIT_USER_EMAIL="releases@example.com"
```

### `column.ui`, `log.showSignature` and other git settings

No action is needed. Ship lists tags and parses the log in a way that ignores `column.ui`, `log.showSignature` and output encoding settings.

### Push failed

Check remote configuration and permissions:

```bash
git remote -v
git push --dry-run origin main
```

### Version already exists in changelog

Regenerate the changelog and release in one step:

```bash
ship release --regenerate
```

If you ran `ship changelog --regenerate` instead, commit the regenerated file before releasing; otherwise `ship release` stops with `repository has uncommitted changes`.

### Git user not configured

Set it via git config or Ship environment variables:

```bash
export SHIP_GIT_COMMIT_USER_NAME="Your Name"
export SHIP_GIT_COMMIT_USER_EMAIL="you@example.com"
```

### Environment variables not working

Must use `SHIP_` prefix, uppercase, and be exported:

```bash
export SHIP_AUTO_APPROVE=true   # correct
ship_auto_approve=true          # wrong
```

### Config file not loading

Check location and YAML syntax:

```bash
ship env                        # shows if config was detected
ship --config .ship.yaml env    # test specific file
```
