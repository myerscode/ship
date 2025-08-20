# Ship CLI

A powerful CLI tool for automating software releases. Ship helps you bump versions, generate changelogs, and create releases based on conventional commit messages.

## Features

- 🏷️ **Automatic version bumping** based on conventional commits
- 📝 **Changelog generation** following Keep a Changelog format
- 🔄 **Git integration** with tag management and repository validation
- 🛡️ **Safe by default** with confirmation prompts and dry-run mode
- 🤖 **Automation-friendly** with auto-approve and environment variable support
- 📦 **Auto-commit** changelog files with configurable git settings

## Quick Start

```bash
# Install Ship
go build -o ship

# Check what version would be bumped
./ship bump --dry-run

# Create new version and push to remote
./ship bump --push

# Generate and commit changelog
./ship changelog --commit
```

## Basic Usage

### Version Bumping

```bash
# Automatic version bumping based on conventional commits
ship bump --dry-run          # Preview version bump
ship bump                    # Create version tag locally
ship bump --push             # Create and push to remote

# Force specific version bumps
ship bump --force-bump --type major
ship bump --force-bump --type minor
ship bump --force-bump --type patch
```

### Changelog Generation

```bash
# Generate or update CHANGELOG.md
ship changelog --dry-run     # Preview changelog
ship changelog               # Generate/update changelog
ship changelog --commit      # Generate and commit to git

# Advanced options
ship changelog --regenerate  # Rebuild entire changelog
ship changelog --output HISTORY.md  # Custom filename
```

### How It Works

Ship analyzes conventional commit messages to determine version bumps:

- **`feat:`** → Minor version bump (1.0.0 → 1.1.0)
- **`fix:`** → Patch version bump (1.0.0 → 1.0.1)  
- **`feat!:`** or **`BREAKING CHANGE:`** → Major version bump (1.0.0 → 2.0.0)

## Documentation

📚 **[Complete Documentation](docs/README.md)**

### Quick Links

- **[Getting Started](docs/getting-started.md)** - Installation and setup
- **[Commands Reference](docs/commands/README.md)** - Detailed command documentation
  - [Bump Command](docs/commands/bump.md) - Version bumping and tagging
  - [Changelog Command](docs/commands/changelog.md) - Changelog generation
- **[Configuration](docs/configuration.md)** - Configuration options and examples
- **[Conventional Commits](docs/conventional-commits.md)** - Understanding commit format
- **[Examples](docs/examples.md)** - Real-world usage examples
- **[CI/CD Integration](docs/ci-cd.md)** - Automation setup guides
- **[Troubleshooting](docs/troubleshooting.md)** - Common issues and solutions

## Configuration

### Environment Variables

```bash
# Basic configuration
export SHIP_AUTO_APPROVE=true
export SHIP_GIT_COMMIT_USER_NAME="Release Bot"
export SHIP_GIT_COMMIT_USER_EMAIL="releases@company.com"

# Command-specific options
export SHIP_PUSH=true              # Auto-push tags
export SHIP_COMMIT=true            # Auto-commit changelogs
export SHIP_OUTPUT=CHANGELOG.md    # Changelog filename
```

### Configuration File

Create `.ship.yaml` in your project or home directory:

```yaml
auto-approve: true
push: true
commit: true
git_commit_user_name: "Release Bot"
git_commit_user_email: "releases@company.com"
git_commit_message: "docs: update changelog [skip ci]"
```

## Examples

### Complete Release Workflow

```bash
# 1. Preview what would happen
ship bump --dry-run --verbose
ship changelog --dry-run

# 2. Create release
ship bump --push --auto-approve
ship changelog --commit --auto-approve
```

## Development

```bash
# Build the binary
go build -o ship

# Run tests
go test ./...

# Test with dry-run
./ship --directory /path/to/test-repo bump --dry-run
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes with conventional commits
4. Add tests for new functionality
5. Submit a pull request

## License

[Add your license here]

---

**Need help?** Check the [documentation](docs/README.md) or [troubleshooting guide](docs/troubleshooting.md).