---
title: history
description: View release history in an interactive table.
sidebar:
  order: 6
---

Displays release history in an interactive table. When there is no terminal (a pipe, CI, or redirected output) it prints a plain table instead, so `ship history | cat` works. The plain table has uppercase headers (`TAG AUTHOR EMAIL DATE HASH`). With no tags, `ship history` logs `No tags found in repository` and exits 0.

```bash
ship history [flags]
```

![ship history: the interactive table of tags v1.1.0 and v1.0.0 with author, email, date and hash, moving between rows before quitting](/ship/assets/gifs/history.gif)

## Output

Shows all version tags sorted latest-first with:

| Column | Description |
|--------|-------------|
| Tag | Tag name as stored in git (including any `v` prefix) |
| Author | Author of the tagged commit |
| Email | Author email |
| Date | When the tag was created (commit date for lightweight tags) |
| Hash | Short commit hash |

## Navigation

In a terminal:

- Arrow keys / Page Up/Down to scroll
- `q` or `Ctrl+C` to exit

## Examples

```bash
ship history
ship --directory /path/to/repo history
```
