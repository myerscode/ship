# Project Structure

```
ship/
├── main.go                      # Entrypoint — calls cmd.Execute()
├── cmd/                         # Cobra command definitions (one file per command)
│   ├── root.go                  # Root command, global flags, config/logger init
│   ├── release.go
│   ├── bump.go
│   ├── changelog.go
│   ├── check.go
│   ├── history.go
│   ├── init.go
│   └── env.go
├── internal/                    # Private application packages
│   ├── changelog/               # Changelog generation and file I/O
│   │   ├── generator.go         # Builds ChangelogEntry from git history
│   │   ├── markdown.go          # Renders entries to markdown
│   │   └── file.go              # Read/write CHANGELOG.md
│   ├── git/                     # Git operations (exec-based, no libgit2)
│   │   ├── service.go           # Service struct with query & mutation methods
│   │   └── commit.go            # Commit parsing (conventional commit format)
│   ├── release/                 # Orchestrates the full release workflow
│   │   └── release.go
│   ├── services/                # Higher-level business logic services
│   │   ├── version.go           # Version calculation from commits
│   │   ├── changelog.go         # Changelog operation orchestration
│   │   └── confirmation.go      # User confirmation prompts
│   ├── support/                 # Shared utilities and infrastructure
│   │   ├── config/              # Configuration types, defaults, templates
│   │   │   ├── config.go        # Viper-backed config extraction
│   │   │   ├── types.go         # ChangelogType, BumpMapping, TypeMapping
│   │   │   └── templates/       # YAML templates for `ship init`
│   │   ├── fsutil/              # Filesystem helpers
│   │   ├── logger/              # Structured logger (wraps charmbracelet/log)
│   │   ├── prompt/              # Interactive prompts (bubbletea-based)
│   │   └── validate/            # Input validation (directories, versions)
│   └── version/                 # Semantic version parsing, comparison, bumping
├── docs/                        # User-facing documentation (markdown)
├── .ship.yaml                   # Project-level Ship config (mostly comments/examples)
├── .goreleaser.yaml             # GoReleaser cross-platform build config
└── go.mod / go.sum
```

## Architecture Patterns

- **cmd/ layer**: Thin command handlers that parse flags via viper, validate input, wire up services, and call into `internal/`. No business logic here.
- **internal/ packages**: All logic is private. Packages are organised by domain (git, changelog, version, release) with shared utilities under `support/`.
- **Service pattern**: Domain packages expose a `Service` struct created via `NewService(config)`. Methods are grouped into query (read) and mutation (write) operations.
- **Config structs**: Each command has a dedicated config struct (e.g., `BumpConfig`, `ChangelogConfig`) hydrated from viper in one place (`config.go`).
- **Git interaction**: All git operations shell out via `os/exec`. No libgit2 or go-git dependency.
- **Tests**: Co-located with source (`_test.go` suffix). Use `testify` for assertions.
