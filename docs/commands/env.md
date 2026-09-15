---
title: env
description: Show the current effective configuration, its defaults, and sources.
sidebar:
  order: 7
---

Displays the current effective configuration, showing each option's value, default, and source.

```bash
ship env [flags]
```

## Output

Shows a table with all config options, their current values, defaults, and where each value comes from:

- `flag` — set via command line (highest priority)
- `env` — set via environment variable
- `config` — set in `.ship.yaml`
- `default` — built-in default (lowest priority)

## Examples

```bash
# Show all configuration
ship env

# Check with a specific config file
ship --config /path/to/.ship.yaml env

# Useful in CI to verify what's active
ship env | grep "env$"
```

See [Configuration](../configuration.md) for the full list of options.
