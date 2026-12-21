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

![ship env: no config file found, then every option with its current value, default and source, with push set from the SHIP_PUSH environment variable](/ship/assets/gifs/env.gif)

## Output

Shows the config file that was found (or the locations searched), then a table of the real configuration keys with their current values, defaults, and where each value comes from. Command-specific flags that are not configuration keys (such as `--minimal` or `--validate`) are not listed. The `Source` column is one of:

- `flag` — set via command line (highest priority)
- `env` — set via environment variable
- `config` — set in `.ship.yaml`
- `git` — taken from the repository's git config (`git-commit-user-name` and `git-commit-user-email` only)
- `default` — built-in default (lowest priority)

```
Ship Configuration Environment

✗ No config file detected
  Searched locations:
    - /home/user/.ship.yaml
    - .ship.yaml

┌────────────────────────────────────────────────────────────────────────────────────────┐
│ Option                     Current Value              Default               Source     │
│────────────────────────────────────────────────────────────────────────────────────────│
│ auto-approve               false                      false                 default    │
│ output                     CHANGELOG.md               CHANGELOG.md          default    │
│ push                       true                       false                 env        │
│ ...                                                                                    │
└────────────────────────────────────────────────────────────────────────────────────────┘

Source Legend:
  flag    - Set via command line flag (highest priority)
  env     - Set via environment variable
  config  - Set in config file
  git     - Taken from the repository's git config (user.name/user.email)
  default - Using default value (lowest priority)
```

`ship env` never fails because of a bad value. An environment variable or config value of the wrong type (for example `SHIP_PUSH=maybe`) is shown with ` (invalid)` after it (for example `maybe (invalid)`), while the commands that use it report the type error. An empty environment variable is ignored and the default is shown with source `default`. A discovered config file that is not valid YAML does not make `ship env` fail: it shows `✗ Config file error (showing the values that could be read): cannot parse config file <path>: ...` and exits 0, while the other commands fail with that error. A file given with `--config` fails `ship env` with `config file <path> does not exist` when missing, and `cannot parse config file <path>: ...` when it is a directory, unreadable or invalid YAML. Values are shown in full, never truncated.

Config files are looked up as described in [Configuration](../configuration.md#config-file): the current directory, then the `--directory` repository's top level, then the home directory.

When a config file is found, the output starts with `✓ Config file detected: <path>` instead of the searched locations. If both the home and project files are loaded, it adds `also loaded (lower precedence): <path>`.

## Examples

```bash
# Show all configuration
ship env

# Check with a specific config file
ship --config /path/to/.ship.yaml env

# Check which values come from environment variables
SHIP_PUSH=true ship env | grep push
```

See [Configuration](../configuration.md) for the full list of options.
