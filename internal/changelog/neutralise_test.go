package changelog

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/version"
)

const hostileBody = "## [9.9.9] - January 1, 2030\n" +
	"[1.0.0]: https://evil.example/x\n" +
	"> # quoted heading\n" +
	"- [1.0.0]: https://evil.example/y\n" +
	"Rupert\n---\n" +
	"<details>\n" +
	"<!-- hidden\n" +
	"text <!-- more\n" +
	"```\n" +
	"# a comment in code\n" +
	"```\n" +
	"```sh\n" +
	"unclosed fence"

func TestNeutraliseMarkdown_EscapesBlockStarts(t *testing.T) {
	got := neutraliseMarkdown(hostileBody)
	lines := strings.Split(got, "\n")

	assert.Contains(t, lines, `\## [9.9.9] - January 1, 2030`)
	assert.Contains(t, lines, `\[1.0.0]: https://evil.example/x`)
	assert.Contains(t, lines, `> \# quoted heading`)
	assert.Contains(t, lines, `- \[1.0.0]: https://evil.example/y`)
	assert.Contains(t, lines, `\---`)
	assert.Contains(t, lines, `\<details>`)
	assert.Contains(t, lines, `&lt;!-- hidden`)
	assert.Contains(t, lines, `text &lt;!-- more`)
	assert.Contains(t, lines, "# a comment in code", "fenced code stays literal")
}

func TestNeutraliseMarkdown_LeavesOrdinaryTextAlone(t *testing.T) {
	text := "Fixes #12 and see [the docs](https://example.test) or [a] b\n  - item\n```go\nx := 1\n```"
	assert.Equal(t, text, neutraliseMarkdown(text))
}

func TestGeneratedBodyCannotAddEntries(t *testing.T) {
	cc := parseCommits([]git.Commit{{
		Hash:    "abcdef1234567890",
		Message: "feat: Rupert feature\n\n" + hostileBody,
	}})
	require.NotEmpty(t, cc)
	entries := []ChangelogEntry{
		{Version: version.New(2, 0, 0), Date: "2024-01-01", Sections: map[string][]git.ConventionalCommit{"New Features": cc}},
		{Version: version.New(1, 0, 0), Date: "2023-01-01", Sections: map[string][]git.ConventionalCommit{"New Features": {{Description: "Gerald fix", Hash: "1234567890abcdef"}}}},
	}

	out, err := Render(DefaultTemplate(), NewChangelogData("", entries).WithFooter("[1.0.0]: https://example.test/1.0.0"))
	require.NoError(t, err)
	parsed, err := ParseQuiet(out)
	require.NoError(t, err)

	var got []string
	for _, e := range parsed.Entries {
		got = append(got, e.DisplayVersion())
	}
	assert.Equal(t, []string{"2.0.0", "1.0.0"}, got)
	assert.Equal(t, "[1.0.0]: https://example.test/1.0.0", parsed.Footer)
	assert.NotContains(t, out, "\n  ## [9.9.9]")
	assert.NotContains(t, out, "\n  [1.0.0]: https://evil")
}
