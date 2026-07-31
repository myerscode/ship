# Ship CLI

Ship is a Go CLI tool for automating software releases using conventional commits.

It analyses git commit history to determine semantic version bumps, generates changelogs following Keep a Changelog format, manages git tags (with optional GPG signing), and orchestrates the full release lifecycle.

## Core Commands

- `ship release` — Full release: version bump + changelog + commit + tag + optional push
- `ship bump` — Create a version tag based on commit analysis
- `ship changelog` — Generate or update CHANGELOG.md
- `ship check` — Validate commits follow conventional commit format
- `ship history` — View release history
- `ship init` — Scaffold a `.ship.yaml` config file
- `ship env` — Show resolved configuration

## Design Principles

- Safe by default: confirmation prompts before mutations, `--dry-run` for previews
- Automation-friendly: `--auto-approve`, environment variables (`SHIP_` prefix), config file
- Non-destructive git operations: never mutates local git config (uses `-c` flags for user identity)
- Conventional commits drive all versioning logic (feat → minor, fix → patch, breaking → major)
