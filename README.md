# ShipIt CLI

A powerful CLI tool for automating software releases. ShipIt helps you bump versions, generate changelogs, and create releases based on conventional commit messages.

## Features

- 🏷️ **Automatic version bumping** based on conventional commits
- 📝 **Changelog generation** from commit history (coming soon)
- 🚀 **GitHub/GitLab releases** with artifacts (coming soon)
- 🔄 **Full release workflows** chaining multiple operations (coming soon)
- 🛡️ **Safe by default** with confirmation prompts and dry-run mode
- 🤖 **Automation-friendly** with auto-approve and environment variable support

## Installation

```bash
go build -o shipit
```

## Usage

```bash
# Show help
./shipit --help

# Run with different log levels
./shipit --debug      # Show all logs (debug, info, warn, error)
./shipit --verbose    # Show info, warn, and error logs
./shipit              # Default: show warn and error logs only
./shipit --silent     # Suppress all logs except fatal errors
```

## Commands

### `shipit bump`

Automatically bump version tags based on conventional commit messages.

**Basic Usage:**
```bash
# Analyze commits and show what version would be bumped to
shipit bump --dry-run

# Bump version and create tag locally
shipit bump

# Bump version, create tag, and push to remote
shipit bump --push
```

**Force Version Bumps:**
```bash
# Force a patch bump (default when forcing)
shipit bump --force-bump

# Force specific bump types
shipit bump --force-bump --type major
shipit bump --force-bump --type minor
shipit bump --force-bump --type patch
```

**Automation & Safety:**
```bash
# Skip confirmation prompts (useful for CI/CD)
shipit bump --auto-approve

# Work with different repository
shipit bump --directory /path/to/repo

# Combine flags for full automation
shipit bump --push --auto-approve --force-bump --type minor
```

**How it works:**
- **Breaking changes** (`feat!`, `BREAKING CHANGE:`) → Major version bump (1.0.0 → 2.0.0)
- **Features** (`feat:`) → Minor version bump (1.0.0 → 1.1.0)
- **Fixes** (`fix:`, `perf:`) → Patch version bump (1.0.0 → 1.0.1)

**Flags:**
- `--push` - Push the new tag to remote repository
- `--force-bump` - Force a version bump regardless of commits
- `--type` - Specify bump type when using `--force-bump` (major, minor, patch)

**Global Flags:**
- `--dry-run` - Show what would happen without making changes
- `--directory` (`-d`) - Path to the git repository
- `--auto-approve` - Skip confirmation prompts
- `--verbose` - Enable detailed logging
- `--debug` - Enable debug logging

## Configuration

ShipIt supports configuration through multiple methods (in order of precedence):

1. **Command line flags** (highest priority)
2. **Environment variables** (prefixed with `SHIPIT_`)
3. **Configuration file** (lowest priority)

### Configuration File

Create a `.shipit.yaml` file in your home directory or current working directory with your settings.

### Environment Variables

Set environment variables with the `SHIPIT_` prefix for any configuration options:

```bash
# Logging levels
export SHIPIT_DEBUG=true     # Enable debug logging
export SHIPIT_VERBOSE=true   # Enable verbose logging  
export SHIPIT_SILENT=true    # Enable silent mode

# Global operation flags
export SHIPIT_DRY_RUN=true       # Show what would happen without making changes
export SHIPIT_AUTO_APPROVE=true  # Skip confirmation prompts
export SHIPIT_DIRECTORY=/path    # Set repository path

# Bump command specific
export SHIPIT_PUSH=true          # Auto-push tags to remote
export SHIPIT_FORCE_BUMP=true    # Force version bump regardless of commits
export SHIPIT_TYPE=major         # Specify bump type when forcing
```

### Command Line Flags

Use the `--config` flag to specify a custom config file location.

## Examples

### Basic Workflow
```bash
# 1. Check what version would be bumped to
shipit bump --dry-run --verbose

# 2. Create and push a new version tag
shipit bump --push

# 3. For automation (CI/CD pipelines)
shipit bump --push --auto-approve
```

### Advanced Usage
```bash
# Work with a different repository
shipit --directory /path/to/project bump --dry-run

# Force a major version bump and push it
shipit bump --force-bump --type major --push --auto-approve

# Test in a specific repository with detailed logging
shipit --directory /path/to/repo --debug bump --dry-run
```

## Roadmap

### ✅ Completed
- **Version Bumping** - Automatic and manual version bumping with conventional commits
- **Git Integration** - Tag creation, pushing, and repository validation
- **Logging System** - Comprehensive logging with multiple levels
- **Configuration** - Support for config files, environment variables, and CLI flags

### 🚧 In Progress
- **Changelog Generation** - Generate changelogs from conventional commits
- **GitHub Integration** - Create GitHub releases with artifacts
- **GitLab Integration** - Create GitLab releases with artifacts

### 📋 Planned
- **Full Release Command** - Chain bump + changelog + platform release
- **Custom Templates** - Configurable changelog and release note templates
- **Hooks System** - Pre/post release hooks for custom workflows
- **Multiple Platforms** - Support for additional Git hosting platforms

## Development

```bash
# Run without building
go run main.go bump --help

# Build the binary
go build -o shipit

# Run tests
go test ./...

# Test with a specific repository
go run main.go --directory /path/to/test-repo bump --dry-run
```