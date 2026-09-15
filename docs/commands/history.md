---
title: history
description: View release history in an interactive table.
sidebar:
  order: 6
---

Displays release history in an interactive table.

```bash
ship history [flags]
```

## Output

Shows all version tags sorted latest-first with:

| Column | Description |
|--------|-------------|
| Tag | Version tag name |
| Committer | Who created the tag |
| Email | Committer email |
| Release Date | When the tag was created |
| Hash | Short commit hash |

## Navigation

- Arrow keys / Page Up/Down to scroll
- `q` or `Ctrl+C` to exit

## Examples

```bash
ship history
ship --directory /path/to/repo history
```
