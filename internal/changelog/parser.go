package changelog

import (
	"bufio"
	"errors"
	"regexp"
	"strings"

	"ship/internal/git"
	"ship/internal/support/logger"
	"ship/internal/version"
)

// Changelog represents a fully parsed changelog file.
type Changelog struct {
	Header  string           // preamble text before first version entry
	Entries []ChangelogEntry // ordered newest-first
}

// Parser state machine states
type parserState int

const (
	stateStart       parserState = iota // reading header lines
	stateInEntry                        // captured version + date
	stateInSection                      // captured section name
	stateInItem                         // captured a list item
	stateInItemBody                     // continuation lines for an item
)

var (
	// versionHeadingRegex matches: ## [1.2.3] - January 2, 2025
	// Captures: version string, optional date string
	versionHeadingRegex = regexp.MustCompile(`^## \[([^\]]+)\]\s*(?:-\s*(.+))?$`)

	// scopeRegex matches: **scope**: rest of description
	scopeRegex = regexp.MustCompile(`^\*\*([^*]+)\*\*:\s*(.+)$`)

	// hashLinkRegex matches a trailing commit reference: ([abc12345](url)) or plain (abc12345)
	hashLinkRegex = regexp.MustCompile(`\s*\((?:\[([a-f0-9]+)\]\([^)]+\)|([a-f0-9]{7,40}))\)\s*$`)
)

// Parse parses a changelog markdown string into a structured Changelog.
// It is lenient: unknown lines are skipped, missing dates produce empty strings,
// and malformed version strings result in entries with nil Version fields.
// Returns an error for binary content (containing null bytes).
func Parse(content string) (*Changelog, error) {
	// Detect binary content (null bytes indicate non-text data)
	if strings.Contains(content, "\x00") {
		return nil, errors.New("content appears to be binary data, not a text changelog")
	}

	changelog := &Changelog{
		Entries: []ChangelogEntry{},
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	// Allow lines of any length (default token limit is 64KB).
	scanner.Buffer(make([]byte, 0, 64*1024), len(content)+1)
	state := stateStart

	var headerLines []string
	var currentEntry *ChangelogEntry
	var currentSection string
	var currentItem *git.ConventionalCommit
	var bodyLines []string

	// flushItem saves the current item (with any accumulated body) into the current section.
	flushItem := func() {
		if currentItem == nil {
			return
		}
		if len(bodyLines) > 0 {
			currentItem.Body = strings.Join(bodyLines, "\n")
			bodyLines = nil
		}
		if currentEntry != nil && currentSection != "" {
			currentEntry.Sections[currentSection] = append(currentEntry.Sections[currentSection], *currentItem)
		}
		currentItem = nil
	}

	// flushEntry saves the current entry into the changelog.
	flushEntry := func() {
		flushItem()
		if currentEntry != nil {
			changelog.Entries = append(changelog.Entries, *currentEntry)
			currentEntry = nil
		}
		currentSection = ""
	}

	for scanner.Scan() {
		line := scanner.Text()

		// Check for version heading: ## [...]
		if matches := versionHeadingRegex.FindStringSubmatch(line); matches != nil {
			// Flush any in-progress entry
			flushEntry()

			// If we were still in header state, finalise the header
			if state == stateStart {
				changelog.Header = strings.Join(headerLines, "\n")
				if len(headerLines) > 0 {
					changelog.Header += "\n"
				}
			}

			versionStr := matches[1]
			dateStr := ""
			if len(matches) > 2 {
				dateStr = strings.TrimSpace(matches[2])
			}

			entry := ChangelogEntry{
				Date:     dateStr,
				Sections: make(map[string][]git.ConventionalCommit),
			}

			// Parse version — "Unreleased" and other non-semver strings get nil Version
			if !strings.EqualFold(versionStr, "Unreleased") {
				v, err := version.Parse(versionStr)
				if err == nil {
					entry.Version = v
				} else {
					entry.Label = versionStr
					logger.Warn("keeping non-semver version heading as label", "version", versionStr, "error", err)
				}
			}

			currentEntry = &entry
			currentSection = ""
			state = stateInEntry
			continue
		}

		// Check for section heading: ### Section
		if strings.HasPrefix(line, "### ") {
			flushItem()
			sectionName := strings.TrimPrefix(line, "### ")
			sectionName = strings.TrimSpace(sectionName)
			if currentEntry != nil {
				currentSection = sectionName
				// Ensure the section exists in the map
				if _, ok := currentEntry.Sections[currentSection]; !ok {
					currentEntry.Sections[currentSection] = []git.ConventionalCommit{}
				}
			}
			state = stateInSection
			continue
		}

		// Check for list item: - description
		if strings.HasPrefix(line, "- ") && currentEntry != nil && currentSection != "" {
			flushItem()

			itemText := strings.TrimPrefix(line, "- ")
			commit := parseListItem(itemText)
			currentItem = &commit
			bodyLines = nil
			state = stateInItem
			continue
		}

		// Check for continuation line (body): two spaces prefix
		if strings.HasPrefix(line, "  ") && currentItem != nil {
			bodyText := strings.TrimPrefix(line, "  ")
			if strings.TrimSpace(bodyText) != "" {
				bodyLines = append(bodyLines, bodyText)
			}
			state = stateInItemBody
			continue
		}

		// Otherwise: accumulate as header (if in start state) or skip
		if state == stateStart {
			headerLines = append(headerLines, line)
		}
		// Lines in other states that don't match any pattern are ignored (lenient)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Flush anything remaining
	flushEntry()

	// If we never left the start state, the whole content is header
	if state == stateStart {
		changelog.Header = strings.Join(headerLines, "\n")
		if len(headerLines) > 0 {
			changelog.Header += "\n"
		}
	}

	return changelog, nil
}

// parseListItem extracts scope, hash, and description from a list item text.
// Expected patterns:
//   - **scope**: description ([hash](url))
//   - description ([hash](url))
//   - **scope**: description
//   - description
func parseListItem(text string) git.ConventionalCommit {
	commit := git.ConventionalCommit{}

	// Extract hash from trailing link pattern
	if matches := hashLinkRegex.FindStringSubmatch(text); matches != nil {
		commit.Hash = matches[1] + matches[2]
		// Remove the link from the text
		text = text[:hashLinkRegex.FindStringIndex(text)[0]]
		text = strings.TrimSpace(text)
	}

	// Extract scope from bold prefix pattern: **scope**: description
	if matches := scopeRegex.FindStringSubmatch(text); matches != nil {
		commit.Scope = matches[1]
		commit.Description = matches[2]
	} else {
		commit.Description = text
	}

	return commit
}
