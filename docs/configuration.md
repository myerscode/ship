# Configuration

Configuration is applied in order of precedence (highest to lowest):

1. Command line flags
2. Environment variables (`SHIP_` prefix)
3. Configuration file (`.ship.yaml`)
4. Default values

## Config File

Ship looks for `.ship.yaml` in the current directory, then `$HOME/.ship.yaml`. You can also specify a path with `--config`.

```yaml
# .ship.yaml
auto-approve: false
push: false
commit: false
output: "CHANGELOG.md"
git_commit_user_name: "Release Bot"
git_commit_user_email: "releases@company.com"
git_commit_message: "docs: update CHANGELOG.md"
```

## Environment Variables

All options use the `SHIP_` prefix with uppercase and underscores:

```bash
export SHIP_AUTO_APPROVE=true
export SHIP_PUSH=true
export SHIP_COMMIT=true
export SHIP_GIT_COMMIT_USER_NAME="Release Bot"
export SHIP_GIT_COMMIT_USER_EMAIL="releases@company.com"
```

## All Options

| Option | Default | Env Var | Description |
|--------|---------|---------|-------------|
| `debug` | `false` | `SHIP_DEBUG` | Debug logging |
| `verbose` | `false` | `SHIP_VERBOSE` | Verbose logging |
| `silent` | `false` | `SHIP_SILENT` | Disable logging |
| `dry-run` | `false` | `SHIP_DRY_RUN` | Preview only |
| `directory` | `.` | `SHIP_DIRECTORY` | Repository path |
| `auto-approve` | `false` | `SHIP_AUTO_APPROVE` | Skip prompts |
| `push` | `false` | `SHIP_PUSH` | Push tags to remote |
| `force-bump` | `false` | `SHIP_FORCE_BUMP` | Force version bump |
| `type` | `patch` | `SHIP_TYPE` | Bump type |
| `bump-version` | | `SHIP_BUMP_VERSION` | Exact version |
| `output` | `CHANGELOG.md` | `SHIP_OUTPUT` | Changelog file |
| `regenerate` | `false` | `SHIP_REGENERATE` | Regenerate changelog |
| `commit` | `false` | `SHIP_COMMIT` | Auto-commit changelog |
| `release-commit` | `false` | `SHIP_RELEASE_COMMIT` | Separate release commit |
| `signing-key` | | `SHIP_SIGNING_KEY` | GPG signing key ID |
| `git-commit-user-name` | | `SHIP_GIT_COMMIT_USER_NAME` | Commit author name |
| `git-commit-user-email` | | `SHIP_GIT_COMMIT_USER_EMAIL` | Commit author email |
| `git-commit-message` | `docs: update CHANGELOG.md` | `SHIP_GIT_COMMIT_MESSAGE` | Commit message |

Use `ship env` to see the current effective configuration and where each value comes from.
