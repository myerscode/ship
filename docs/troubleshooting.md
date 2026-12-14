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

Modified, staged and untracked files all count. Commit or ignore them, or stash them including untracked files. `--dry-run` fails the same way.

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

No action is needed. With no tags the current version is `0.0.0` and the first release is `v0.1.0`.

### Shallow clone or unreachable tags

Ship stops, instead of assuming `0.0.0`, when the repository is a shallow clone, or when version tags exist but none are reachable from `HEAD`. This is common in CI, where checkouts fetch one commit. Fetch the history and tags:

```bash
git fetch --tags --unshallow
```

In GitHub Actions, use `fetch-depth: 0` on `actions/checkout`. If tags exist on another branch, check out the branch that contains them.

### Empty repository

A repository with no commits has nothing to release. Make a first commit, then run ship again.

### Git command failed

When a git command fails, the error includes git's own stderr output, so the cause (permissions, missing remote, rejected push) is shown in the message. `ship --debug` logs ship's own steps (such as commit analysis), not the git commands it runs.

### Tag already exists

Delete the existing tag and retry:

```bash
git tag -d v1.1.0
git push origin :refs/tags/v1.1.0
ship bump
```

### Push failed

Check remote configuration and permissions:

```bash
git remote -v
git push --dry-run origin main
```

### Version already exists in changelog

Regenerate the changelog:

```bash
ship changelog --regenerate
```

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
