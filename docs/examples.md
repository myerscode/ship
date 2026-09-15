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

# Combined (same as release)
ship bump --push --auto-approve && ship changelog --commit --auto-approve
```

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
git checkout -b hotfix/security-fix main
git commit -m "security: patch auth bypass"
ship release --push --auto-approve
git checkout main && git merge hotfix/security-fix
```
