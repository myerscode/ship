package changelog

import (
	"fmt"
	"sort"
	"strings"

	"ship/internal/git"
	"ship/internal/support/config"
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

// sectionOrder defines the rendering order for changelog sections.
// Known sections render in this order; unknown sections are appended alphabetically.
var sectionOrder = func() []string {
	headers := make([]string, 0)
	headers = append(headers, "Breaking Changes")
	for _, ct := range config.DefaultChangelogTypes {
		headers = append(headers, ct.Header)
	}
	return headers
}()

// formatEntry formats a single changelog entry
func formatEntry(entry ChangelogEntry) string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "## [%s] - %s\n\n", entry.Version.VersionString(), entry.Date)

	// Render sections in stable order
	rendered := make(map[string]bool)

	for _, header := range sectionOrder {
		commits, ok := entry.Sections[header]
		if !ok || len(commits) == 0 {
			continue
		}
		fmt.Fprintf(&sb, "### %s\n\n", header)
		for _, commit := range commits {
			sb.WriteString(formatCommit(commit))
		}
		sb.WriteString("\n")
		rendered[header] = true
	}

	// Render any remaining sections not in the default order (alphabetically)
	var extra []string
	for header := range entry.Sections {
		if !rendered[header] && len(entry.Sections[header]) > 0 {
			extra = append(extra, header)
		}
	}
	sort.Strings(extra)

	for _, header := range extra {
		fmt.Fprintf(&sb, "### %s\n\n", header)
		for _, commit := range entry.Sections[header] {
			sb.WriteString(formatCommit(commit))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// formatCommit formats a single commit for the changelog
func formatCommit(commit git.ConventionalCommit) string {
	var sb strings.Builder

	sb.WriteString("- ")

	if commit.Scope != "" {
		fmt.Fprintf(&sb, "**%s**: ", commit.Scope)
	}

	sb.WriteString(commit.Description)

	if len(commit.Hash) >= 8 {
		fmt.Fprintf(&sb, " ([%s](#/%s))", commit.Hash[:8], commit.Hash)
	} else if commit.Hash != "" {
		fmt.Fprintf(&sb, " ([%s](#/%s))", commit.Hash, commit.Hash)
	}

	sb.WriteString("\n")

	if commit.Body != "" {
		bodyLines := strings.Split(commit.Body, "\n")
		for _, line := range bodyLines {
			if strings.TrimSpace(line) != "" {
				fmt.Fprintf(&sb, "  %s\n", line)
			}
		}
	}

	return sb.String()
}
