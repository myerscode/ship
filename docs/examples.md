---
title: Examples
description: Common Ship workflows and usage patterns.
sidebar:
  order: 3
---

## Daily Workflow

```bash
git commit -m "feat: add user authentication"
git commit -m "fix: resolve login timeout"

ship release --dry-run        # preview
ship release --push           # create release
```

## Individual Commands

```bash
# Bump only
ship bump --push --auto-approve

# Changelog only
ship changelog --commit --auto-approve

# Both steps, but NOT the same as release
ship bump --push --auto-approve && ship changelog --commit --auto-approve
```

`bump` followed by `changelog --commit` is not equivalent to `release`. The tag is created (and pushed) first, so it points at the commit before the changelog commit, and the changelog commit is not tagged. `release` writes and commits the changelog first and then tags that commit (or a release commit). Use `release` unless you want the tag to stay on the code commit.

## Force Bumps

```bash
# Force patch
ship bump --force-bump

# Force minor
ship bump --force-bump --type minor

# Force exact version
ship bump --force-bump --bump-version 2.0.0
```

## Automation

```bash
export SHIP_AUTO_APPROVE=true
export SHIP_PUSH=true
export SHIP_GIT_COMMIT_USER_NAME="Release Bot"
export SHIP_GIT_COMMIT_USER_EMAIL="releases@company.com"

ship release
```

## Hotfix

```bash
git checkout -b hotfix/auth-bypass main
git commit -m "fix: patch auth bypass"
ship release --push --auto-approve
git checkout main && git merge hotfix/auth-bypass
```

`security` is not in the default type mapping, so a `security:` commit has no changelog section (and `ship check` reports it as ignored). To use it, map it in `.ship.yaml`:

```yaml
changelog-types:
  security: "Bug Fixes"
```

Commits whose type is not a bump type still produce a patch bump.
