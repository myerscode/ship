<picture>
  <source media="(prefers-color-scheme: dark)" srcset="art/ship-banner-dark.png">
  <img alt="ship" src="art/ship-banner-light.png">
</picture>

A CLI tool for automating software releases using [conventional commits](https://www.conventionalcommits.org/).

## Features

- Automatic version bumping based on commit analysis
- Changelog generation following [Keep a Changelog](https://keepachangelog.com/) with custom templates
- Query, validate, and reformat existing changelogs
- Git tag management with optional signing of tags and generated commits (`--signing-key`)
- Safe by default with confirmation prompts and dry-run mode
- Automation-friendly with `--auto-approve` and environment variable support

## Installation

```bash
go install github.com/myerscode/ship@latest
```

Or build from a checkout with `go build -o ship`.

Requires the `git` binary on your `PATH`, version 2.15 or newer (2.34 or newer for SSH signing).

## Quick Start

```bash
go build -o ship

# Preview a release
./ship release --dry-run

# Create a release and push its tag to origin (the branch is not pushed)
./ship release --push --auto-approve
```

## Commands

| Command | Description |
|---------|-------------|
| `ship init` | Create a .ship.yaml configuration file |
| `ship release` | Complete release: bump + changelog + tag |
| `ship bump` | Bump version tag based on commits |
| `ship changelog` | Generate, update, query, or validate CHANGELOG.md |
| `ship check` | Validate commits follow conventional format |
| `ship history` | View release history |
| `ship env` | Show current configuration |

## How It Works

Ship reads conventional commit messages to determine version bumps:

- `feat:` → Minor (1.0.0 → 1.1.0)
- `fix:` → Patch (1.0.0 → 1.0.1)
- `feat!:` / `BREAKING CHANGE:` → Major (1.0.0 → 2.0.0)

## Configuration

Via CLI flags, environment variables (`SHIP_` prefix), or `.ship.yaml`:

```yaml
auto-approve: true
push: true
commit: true
git-commit-user-name: "Release Bot"
git-commit-user-email: "releases@company.com"
```

```bash
export SHIP_AUTO_APPROVE=true
export SHIP_PUSH=true
```

To sign, set `signing-key` (or `--signing-key`) to a GPG key ID, email identity or key file path. It is passed to `git tag -u` and `git commit -S`, so both the tags and the commits Ship creates are signed. SSH key paths work without setting `gpg.format` (this needs git 2.34 or newer). An `ssh-…` public key literal requires the key to be loaded in `ssh-agent`. Only the key's characters are validated up front; whether it exists is checked by git when it signs.

## Documentation

See the [docs](docs/index.md) folder for detailed guides on each command, configuration, examples, and troubleshooting.

## Development

```bash
go build -o ship
go test ./...
```
