# ShipIt CLI

A powerful CLI tool built with Cobra and Viper for shipping applications.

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
```

### Command Line Flags

Use the `--config` flag to specify a custom config file location.

## Development

```bash
# Run without building
go run main.go deploy --help

# Build the binary
go build -o shipit

# Run tests
go test ./...
```