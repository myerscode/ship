---
title: Getting Started
description: Install Ship and run your first release workflow.
sidebar:
  order: 1
---

## Installation

```bash
go install github.com/myerscode/ship@latest
```

Or build from a checkout:

```bash
go build -o ship
```

Building requires Go 1.26 or newer (see `go.mod`). Ship runs inside a git repository and needs the `git` binary (version 2.15 or newer, 2.34 for SSH signing) on your `PATH`.

## Quick Start

```bash
# Generate a config file
ship init

# Preview a version bump
ship bump --dry-run

# Create a release (bump + changelog + tag)
ship release --push --auto-approve
```

An initial tag is not required. With no tags, the version starts from 0.0.0 and the first release is bumped from there: `feat` gives v0.1.0, `fix` or other types give v0.0.1, and a breaking change gives v1.0.0. A shallow clone is always an error unless `allow-shallow` is set: fetch tags and history first (`git fetch --unshallow --tags`) instead of guessing a version.

## How It Works

Ship reads [conventional commit](https://www.conventionalcommits.org/) messages to determine version bumps:

| Commit | Bump | Example |
|--------|------|---------|
| `feat:` | Minor | 1.0.0 → 1.1.0 |
| `fix:`, `perf:` | Patch | 1.0.0 → 1.0.1 |
| `feat!:`, `BREAKING CHANGE:` | Major | 1.0.0 → 2.0.0 |

Other types (`docs`, `test`, `chore`, `ci`, `build`, `style`) do not raise the bump level, but if they are the only commits since the last tag the result is a patch bump.

## Basic Workflow

```bash
# Make changes with conventional commits
git commit -m "feat: add user authentication"
git commit -m "fix: resolve login timeout"

# Preview what would happen
ship release --dry-run

# Create and push the release
ship release --push
```

## Configuration

Ship can be configured via CLI flags, environment variables (`SHIP_` prefix), or a `.ship.yaml` file. Run `ship init` to generate one interactively, or see [Configuration](configuration.md) for details.
