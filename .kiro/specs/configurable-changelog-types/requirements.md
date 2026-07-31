# Requirements Document

## Introduction

This feature introduces configurable conventional commit type handling for Ship's changelog generation and check command. Currently, the `categoriseCommits` function in the changelog generator has a hardcoded mapping of commit types to Keep a Changelog categories, and the check command has a hardcoded list of allowed types. This feature allows users to customise these mappings via `.ship.yaml`, supporting new types, overriding default category assignments, and excluding types entirely.

## Glossary

- **Type_Resolver**: The component responsible for merging default type mappings, config file overrides, and CLI options into a final resolved mapping of commit types to changelog categories.
- **Changelog_Generator**: The component that categorises conventional commits into Keep a Changelog sections (Added, Changed, Fixed, Security, Deprecated, Removed).
- **Check_Command**: The CLI command (`ship check`) that validates commits against conventional commit format and reports conformance.
- **Type_Mapping**: A key-value association between a conventional commit type string (e.g., `feat`) and a Keep a Changelog category string (e.g., `Added`).
- **Excluded_Type**: A conventional commit type that has been explicitly removed from the resolved mapping and will not appear in changelog output.
- **Default_Mapping**: The built-in set of type-to-category associations shipped with the application.
- **Config_Override**: A user-defined type-to-category association in `.ship.yaml` that replaces or extends the default mapping.

## Requirements

### Requirement 1: Default Type Mapping

**User Story:** As a developer, I want Ship to have sensible default mappings from conventional commit types to Keep a Changelog categories, so that changelogs are generated correctly without any configuration.

#### Acceptance Criteria

1. THE Type_Resolver SHALL provide a default mapping containing: `feat`→`Added`, `fix`→`Fixed`, `perf`→`Changed`, `refactor`→`Changed`, `security`→`Security`.
2. WHEN no `changelog-types` configuration is present, THE Changelog_Generator SHALL use the default mapping to categorise commits.
3. THE Type_Resolver SHALL treat breaking change commits as `Changed` regardless of their commit type.

### Requirement 2: Config File Override

**User Story:** As a developer, I want to add new commit types or override existing type-to-category mappings in `.ship.yaml`, so that I can tailor changelog generation to my project's conventions.

#### Acceptance Criteria

1. WHEN a `changelog-types` map is present in the config file, THE Type_Resolver SHALL merge each entry with the default mapping, replacing any existing entry with the same key.
2. WHEN a `changelog-types` entry maps a type to a category name that does not exist in the default Keep a Changelog sections, THE Changelog_Generator SHALL create a new section with that category name in the changelog output.
3. WHEN a `changelog-types` entry maps a new type key that is not in the default mapping, THE Type_Resolver SHALL add that type to the resolved mapping.
4. THE Type_Resolver SHALL accept category values that match one of the standard Keep a Changelog section names (Added, Changed, Deprecated, Removed, Fixed, Security) or any custom string.

### Requirement 3: Exclude Types

**User Story:** As a developer, I want to exclude specific commit types from appearing in the changelog, so that internal or non-user-facing changes are omitted.

#### Acceptance Criteria

1. WHEN an `exclude-types` list is present in the config file, THE Type_Resolver SHALL remove each listed type from the resolved mapping.
2. WHEN a type appears in both `changelog-types` and `exclude-types`, THE Type_Resolver SHALL exclude that type from the resolved mapping.
3. WHEN a commit has a type that matches an excluded type, THE Changelog_Generator SHALL not include that commit in any changelog section.

### Requirement 4: Precedence Order

**User Story:** As a developer, I want a clear precedence order for type configuration, so that I can predictably override defaults at different levels.

#### Acceptance Criteria

1. THE Type_Resolver SHALL apply configuration in the following order: default mapping first, then config file overrides, then CLI input options.
2. WHEN a CLI option specifies a type mapping, THE Type_Resolver SHALL use the CLI value over both the config file and default values for that type.
3. WHEN a config file specifies a type mapping, THE Type_Resolver SHALL use the config file value over the default value for that type.

### Requirement 5: Check Command Integration

**User Story:** As a developer, I want the `ship check` command to use the resolved type mappings when validating commits, so that the check output reflects my configured changelog types.

#### Acceptance Criteria

1. THE Check_Command SHALL use the resolved type mapping from the Type_Resolver to determine which commit types are considered wanted.
2. WHEN a commit matches a type in the resolved mapping, THE Check_Command SHALL report that commit as a wanted commit that will appear in the changelog.
3. WHEN a commit is a valid conventional commit but its type is not in the resolved mapping and is not in the excluded types list, THE Check_Command SHALL report that commit as ignored.
4. WHEN a commit does not conform to the conventional commit format, THE Check_Command SHALL report that commit as a violation.
5. THE Check_Command SHALL display a summary containing the count of wanted commits, ignored commits, and violations.

### Requirement 6: Type Resolver as Shared Component

**User Story:** As a maintainer, I want the type resolution logic to be a single shared component, so that the changelog generator and check command always use the same resolved mapping.

#### Acceptance Criteria

1. THE Type_Resolver SHALL be a single component used by both the Changelog_Generator and the Check_Command.
2. WHEN the resolved mapping changes due to configuration, THE Changelog_Generator and THE Check_Command SHALL both reflect the updated mapping without separate configuration.
