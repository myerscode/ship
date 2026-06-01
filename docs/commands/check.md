# check

Validates that commits since the last tag follow the [conventional commit](https://www.conventionalcommits.org) specification.

```bash
ship check [flags]
```

## How It Works

Fetches all commits since the last semantic version tag and checks each one against the conventional commit format:

```
<type>(<scope>): <description>
```

Commits that don't match this pattern are reported as failures. The command exits with code 1 if any non-conforming commits are found.

## Valid Types

| Type | Purpose |
|------|---------|
| `feat` | New feature |
| `fix` | Bug fix |
| `docs` | Documentation |
| `style` | Formatting, whitespace |
| `refactor` | Code restructuring |
| `perf` | Performance improvement |
| `test` | Adding/updating tests |
| `build` | Build system changes |
| `ci` | CI configuration |
| `chore` | Maintenance tasks |
| `revert` | Reverting a commit |
| `security` | Security improvements |

## Examples

```bash
# Check commits since last tag
ship check

# Use in CI to gate merges
ship check || exit 1

# Check a different repository
ship check --directory /path/to/repo
```

## Output

Passing:
```
✓ All 5 commits follow conventional commit format
```

Failing:
```
  ✗ abc12345 Update README
  ✗ def67890 wip stuff
  ✗ ghi11111 fixed thing (unknown type "fixed")

3 of 8 commits do not follow conventional commit format
```

## Use Cases

- **CI pipeline gate** — fail builds if commits don't conform
- **Pre-push hook** — validate before pushing to remote
- **PR review** — check commit quality before merging
- **Team onboarding** — help developers learn the format

## Configuration

The allowed commit types can be customised in `.ship.yaml`:

```yaml
commit-types:
  - feat
  - fix
  - docs
  - refactor
  - chore
  - hotfix        # custom type
  - improvement   # custom type
```

If `commit-types` is not set, the full default list is used. Setting it overrides the defaults entirely, so include all types you want to allow.
