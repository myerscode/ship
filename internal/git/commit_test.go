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
