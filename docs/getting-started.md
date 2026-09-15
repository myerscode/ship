---
title: Getting Started
description: Install Ship and run your first release workflow.
sidebar:
  order: 1
---

## Installation

```bash
go build -o ship
```

Requires Go 1.19+ and a git repository.

## Quick Start

```bash
# Generate a config file
ship init

# Create an initial tag if you don't have one
git tag v0.1.0

# Preview a version bump
ship bump --dry-run

# Create a release (bump + changelog + tag)
ship release --push --auto-approve
```

## How It Works

Ship reads [conventional commit](https://www.conventionalcommits.org/) messages to determine version bumps:

| Commit | Bump | Example |
|--------|------|---------|
| `feat:` | Minor | 1.0.0 → 1.1.0 |
| `fix:`, `perf:` | Patch | 1.0.0 → 1.0.1 |
| `feat!:`, `BREAKING CHANGE:` | Major | 1.0.0 → 2.0.0 |

Other types (`docs`, `test`, `chore`, `ci`, `build`, `style`) are ignored for bumping.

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
