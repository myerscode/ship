---
title: Troubleshooting
description: Diagnose and resolve common Ship issues.
sidebar:
  order: 4
---

## Debug Logging

```bash
ship --debug bump --dry-run
ship --verbose changelog --dry-run
```

## Common Issues

### No conventional commits found

Your commits don't follow the `type: description` format. Use `--force-bump` as a workaround, or start writing conventional commits.

### Repository not clean

Commit or stash your changes before running ship.

```bash
git stash
ship bump
git stash pop
```

### No tags found

Create an initial tag:

```bash
git tag v0.1.0
git push origin v0.1.0
```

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
