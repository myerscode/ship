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

![ship release: a dry run previews the version, changelog, commit and tag, then the real release confirms, writes the changelog, commits it and tags v1.2.0](docs/gifs/release.gif)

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
| `ship completion <bash\|zsh\|fish\|powershell>` | Generate a shell completion script |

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

To sign, set `signing-key` (or `--signing-key`) to a GPG key ID, or SSH key file path / `ssh-` literal (an email identity also works for GPG). An SSH key works without `gpg.format` set. Only its characters are validated up front; whether the key exists is checked by git when it signs. An `ssh-…` public key literal requires the key to be loaded in `ssh-agent`. Windows key paths (such as `C:\Users\me\.ssh\id_ed25519`) are accepted. Passed to `git tag -u` and `git commit -S`, so the tags and the commits Ship creates are signed. This needs git 2.34 or newer for SSH keys.

## Documentation

See the [docs](docs/index.md) folder for detailed guides on each command, configuration, examples, and troubleshooting.

## Development

```bash
go build -o ship
go test ./...
```

The test suite needs git 2.34 or newer (SSH signing tests, unless `ssh-keygen` is absent); running ship itself needs only 2.15.

The documentation GIFs are recorded with [VHS](https://github.com/charmbracelet/vhs) from the tapes in `vhs/`, each run against a sample project built by `vhs/demo-repo.sh`. Re-record them all with `make gifs` (needs `brew install vhs`), or one with `go build -o ship . && vhs vhs/release.tape`. The `Record demos` workflow re-records them on main and opens a pull request with the result.
