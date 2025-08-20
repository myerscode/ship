# ShipIt CLI

A powerful CLI tool for automating software releases. ShipIt helps you bump versions, generate changelogs, and create releases based on conventional commit messages.

## Features

- 🏷️ **Automatic version bumping** based on conventional commits
- 📝 **Changelog generation** following Keep a Changelog format
- 🔄 **Git integration** with tag management and repository validation
- 🛡️ **Safe by default** with confirmation prompts and dry-run mode
- 🤖 **Automation-friendly** with auto-approve and environment variable support
- 📦 **Auto-commit** changelog files with configurable git settings

## Quick Start

```bash
# Install ShipIt
go build -o shipit

# Check what version would be bumped
./shipit bump --dry-run

# Create new version and push to remote
./shipit bump --push

# Generate and commit changelog
./shipit changelog --commit
```

## Basic Usage

### Version Bumping

```bash
# Automatic version bumping based on conventional commits
shipit bump --dry-run          # Preview version bump
shipit bump                    # Create version tag locally
shipit bump --push             # Create and push to remote

# Force specific version bumps
shipit bump --force-bump --type major
shipit bump --force-bump --type minor
shipit bump --force-bump --type patch
```

### Changelog Generation

```bash
# Generate or update CHANGELOG.md
shipit changelog --dry-run     # Preview changelog
shipit changelog               # Generate/update changelog
shipit changelog --commit      # Generate and commit to git

# Advanced options
shipit changelog --regenerate  # Rebuild entire changelog
shipit changelog --output HISTORY.md  # Custom filename
```

### How It Works

ShipIt analyzes conventional commit messages to determine version bumps:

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
export SHIPIT_AUTO_APPROVE=true
export SHIPIT_GIT_COMMIT_USER_NAME="Release Bot"
export SHIPIT_GIT_COMMIT_USER_EMAIL="releases@company.com"

# Command-specific options
export SHIPIT_PUSH=true              # Auto-push tags
export SHIPIT_COMMIT=true            # Auto-commit changelogs
export SHIPIT_OUTPUT=CHANGELOG.md    # Changelog filename
```

### Configuration File

Create `.shipit.yaml` in your project or home directory:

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
shipit bump --dry-run --verbose
shipit changelog --dry-run

# 2. Create release
shipit bump --push --auto-approve
shipit changelog --commit --auto-approve
```

## Development

```bash
# Build the binary
go build -o shipit

# Run tests
go test ./...

# Test with dry-run
./shipit --directory /path/to/test-repo bump --dry-run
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