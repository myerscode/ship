---
title: Commands
description: Ship command reference
sidebar:
  order: 0
---

```bash
ship [global-flags] <command> [command-flags]
```

## Commands

| Command | Description |
|---------|-------------|
| [init](init.md) | Create a .ship.yaml configuration file |
| [release](release.md) | Complete release: bump + changelog + tag |
| [bump](bump.md) | Bump version tag based on commits |
| [changelog](changelog.md) | Generate or update CHANGELOG.md |
| [check](check.md) | Validate commits follow conventional format |
| [history](history.md) | View release history |
| [env](env.md) | Show current configuration |

## Global Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--help` | `-h` | | Show help |
| `--version` | `-v` | | Print the ship version |
| `--config` | | `$HOME/.ship.yaml`, then `./.ship.yaml` | Config file path. Without it, both files are read and `./.ship.yaml` overrides the home file |
| `--debug` | | `false` | Debug logging |
| `--verbose` | | `false` | No-op; info logging is already the default |
| `--silent` | | `false` | Suppress log messages (previews and generated content still print) |
| `--dry-run` | | `false` | Preview without changes |
| `--directory` | `-d` | `.` | Repository path |
| `--auto-approve` | | `false` | Skip confirmation prompts |
| `--signing-key` | | | GPG key ID, email identity, or key file path (GPG or SSH; an SSH key works without `gpg.format` set). Only its characters are validated up front; whether the key exists is checked by git when it signs. An `ssh-…` public key literal requires the key to be loaded in `ssh-agent`. Passed to `git tag -u` and `git commit -S`, so the tags and the commits Ship creates are signed |
