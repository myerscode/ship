# Env Command

The `ship env` command displays all configurable options for Ship, showing current values, defaults, and the source of each configuration setting. This is essential for debugging configuration issues and understanding how Ship is configured in your environment.

## Usage

```bash
ship env [flags]
```

## What It Shows

The env command displays:

- **Config file detection** - Whether a config file was found and its location
- **Current values** - The actual values Ship is using
- **Default values** - The default value for each option
- **Source** - Where each value comes from (flag, env, config, or default)
- **Environment variables** - List of all available environment variables

## Output Format

The command displays a formatted table using Bubble Tea:

```
Ship Configuration Environment

✓ Config file detected: /path/to/.ship.yaml

┌────────────────────────────────────────────────────────────────────────────┐
│ Option                  Current Value         Default            Source    │
│────────────────────────────────────────────────────────────────────────────│
│ auto-approve            true                  false              config    │
│ debug                   false                 false              default   │
│ verbose                 true                  false              env       │
│ ...                                                                        │
└────────────────────────────────────────────────────────────────────────────┘

Source Legend:
  flag    - Set via command line flag (highest priority)
  env     - Set via environment variable
  config  - Set in config file
  default - Using default value (lowest priority)
```

## Configuration Sources

Ship uses a priority order for configuration (highest to lowest):

1. **Command line flags** - Highest priority
2. **Environment variables** - Override config file
3. **Configuration file** - Override defaults
4. **Default values** - Lowest priority

## Examples

### Basic Usage

```bash
# Show all configuration
ship env

# Show configuration with verbose output
ship --verbose env

# Show configuration with a specific config file
ship --config /path/to/.ship.yaml env
```

### Debugging Configuration

```bash
# Check if config file is being loaded
ship env | head -5

# Check specific environment variables
ship env | grep SHIP_

# Verify flag precedence
ship --auto-approve env | grep auto-approve
```

### CI/CD Debugging

```bash
# In CI/CD, check what configuration is active
export SHIP_AUTO_APPROVE=true
export SHIP_PUSH=true
ship env

# Verify environment variables are set correctly
ship env | grep "env$"
```

## Configuration Options

### Global Options

| Option | Default | Environment Variable | Description |
|--------|---------|---------------------|-------------|
| `debug` | `false` | `SHIP_DEBUG` | Enable debug logging |
| `verbose` | `false` | `SHIP_VERBOSE` | Enable verbose logging |
| `silent` | `false` | `SHIP_SILENT` | Disable all logging |
| `dry-run` | `false` | `SHIP_DRY_RUN` | Preview without making changes |
| `directory` | `.` | `SHIP_DIRECTORY` | Repository path |
| `auto-approve` | `false` | `SHIP_AUTO_APPROVE` | Skip confirmation prompts |

### Bump Command Options

| Option | Default | Environment Variable | Description |
|--------|---------|---------------------|-------------|
| `push` | `false` | `SHIP_PUSH` | Push tags to remote |
| `force-bump` | `false` | `SHIP_FORCE_BUMP` | Force version bump |
| `type` | `patch` | `SHIP_TYPE` | Bump type (major, minor, patch) |
| `bump-version` | `""` | `SHIP_BUMP_VERSION` | Exact version to bump to |

### Changelog Command Options

| Option | Default | Environment Variable | Description |
|--------|---------|---------------------|-------------|
| `output` | `CHANGELOG.md` | `SHIP_OUTPUT` | Changelog output file |
| `regenerate` | `false` | `SHIP_REGENERATE` | Regenerate entire changelog |
| `commit` | `false` | `SHIP_COMMIT` | Auto-commit changelog |
| `git-commit-user-name` | `""` | `SHIP_GIT_COMMIT_USER_NAME` | Git commit author name |
| `git-commit-user-email` | `""` | `SHIP_GIT_COMMIT_USER_EMAIL` | Git commit author email |
| `git-commit-message` | `docs: update CHANGELOG.md` | `SHIP_GIT_COMMIT_MESSAGE` | Git commit message |

### Release Command Options

| Option | Default | Environment Variable | Description |
|--------|---------|---------------------|-------------|
| `release-commit` | `false` | `SHIP_RELEASE_COMMIT` | Create separate release commit |

## Use Cases

### Verify Configuration Loading

```bash
# Create a config file
cat > .ship.yaml <<EOF
verbose: true
auto-approve: true
output: "RELEASES.md"
EOF

# Verify it's loaded
ship env
# Should show "config" as source for these options
```

### Debug Environment Variables

```bash
# Set environment variables
export SHIP_VERBOSE=true
export SHIP_AUTO_APPROVE=true
export SHIP_OUTPUT="ENV.md"

# Check they're being read
ship env | grep "env$"
# Should show these options with "env" source
```

### Test Flag Precedence

```bash
# Config file has verbose: true
# Environment has SHIP_VERBOSE=false
# Flag overrides both
ship --verbose=false env | grep verbose
# Should show "flag" as source
```

### CI/CD Configuration Audit

```bash
#!/bin/bash
# ci-config-check.sh

echo "=== Ship Configuration Audit ==="
ship env

echo ""
echo "=== Active Environment Variables ==="
env | grep SHIP_ | sort

echo ""
echo "=== Config File Location ==="
ship env | grep "Config file"
```

## Troubleshooting

### Config File Not Detected

```bash
$ ship env
✗ No config file detected
  Searched locations:
    - /home/user/.ship.yaml
    - ./.ship.yaml
```

**Solution**: Create a config file in one of the searched locations:

```bash
# Create in home directory (global)
touch ~/.ship.yaml

# Or in project directory (project-specific)
touch .ship.yaml
```

### Environment Variables Not Working

```bash
$ export SHIP_VERBOSE=true
$ ship env | grep verbose
verbose                        false                false           default
```

**Problem**: Environment variable name is incorrect or not exported.

**Solution**: Ensure correct naming:

```bash
# Correct format
export SHIP_VERBOSE=true  # ✓

# Common mistakes
export ship_verbose=true  # ✗ Wrong case
export VERBOSE=true       # ✗ Missing prefix
SHIP_VERBOSE=true         # ✗ Not exported
```

### Config Values Not Applied

```bash
# .ship.yaml has verbose: true
$ ship env | grep verbose
verbose                        false                false           default
```

**Problem**: YAML syntax error or incorrect indentation.

**Solution**: Validate YAML syntax:

```bash
# Check YAML syntax
cat .ship.yaml

# Ensure proper format (no tabs, correct indentation)
verbose: true
auto-approve: false
```

### Unexpected Source

```bash
$ ship env | grep auto-approve
auto-approve                   true                 false           env
```

**Problem**: Environment variable is set but you expected config file.

**Solution**: Remember precedence order - env vars override config:

```bash
# Check for environment variable
env | grep SHIP_AUTO_APPROVE

# Unset if not needed
unset SHIP_AUTO_APPROVE
```

## Integration Examples

### Pre-flight Check Script

```bash
#!/bin/bash
# pre-release-check.sh

echo "Checking Ship configuration..."
ship env

# Verify required settings
if ship env | grep -q "auto-approve.*true.*env"; then
    echo "✓ Auto-approve enabled via environment"
else
    echo "✗ Auto-approve not set"
    exit 1
fi

if ship env | grep -q "push.*true"; then
    echo "✓ Push enabled"
else
    echo "✗ Push not enabled"
    exit 1
fi

echo "Configuration check passed!"
```

### Configuration Documentation

```bash
#!/bin/bash
# document-config.sh

# Generate configuration documentation
echo "# Ship Configuration" > CONFIG.md
echo "" >> CONFIG.md
echo "Generated: $(date)" >> CONFIG.md
echo "" >> CONFIG.md

ship env >> CONFIG.md

echo "Configuration documented in CONFIG.md"
```

### Environment Comparison

```bash
#!/bin/bash
# compare-envs.sh

echo "=== Development Environment ==="
ship --config .ship.dev.yaml env > dev-config.txt

echo "=== Production Environment ==="
ship --config .ship.prod.yaml env > prod-config.txt

echo "=== Differences ==="
diff dev-config.txt prod-config.txt
```

## See Also

- [Configuration](../configuration.md) - Detailed configuration guide
- [Getting Started](../getting-started.md) - Basic setup
- [Troubleshooting](../troubleshooting.md) - Common issues
- [CI/CD Integration](../ci-cd.md) - Automation setup
