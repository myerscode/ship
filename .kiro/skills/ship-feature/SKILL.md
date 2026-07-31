---
name: ship-feature
description: create a new feature for the ship cli
---

# Ship Feature Development

When creating or updating a feature for the Ship CLI, follow this process:

## 1. Implementation

- Add a new command file in `cmd/` following the cobra pattern (see existing commands for reference)
- Create internal packages under `internal/` organised by domain
- Use the service pattern: expose a `Service` struct via `NewService(config)`
- Keep `cmd/` layer thin — parse flags via viper, validate, wire up services
- Shell out to git via `os/exec` (no libgit2/go-git)
- Add a dedicated config struct in `internal/support/config/` if the feature has its own flags

## 2. Testing

- Write tests co-located with source (`_test.go` suffix)
- Use `github.com/stretchr/testify` for assertions
- Run `go test ./...` to verify

## 3. Documentation (MANDATORY)

Every new or updated feature MUST include documentation updates:

- **Command doc**: Create or update the relevant file in `docs/commands/<command>.md` following the existing format (description, flags table, examples)
- **Commands index**: Update `docs/commands/README.md` if adding a new command
- **Root README**: Update the commands table in `README.md` if adding a new command
- **Configuration doc**: Update `docs/configuration.md` if adding new config options or flags
- **Config template**: Update `.ship.yaml` comments and `internal/support/config/templates/` if adding configurable options

Do NOT consider a feature complete until all relevant documentation has been created or updated.

### For new commands:
- Create `docs/commands/<command>.md` following the format of existing command docs (title, usage, flags table, examples)
- Add the command to `docs/commands/README.md` command table
- Add the command to the root `README.md` commands table

### For new/changed flags or config options:
- Update the relevant `docs/commands/<command>.md` flags table
- Update `docs/configuration.md` if it adds a new config file option
- Update `.ship.yaml` comments if adding a config key

### For behaviour changes:
- Update the relevant command doc in `docs/commands/`
- Update `docs/examples.md` if the change affects common workflows
- Update `docs/troubleshooting.md` if the change resolves or introduces edge cases

### General doc format:
- Title as H1, brief description, usage code block, "How It Works" section, flags table, examples
- Use pipe tables for flags (Flag | Short | Default | Description)
- Include practical `bash` examples with comments

## 4. Build Verification

- Run `go build -o ship` to confirm compilation
- Run `go test ./...` to confirm all tests pass

# Conventions

- Cobra commands use `RunE` (return errors, don't os.Exit)
- Flags bound to viper via `mustBindFlag` in `init()`
- All git operations go through `internal/git/Service` (exec-based, no libgit2)
- User-facing output uses `internal/support/logger` (structured key-value pairs)
- Interactive prompts use bubbletea via `internal/support/prompt`
- Config precedence: CLI flags > env vars (`SHIP_` prefix) > config file > defaults


