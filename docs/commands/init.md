---
title: init
description: Create a .ship.yaml configuration file in the current directory.
sidebar:
  order: 1
---

Creates a `.ship.yaml` configuration file in the current directory. With `--directory`, it is written at the top level of that git repository.

```bash
ship init [flags]
```

![ship init: the wizard asks whether to push tags, auto-approve prompts and create separate release commits, writes .ship.yaml, and the file is shown with the identity keys commented out](/ship/assets/gifs/init.gif)

## How It Works

By default, runs an interactive wizard that asks about common workflow preferences and generates a config file. Use `--minimal` or `--full` to skip interaction.

The git commit identity keys (`git-commit-user-name`, `git-commit-user-email`) are written commented out, with your git config values as examples, so they never override anyone's own git identity unless you uncomment them. Without them, ship uses the git `user.name` and `user.email` of whoever runs it, then `Ship Bot` / `ship@localhost`.

Ship later finds this file when you run it from the same directory, or with `--directory` pointing at this repository. See [Configuration](../configuration.md#config-file) for discovery and precedence.

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--minimal` | `false` | Generate config with the commented git commit settings only |
| `--full` | `false` | Generate config with all available options |
| `--dry-run` | `false` | Print the config that would be written and write nothing (global flag) |

`--minimal` and `--full` are mutually exclusive. If neither is set, the interactive wizard runs.

## Examples

```bash
# Interactive setup
ship init

# Generate minimal config (git commit settings only)
ship init --minimal

# Show what would be written without creating the file
ship init --minimal --dry-run

# Generate full config with every option
ship init --full
```

## Output

### `--minimal`

```yaml
# Ship Configuration

# Git Commit Configuration
# Not set by default: commits and tags use each person's own git user.name and
# user.email (then "Ship Bot" / "ship@localhost"). Uncomment to pin a shared identity.
# git-commit-user-name: "Rupert"
# git-commit-user-email: "rupert@example.com"
# Message for `changelog --commit` (default "docs: update CHANGELOG.md") and, if set,
# for the empty commit made by `release --release-commit` (default "<tag> release").
# git-commit-message: "your message"
```

`git-commit-message` is not written by default (it appears as a commented example). It sets the message for `ship changelog --commit` (default `docs: update CHANGELOG.md`) and for the empty commit made by `ship release --release-commit` (default `<tag> release`). The changelog commit made by `ship release` is always `chore: update changelog for <tag>`.

### `--full`

```yaml
# Ship Configuration
# See https://github.com/myerscode/ship for documentation

# Global Settings
debug: false
silent: false
verbose: false
dry-run: false
directory: "."
auto-approve: false

# Version Bump Settings
push: false
force-bump: false
type: "patch"

# Changelog Settings
output: "CHANGELOG.md"
commit: false

# Changelog Template
# Path to a custom Go template file for changelog rendering.
# When not set, the built-in default template is used.
# changelog-template: "./my-template.tmpl"

# Changelog Date Format
# Go time format string for entry dates in the changelog.
# See https://pkg.go.dev/time#pkg-constants for format reference.
changelog-date-format: "January 2, 2006"

# Changelog Header
# Custom preamble text for the changelog file.
# When empty, the standard Keep a Changelog header is used.
# changelog-header: "# My Project Changelog\n\nCustom header text.\n"

# Repository URL
# Base URL for commit links in changelog templates.
# Used by the default template and the commitURL template function to generate links.
# repository-url: "https://github.com/user/repo"

# Release Settings
release-commit: false

# Git Commit Configuration
# Not set by default: the identity is the git user.name and user.email of whoever runs
# ship (then "Ship Bot" / "ship@localhost"), so teammates and CI use their own.
# Uncomment to pin one shared identity for everyone.
# git-commit-user-name: "Rupert"
# git-commit-user-email: "rupert@example.com"
# Message for `changelog --commit` (default "docs: update CHANGELOG.md") and, if set,
# for the empty commit made by `release --release-commit` (default "<tag> release").
# git-commit-message: "your message"

# Signing
signing-key: ""

# Changelog Type Mapping
# Maps conventional commit types to changelog section headers.
# Entries here merge with (and override) the built-in defaults:
#
#   feat, feature  → New Features
#   fix, bugfix    → Bug Fixes
#   perf           → Performance Improvements
#   refactor       → Refactors
#   test, tests    → Tests
#   build, ci      → Build System
#   doc, docs      → Documentation Changes
#   style          → Code Style Changes
#   chore          → Chores
#   other          → Other Changes
#
# Use this to add new types or reassign existing ones to different sections.
# Any string is accepted as a section header.
# Multiple types can share the same header to group them together.
#
# changelog-types:
#   deps: "Dependencies"
#   dependencies: "Dependencies"
#   improvement: "New Features"

# Exclude Types
# Types listed here are removed from the resolved mapping entirely.
# Commits matching an excluded type will not appear in the changelog.
# Exclusions are applied after merging defaults and changelog-types overrides.
#
# exclude-types:
#   - chore
#   - style

# Version Bump Types
# Controls which commit types trigger major, minor and patch version bumps.
# Breaking changes (feat!, BREAKING CHANGE:) always trigger a major bump
# in addition to any types listed in bump-major-types.
#
# Defaults:
#   bump-major-types: []
#   bump-minor-types: [feat, feature]
#   bump-patch-types: [fix, bugfix, perf]
#
# bump-major-types:
#   - breaking
#
# bump-minor-types:
#   - feat
#   - feature
#   - improvement
#
# bump-patch-types:
#   - fix
#   - bugfix
#   - perf
#   - refactor
```

## Notes

- The interactive wizard needs a terminal. It asks whether to push tags, auto-approve prompts and create release commits, and writes those answers plus the commented identity examples. In scripts use `--minimal` or `--full`
- Prompts before overwriting an existing `.ship.yaml`. Without a terminal the overwrite is refused unless you pass `--auto-approve`
- Refuses to write when `.ship.yaml` is a symbolic link, and writes the file atomically
- The commented identity examples use values from your git config where possible
- See [Configuration](../configuration.md) for details on all options
