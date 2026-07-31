# Tech Stack

## Language & Runtime

- Go (module: `ship`, go 1.26)
- No CGO — pure Go, cross-compiled for linux/darwin/windows (amd64, arm64)

## Key Dependencies

| Library | Purpose |
|---------|---------|
| `github.com/spf13/cobra` | CLI command framework |
| `github.com/spf13/viper` | Configuration (flags, env vars, YAML files) |
| `github.com/spf13/pflag` | POSIX flag parsing |
| `github.com/charmbracelet/bubbletea` | Interactive terminal UI (prompts) |
| `github.com/charmbracelet/bubbles` | TUI components |
| `github.com/charmbracelet/lipgloss` | Terminal styling |
| `github.com/charmbracelet/log` | Structured logging |
| `github.com/stretchr/testify` | Test assertions |
| `github.com/purpleclay/gitz` | Git operations helper |

## Build & Release

- Built with `go build`
- Released via GoReleaser (`.goreleaser.yaml`) — cross-platform zip archives
- GitHub Actions for CI (`.github/workflows/test.yml`, `release.yml`, `post-release.yml`)
- Dependabot for dependency updates

## Configuration

- YAML config file: `.ship.yaml` (project root or `$HOME`)
- Environment variables with `SHIP_` prefix
- CLI flags (highest precedence)
- Viper merges all sources automatically

## Common Commands

```bash
# Build the binary
go build -o ship

# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run a specific package's tests
go test ./internal/version/...

# Build for release (handled by GoReleaser in CI)
goreleaser release --snapshot --clean
```
