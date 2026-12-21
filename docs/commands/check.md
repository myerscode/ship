---
title: check
description: Validate commits follow the conventional commit specification.
sidebar:
  order: 5
---

Validates that commits since the last tag follow the [conventional commit](https://www.conventionalcommits.org) specification.

```bash
ship check [flags]
```

![ship check: of the three commits since v1.1.0, the one titled 'tidy up the readme' is reported as not following the conventional commit format](/ship/assets/gifs/check.gif)

## How It Works

Fetches all commits since the last semantic version tag and classifies each one into three categories. Merge commits are skipped. Git-generated `Revert "..."` and `Reapply "..."` commits are not violations: they are reported as ignored (`revert: git revert commit`). The exemption applies only when the body contains git's `This reverts commit <hash>` line, so a hand-typed `Revert "..."` subject is checked like any other. Types are matched case-insensitively (`Feat:` is the same as `feat:`).

Each commit is classified as:

- **Wanted** — valid conventional commit with a type in the resolved changelog mapping
- **Ignored** — valid conventional commit but the type is not in the mapping (e.g. excluded via `exclude-types`)
- **Violations** — does not follow the conventional commit format at all

The expected format is:

```
<type>(<scope>): <description>
```

## Valid Types

The allowed types are determined by the resolved type mapping from `.ship.yaml` (`changelog-types` and `exclude-types` keys) merged with built-in defaults. `ship env` shows only the raw `changelog-types` value as configured, not the merged mapping.

The built-in defaults include:

| Type | Purpose |
|------|---------|
| `feat`, `feature` | New feature |
| `fix`, `bugfix` | Bug fix |
| `doc`, `docs` | Documentation |
| `style` | Formatting, whitespace |
| `refactor` | Code restructuring |
| `perf` | Performance improvement |
| `test`, `tests` | Adding/updating tests |
| `build`, `ci` | Build system changes |
| `chore` | Maintenance tasks |
| `other` | Uncategorised changes |

## Examples

```bash
# Check commits since last tag
ship check

# Use in CI to gate merges (exits 1 when any commit is a violation)
ship check

# Check a different repository
ship check --directory /path/to/repo
```

## Output

All passing:
```
09:05:26 DONE All 5 commits follow conventional commit format
```

With no commits since the last tag, `ship check` prints `INFO No commits to check since last tag` and exits 0.

With violations and ignored commits:
```

  ✗ abc12345 Update README
  ✗ def67890 wip stuff

  ~ ghi11111 deps: bump lipgloss (deps: type "deps" not in changelog mapping)

09:05:26 INFO Checked 8 commits wanted=5 ignored=1 violations=2
Error: 2 commit(s) do not follow the conventional commit format
```

## Exit code

`ship check` exits 1 when there is at least one violation, which makes it usable as a CI gate. Ignored commits (valid format, type not in the mapping) are reported but do not fail the check.

## Use Cases

- **CI pipeline gate** — fail builds if commits don't conform
- **Pre-push hook** — validate before pushing to remote
- **PR review** — check commit quality before merging
- **Team onboarding** — help developers learn the format

## Configuration

The allowed commit types are controlled by the `changelog-types` and `exclude-types` keys in `.ship.yaml`. Types present in the resolved mapping are reported as "wanted"; valid conventional commits with a type not in the mapping are reported as "ignored".

```yaml
# Add custom types to the mapping
changelog-types:
  hotfix: "Bug Fixes"
  improvement: "New Features"

# Exclude types from the changelog (commits will show as "ignored")
exclude-types:
  - chore
  - style
```

See [Configuration](../configuration.md) for full details on type mapping.
