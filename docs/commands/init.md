---
title: init
description: Create a .ship.yaml configuration file in the current directory.
sidebar:
  order: 1
---

Creates a `.ship.yaml` configuration file in the current directory, or in `--directory` if given.

```bash
ship init [flags]
```

## How It Works

By default, runs an interactive wizard that asks about common workflow preferences and generates a config file. Use `--minimal` or `--full` to skip interaction.

Git commit identity (`git-commit-user-name`, `git-commit-user-email`) is automatically read from your git config. If git config isn't set, falls back to generic defaults.

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--minimal` | `false` | Generate config with git commit settings only |
| `--full` | `false` | Generate config with all available options |

`--minimal` and `--full` are mutually exclusive. If neither is set, the interactive wizard runs.

## Examples

```bash
# Interactive setup
ship init

# Generate minimal config (git identity + commit message)
ship init --minimal

# Generate full config with every option
ship init --full
```

## Output

### `--minimal`

```yaml
# Ship Configuration

# Git Commit Configuration
git-commit-user-name: "Your Name"
git-commit-user-email: "you@example.com"
git-commit-message: "docs: update CHANGELOG.md"
```

### `--full`

```yaml
# Ship Configuration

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
regenerate: false
commit: false

# Release Settings
release-commit: false

# Git Commit Configuration
git-commit-user-name: "Your Name"
git-commit-user-email: "you@example.com"
git-commit-message: "docs: update CHANGELOG.md"

# GPG Signing
signing-key: ""
```

## Notes

- Prompts before overwriting an existing `.ship.yaml`
- The generated file uses values from your git config where possible
- See [Configuration](../configuration.md) for details on all options
