package changelog

import (
	"fmt"
	"sort"
	"strings"

	"ship/internal/git"
)

// FormatMarkdown formats changelog entries as markdown
func FormatMarkdown(entries []ChangelogEntry) string {
	var sb strings.Builder

	sb.WriteString("# Changelog\n\n")
	sb.WriteString("All notable changes to this project will be documented in this file.\n\n")
	sb.WriteString("The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),\n")
	sb.WriteString("and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).\n\n")

	// Sort entries by version (newest first)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Version.IsGreaterThan(entries[j].Version)
	})

	for _, entry := range entries {
		sb.WriteString(formatEntry(entry))
		sb.WriteString("\n")
	}

	return sb.String()
}

// formatEntry formats a single changelog entry
func formatEntry(entry ChangelogEntry) string {
	var sb strings.Builder

	// Version header
	sb.WriteString(fmt.Sprintf("## [%s] - %s\n\n", entry.Version.VersionString(), entry.Date))

	// Added (for new features)
	if len(entry.Added) > 0 {
		sb.WriteString("### Added\n\n")
		for _, commit := range entry.Added {
			sb.WriteString(formatCommit(commit))
		}
		sb.WriteString("\n")
	}

	// Changed (for changes in existing functionality)
	if len(entry.Changed) > 0 {
		sb.WriteString("### Changed\n\n")
		for _, commit := range entry.Changed {
			sb.WriteString(formatCommit(commit))
		}
		sb.WriteString("\n")
	}

	// Deprecated (for soon-to-be removed features)
	if len(entry.Deprecated) > 0 {
		sb.WriteString("### Deprecated\n\n")
		for _, commit := range entry.Deprecated {
			sb.WriteString(formatCommit(commit))
		}
		sb.WriteString("\n")
	}

	// Removed (for now removed features)
	if len(entry.Removed) > 0 {
		sb.WriteString("### Removed\n\n")
		for _, commit := range entry.Removed {
			sb.WriteString(formatCommit(commit))
		}
		sb.WriteString("\n")
	}

	// Fixed (for bug fixes)
	if len(entry.Fixed) > 0 {
		sb.WriteString("### Fixed\n\n")
		for _, commit := range entry.Fixed {
			sb.WriteString(formatCommit(commit))
		}
		sb.WriteString("\n")
	}

	// Security (for security improvements)
	if len(entry.Security) > 0 {
		sb.WriteString("### Security\n\n")
		for _, commit := range entry.Security {
			sb.WriteString(formatCommit(commit))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// formatCommit formats a single commit for the changelog
func formatCommit(commit git.ConventionalCommit) string {
	var sb strings.Builder

	// Format: - **scope**: description (hash)
	sb.WriteString("- ")

	if commit.Scope != "" {
		sb.WriteString(fmt.Sprintf("**%s**: ", commit.Scope))
	}

	sb.WriteString(commit.Description)

	if commit.Hash != "" {
		sb.WriteString(fmt.Sprintf(" ([%s](#/%s))", commit.Hash[:8], commit.Hash))
	}

	sb.WriteString("\n")

	// Add body if present
	if commit.Body != "" {
		// Indent body content
		bodyLines := strings.Split(commit.Body, "\n")
		for _, line := range bodyLines {
			if strings.TrimSpace(line) != "" {
				sb.WriteString(fmt.Sprintf("  %s\n", line))
			}
		}
	}

	return sb.String()
}
