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
| `completion` | Generate a shell completion script: `ship completion <bash\|zsh\|fish\|powershell>` |

## Global Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--help` | `-h` | | Show help |
| `--version` | `-v` | | Print the ship version |
| `--config` | | | Config file path. Only that file is read. Without it, `$HOME/.ship.yaml` is read, then the `--directory` repository's `.ship.yaml` and `./.ship.yaml` override it (see [Configuration](../configuration.md#config-file)) |
| `--debug` | | `false` | Debug logging |
| `--verbose` | | `false` | No-op; info logging is already the default |
| `--silent` | | `false` | Suppress log messages (previews and generated content still print) |
| `--dry-run` | | `false` | Preview without changes |
| `--directory` | `-d` | `.` | Repository path |
| `--auto-approve` | | `false` | Skip confirmation prompts |
| `--signing-key` | | | GPG key ID, or SSH key file path / `ssh-` literal (an email identity also works for GPG). An SSH key works without `gpg.format` set. Only its characters are validated up front; whether the key exists is checked by git when it signs. An `ssh-…` public key literal requires the key to be loaded in `ssh-agent`. Windows key paths (such as `C:\Users\me\.ssh\id_ed25519`) are accepted. Passed to `git tag -u` and `git commit -S`, so the tags and the commits Ship creates are signed |

## Shell completion

`ship completion <bash|zsh|fish|powershell>` prints a completion script for that shell on standard output. For example, in zsh:

```bash
ship completion zsh > "${fpath[1]}/_ship"
```

Run `ship completion <shell> --help` for the per-shell loading instructions.
