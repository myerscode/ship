package git

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseConventionalCommit_ProseParagraphStaysInBody(t *testing.T) {
	tests := []struct {
		name, body, wantBody, wantFooter string
	}{
		{"note paragraph", "Adds the export command.\n\nNote: existing exports must be re-run by Gerald.",
			"Adds the export command.\n\nNote: existing exports must be re-run by Gerald.", ""},
		{"prose with a trailer line", "Adds it.\n\nExample: run it\nRefs: #4",
			"Adds it.\n\nExample: run it\nRefs: #4", ""},
		{"trailer block", "Adds it.\n\nRefs: #4\nCo-authored-by: Rupert <r@example.com>",
			"Adds it.", "Refs: #4\nCo-authored-by: Rupert <r@example.com>"},
		{"continuation line", "Adds it.\n\nBREAKING CHANGE: the api is gone\n  and so is the cli",
			"Adds it.", "BREAKING CHANGE: the api is gone\n  and so is the cli"},
		{"hash form", "Adds it.\n\nCloses #12", "Adds it.", "Closes #12"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseConventionalCommit(Commit{Message: "feat: add export", Body: tt.body})
			assert.Equal(t, tt.wantBody, got.Body)
			assert.Equal(t, tt.wantFooter, got.Footer)
		})
	}
}

func TestParseConventionalCommit_SubjectNeedsColonAndSpace(t *testing.T) {
	tests := []struct {
		subject   string
		valid     bool
		wantDescr string
	}{
		{"fix: Rupert's bug", true, "Rupert's bug"},
		{"fix(api)!: Gerald", true, "Gerald"},
		{"fix:   padded  ", true, "padded"},
		{"fix: windows line\r", true, "windows line"},
		{"fix:missing space", false, "fix:missing space"},
		{"feat:x", false, "feat:x"},
		{"feat: ", false, "feat: "},
		{"feat:\tx", false, "feat:\tx"},
	}
	for _, tt := range tests {
		t.Run(tt.subject, func(t *testing.T) {
			got := ParseConventionalCommit(Commit{Message: tt.subject})
			assert.Equal(t, tt.valid, got.Valid)
			assert.Equal(t, tt.wantDescr, got.Description)
		})
	}
}

func TestParseConventionalCommit_CRLFBody(t *testing.T) {
	got := ParseConventionalCommit(Commit{Message: "fix: tiny", Body: "Prose by Rupert.\r\n\r\nBREAKING CHANGE: gone\r\nRefs: #7\r\n"})

	assert.True(t, got.Breaking)
	assert.Equal(t, "Prose by Rupert.", got.Body)
	assert.Equal(t, "BREAKING CHANGE: gone\nRefs: #7", got.Footer)
}

func TestDetermineBumpType_UnmatchedTypesBumpPatch(t *testing.T) {
	chore := []ConventionalCommit{{Type: "chore"}, {Type: "docs"}}

	assert.Equal(t, "patch", DetermineBumpType(chore, nil, []string{"feat"}))
	assert.Equal(t, "minor", DetermineBumpType(append(chore, ConventionalCommit{Type: "FEAT"}), nil, []string{"feat"}))
	assert.Equal(t, "major", DetermineBumpType(append(chore, ConventionalCommit{Type: "feat", Breaking: true}), nil, []string{"feat"}))
}
