---
title: Configuration
description: Configure Ship via CLI flags, environment variables, and .ship.yaml.
sidebar:
  order: 2
---

Configuration is applied in order of precedence (highest to lowest):

1. Command line flags
2. Environment variables (`SHIP_` prefix)
3. Project `.ship.yaml` in the current directory
4. Project `.ship.yaml` at the top level of the repository given by `--directory`
5. Home `~/.ship.yaml`
6. Default values

## Config File

Ship reads `$HOME/.ship.yaml`, then merges the project file over it. The project file is looked up in the current directory and, when `--directory` points at a different repository, in that repository's top-level directory too. When both exist, the current directory's file wins over the `--directory` one, and both win over the home file. Keys set in only one file still apply. `--config <path>` reads only that file: the home file, the `--directory` repository's file and `./.ship.yaml` are not read.

A config file that exists but cannot be read or parsed is an error and stops the command. So is a value of the wrong type, such as `push: "sometimes"` or a list where a string belongs; the error names the key and the expected type. The same validation applies to `SHIP_` environment variables (see `ship env`, which never fails because of a bad value: an environment variable or config value of the wrong type, such as `SHIP_PUSH=maybe`, is shown with ` (invalid)` after it, while the commands that use it report the type error. An empty environment variable is ignored and the default is shown. A config file that is not valid YAML does make `ship env` fail). A `--config` path that does not exist is also an error. Keys Ship does not recognise are reported as warnings, which catches typos such as `auto-aprove`.

```yaml
# .ship.yaml
auto-approve: false
push: false
commit: false
output: "CHANGELOG.md"
git-commit-user-name: "Release Bot"
git-commit-user-email: "releases@company.com"
git-commit-message: "docs: update CHANGELOG.md"
changelog-template: ""
changelog-date-format: "January 2, 2006"
repository-url: "https://github.com/user/repo"
```

### CLI-only options

These mode flags are read from the command line only. They are not configuration keys, so neither `.ship.yaml` nor a `SHIP_` environment variable can turn them on, and a `regenerate:`, `latest:` or `format:` line in a config file is reported as an unknown key:

- `ship changelog --reformat`, `--validate` and `--regenerate` (see [changelog](commands/changelog.md))
- `ship changelog show --latest` and `--format`

## Environment Variables

The variable name is `SHIP_` plus the option name in uppercase with `-` replaced by `_`: `auto-approve` becomes `SHIP_AUTO_APPROVE`, `git-commit-user-name` becomes `SHIP_GIT_COMMIT_USER_NAME`.

```bash
export SHIP_AUTO_APPROVE=true
export SHIP_PUSH=true
export SHIP_COMMIT=true
export SHIP_GIT_COMMIT_USER_NAME="Release Bot"
export SHIP_GIT_COMMIT_USER_EMAIL="releases@company.com"
export SHIP_CHANGELOG_TEMPLATE="./my-template.tmpl"
export SHIP_REPOSITORY_URL="https://github.com/user/repo"
export SHIP_EXCLUDE_TYPES="chore,style"
```

## All Options

| Option | Default | Env Var | Description |
|--------|---------|---------|-------------|
| `debug` | `false` | `SHIP_DEBUG` | Debug logging |
| `verbose` | `false` | `SHIP_VERBOSE` | No-op; info logging is already the default |
| `silent` | `false` | `SHIP_SILENT` | Suppress log messages (previews and generated content still print) |
| `dry-run` | `false` | `SHIP_DRY_RUN` | Preview only |
| `directory` | `.` | `SHIP_DIRECTORY` | Repository path |
| `auto-approve` | `false` | `SHIP_AUTO_APPROVE` | Skip prompts |
| `push` | `false` | `SHIP_PUSH` | Push the tag only (not the branch) to the `origin` remote |
| `force-bump` | `false` | `SHIP_FORCE_BUMP` | Force version bump |
| `type` | `patch` | `SHIP_TYPE` | Bump type |
| `bump-version` | | `SHIP_BUMP_VERSION` | Exact version |
| `allow-shallow` | `false` | `SHIP_ALLOW_SHALLOW` | Allow `bump`, `release` and changelog generation in a shallow clone (also `--allow-shallow` on `bump` and `release`). Without it, generation, `bump` and `release` fail in a shallow clone; `--reformat`, `show` and `--validate` still work |
| `output` | `CHANGELOG.md` | `SHIP_OUTPUT` | Changelog file |
| `commit` | `false` | `SHIP_COMMIT` | Auto-commit changelog |
| `changelog-template` | | `SHIP_CHANGELOG_TEMPLATE` | Path to custom template file |
| `changelog-date-format` | `January 2, 2006` | `SHIP_CHANGELOG_DATE_FORMAT` | Date format for entries |
| `changelog-header` | | `SHIP_CHANGELOG_HEADER` | Custom changelog preamble |
| `repository-url` | | `SHIP_REPOSITORY_URL` | Base URL for commit links |
| `changelog-types` | built-in mapping | `SHIP_CHANGELOG_TYPES` | Commit type to section header mapping. From the environment, a JSON object or comma-separated `type=Header` pairs |
| `exclude-types` | none | `SHIP_EXCLUDE_TYPES` | Types left out of the changelog. List: commas and/or whitespace |
| `bump-major-types` | none | `SHIP_BUMP_MAJOR_TYPES` | Types that trigger a major bump. List: commas and/or whitespace |
| `bump-minor-types` | `feat`, `feature` | `SHIP_BUMP_MINOR_TYPES` | Types that trigger a minor bump. List: commas and/or whitespace |
| `bump-patch-types` | `fix`, `bugfix`, `perf` | `SHIP_BUMP_PATCH_TYPES` | Types that trigger a patch bump. List: commas and/or whitespace |
| `release-commit` | `false` | `SHIP_RELEASE_COMMIT` | Separate release commit |
| `signing-key` | | `SHIP_SIGNING_KEY` | GPG key ID, or SSH key file path / `ssh-` literal (an email identity also works for GPG). An SSH key works without `gpg.format` set. Only its characters are validated up front; whether the key exists is checked by git when it signs. An `ssh-…` public key literal requires the key to be loaded in `ssh-agent`. Windows key paths (such as `C:\Users\me\.ssh\id_ed25519`) are accepted. Passed to `git tag -u` and `git commit -S`, so the tags and the commits Ship creates are signed |
| `git-commit-user-name` | the repository's git `user.name` (`Ship Bot` if unset) | `SHIP_GIT_COMMIT_USER_NAME` | Commit author name |
| `git-commit-user-email` | the repository's git `user.email` (`ship@localhost` if unset) | `SHIP_GIT_COMMIT_USER_EMAIL` | Commit author email |
| `git-commit-message` | `docs: update CHANGELOG.md` | `SHIP_GIT_COMMIT_MESSAGE` | Message for `changelog --commit` and, if set, the empty commit made by `release --release-commit` (default `<tag> release`) |

Use `ship env` to see the effective configuration and where each value comes from. Values are shown in full, never truncated. A value that cannot be parsed is marked ` (invalid)`.

## Changelog Types

Ship maps conventional commit types to changelog section headers. The built-in defaults are:

| Commit Types | Changelog Section |
|---|---|
| `feat`, `feature` | New Features |
| `fix`, `bugfix` | Bug Fixes |
| `perf` | Performance Improvements |
| `refactor` | Refactors |
| `test`, `tests` | Tests |
| `build`, `ci` | Build System |
| `doc`, `docs` | Documentation Changes |
| `style` | Code Style Changes |
| `chore` | Chores |
| `other` | Other Changes |

### Adding or overriding types

Use `changelog-types` to map additional commit types or reassign existing ones. Multiple types can share the same header. From the environment, set a JSON object or comma-separated `type=Header` pairs:

```bash
export SHIP_CHANGELOG_TYPES='{"deps":"Dependencies","improvement":"New Features"}'
export SHIP_CHANGELOG_TYPES="deps=Dependencies,improvement=New Features"
```

```yaml
changelog-types:
  deps: "Dependencies"
  dependencies: "Dependencies"
  improvement: "New Features"
  feat: "Added"              # override a default
```

### Excluding types

Use `exclude-types` to remove types from the changelog entirely. Excluded commits won't appear in any section:

```yaml
exclude-types:
  - chore
  - style
  - other
```

From the environment, `SHIP_EXCLUDE_TYPES="chore style"` and `SHIP_EXCLUDE_TYPES=chore,style` are equivalent.

Exclusions are applied after merging defaults and overrides, so a type in both `changelog-types` and `exclude-types` will be excluded. Exclusion also applies to breaking commits: an excluded type stays out of the changelog even when the commit is breaking. Non-excluded breaking commits are listed under **Breaking Changes**.

## Changelog Rendering

Ship uses a Go template engine to render changelogs. You can customise the output format, date display, header text, and commit links.

### Template

Set a custom Go template file to control how changelog entries are rendered:

```yaml
changelog-template: "./my-changelog.tmpl"
```

The template receives the full changelog data context including header, entries, versions, dates, sections, and commits. If no template is specified, Ship uses a built-in default that produces standard Keep a Changelog format.

A custom template must emit `## [version] - date` headings (and `###` section headings), because Ship parses the changelog file again for `update`, `--reformat`, `--validate` and `show`. See [changelog](commands/changelog.md#what-the-parser-recognises).

See `ship changelog --template` to override on a per-invocation basis.

### Date Format

Control how dates are displayed in version headings using a Go time format string:

```yaml
changelog-date-format: "2006-01-02"
```

The default format is `January 2, 2006`. The `dateFormat` template function and `--validate` also accept dates written in the configured format. Common alternatives:

| Format String | Example Output |
|---|---|
| `January 2, 2006` | January 15, 2025 |
| `2006-01-02` | 2025-01-15 |
| `02 Jan 2006` | 15 Jan 2025 |
| `Mon Jan 2, 2006` | Wed Jan 15, 2025 |

### Custom Header

Replace the default Keep a Changelog preamble with custom text:

```yaml
changelog-header: |
  # Changelog

  All notable changes to this project will be documented in this file.
```

If empty (the default), Ship uses the standard Keep a Changelog header.

### Repository URL

Provide a base URL for your repository to enable commit links in the changelog:

```yaml
repository-url: "https://github.com/user/repo"
```

When set, the default template links each commit hash to `<repository-url>/commit/<hash>` (custom templates can use the `commitURL` function). If not configured, the short hash is rendered without a link.

## Version Bump Types

Ship determines the version bump level by looking at commit types. The defaults are:

| Bump Level | Commit Types |
|---|---|
| Major | Any commit with `!` or `BREAKING CHANGE` footer (always) |
| Minor | `feat`, `feature` |
| Patch | `fix`, `bugfix`, `perf` |

If no commits match major, minor or patch types, the bump defaults to patch.

### Customising bump types

Use `bump-major-types`, `bump-minor-types` and `bump-patch-types` to control which commit types trigger each bump level:

```yaml
bump-major-types:
  - breaking

bump-minor-types:
  - feat
  - feature
  - improvement

bump-patch-types:
  - fix
  - bugfix
  - perf
  - refactor
```

The environment variables `SHIP_BUMP_MAJOR_TYPES`, `SHIP_BUMP_MINOR_TYPES` and `SHIP_BUMP_PATCH_TYPES` take a list separated by commas and/or whitespace.

Breaking changes (`!` suffix or `BREAKING CHANGE` footer) always trigger a major bump in addition to any types listed in `bump-major-types`. A `Note:` line in a commit body is prose, not a footer: only a trailer-style `BREAKING CHANGE: ...` or `BREAKING-CHANGE: ...` line in the last paragraph of the body, after a blank line, counts.
