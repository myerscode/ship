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
```

## Configuration

ShipIt supports configuration through multiple methods (in order of precedence):

1. **Command line flags** (highest priority)
2. **Environment variables** (prefixed with `SHIPIT_`)
3. **Configuration file** (lowest priority)

### Configuration File

Create a `.shipit.yaml` file in your home directory or current working directory with your settings.

### Environment Variables

Set environment variables with the `SHIPIT_` prefix for any configuration options.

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