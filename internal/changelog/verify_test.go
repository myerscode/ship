package changelog

import (
	"testing"
	"text/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerifyNoLoss_LinkedSevenCharHashWithoutRepositoryURL(t *testing.T) {
	in := "# Changelog\n\n## [0.8.0] - 2020-01-01\n\n### Fixes\n\n- Rupert fix ([abc1234](http://example.test/commit/abc1234))\n"
	parsed, err := Parse(in)
	require.NoError(t, err)
	out, err := Render(DefaultTemplate(), NewChangelogData(parsed.Header, parsed.Entries))
	require.NoError(t, err)
	assert.NoError(t, VerifyNoLoss(parsed, in, out))
}

func TestVerifyNoLoss_RefusesCustomTemplateDroppingFields(t *testing.T) {
	in := "## [1.0.0](https://example.test/c) - 2024-01-01 [YANKED]\n\n### Added\n\n- **api**: Rupert thing (abcdef12)\n"
	cases := map[string]struct{ tmpl, want string }{
		"date":   {"{{range .Entries}}## [{{.Version}}]({{.Link}}) {{.Suffix}}\n{{range .Sections}}### {{.Name}}\n{{range .Commits}}- **{{.Scope}}**: {{.Description}} ({{.Hash}})\n{{end}}{{end}}{{end}}", "date"},
		"link":   {"{{range .Entries}}## [{{.Version}}] - {{.Date}} {{.Suffix}}\n{{range .Sections}}### {{.Name}}\n{{range .Commits}}- **{{.Scope}}**: {{.Description}} ({{.Hash}})\n{{end}}{{end}}{{end}}", "link"},
		"suffix": {"{{range .Entries}}## [{{.Version}}]({{.Link}}) - {{.Date}}\n{{range .Sections}}### {{.Name}}\n{{range .Commits}}- **{{.Scope}}**: {{.Description}} ({{.Hash}})\n{{end}}{{end}}{{end}}", "suffix"},
		"scope":  {"{{range .Entries}}## [{{.Version}}]({{.Link}}) - {{.Date}} {{.Suffix}}\n{{range .Sections}}### {{.Name}}\n{{range .Commits}}- {{.Description}} ({{.Hash}})\n{{end}}{{end}}{{end}}", "scope"},
		"hash":   {"{{range .Entries}}## [{{.Version}}]({{.Link}}) - {{.Date}} {{.Suffix}}\n{{range .Sections}}### {{.Name}}\n{{range .Commits}}- **{{.Scope}}**: {{.Description}}\n{{end}}{{end}}{{end}}", "hash"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			parsed, err := Parse(in)
			require.NoError(t, err)
			tmpl, err := template.New("t").Funcs(templateFuncMap()).Parse(c.tmpl)
			require.NoError(t, err)
			out, err := Render(tmpl, NewChangelogData("", parsed.Entries))
			require.NoError(t, err)
			err = VerifyNoLoss(parsed, in, out)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.want)
		})
	}
}

func TestVerifyNoLoss_RefusalNamesVersionAndCommit(t *testing.T) {
	in := "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert thing (abcdef12)\n"
	parsed, err := Parse(in)
	require.NoError(t, err)
	tmpl, err := template.New("t").Funcs(templateFuncMap()).Parse("{{range .Entries}}## [{{.Version}}] - {{.Date}}\n{{range .Sections}}### {{.Name}}\n{{range .Commits}}- {{.Description}}\n{{end}}{{end}}{{end}}")
	require.NoError(t, err)
	out, err := Render(tmpl, NewChangelogData("", parsed.Entries))
	require.NoError(t, err)
	err = VerifyNoLoss(parsed, in, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Rupert thing")
	assert.Contains(t, err.Error(), "1.0.0")
}

func verifyRendered(t *testing.T, in string) error {
	t.Helper()
	parsed, err := Parse(in)
	require.NoError(t, err)
	out, err := Render(DefaultTemplate(), NewChangelogData(parsed.Header, parsed.Entries).WithFooter(parsed.Footer))
	require.NoError(t, err)
	return VerifyNoLoss(parsed, in, out)
}

func TestVerifyNoLoss_RefusesContentTheRendererMoves(t *testing.T) {
	cases := map[string]struct{ in, want string }{
		"paragraph under a section": {
			"## [1.0.0] - 2024-01-01\n\n### Added\n\nRupert wrote this paragraph.\n\n- Gerald\n", "line 5",
		},
		"comment split around a bullet": {
			"## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n<!--\n- Gerald\n-->\n", "line 7",
		},
		"section inside details": {
			"## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n\n<details>\n\n### Internal\n\n- Gerald\n\n</details>\n", "line 9",
		},
		"text after the footer": {
			"## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n\n[1.0.0]: https://example.test/1\n\nArthur's closing words.\n", "line 9",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			err := verifyRendered(t, c.in)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.want)
		})
	}
}

func TestVerifyNoLoss_AllowsPlainHTMLAndReorderedSections(t *testing.T) {
	in := "## [1.0.0] - 2024-01-01\n\nNotes <!-- inline -->.\n\n### Fixed\n\n- Gerald\n  <details>\n  <summary>more</summary>\n  text\n  </details>\n\n### Added\n\n- Rupert\n"
	assert.NoError(t, verifyRendered(t, in))
}

func TestVerifyNoLoss_RefusesBlocksTheRendererNestsIntoAnItem(t *testing.T) {
	cases := map[string]string{
		"ordered list":      "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n1. Gerald\n2. Arthur\n",
		"tab bullet":        "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n-\tGerald\n",
		"closing paragraph": "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n\n**Full Changelog**: https://example.test/compare\n\n## [0.9.0] - 2023-01-01\n",
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			err := verifyRendered(t, in)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "nested into that item")
		})
	}
}

func TestParse_LooseListParagraphKeepsItsBlankLine(t *testing.T) {
	in := "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n\n  Second paragraph.\n"
	cl, err := Parse(in)
	require.NoError(t, err)
	out := render(t, cl)
	assert.Contains(t, out, "- Rupert\n\n  Second paragraph.\n")
	assert.NoError(t, VerifyNoLoss(cl, in, out))
}

func TestVerifyNoLoss_RefusesHTMLBlocksSpanningItems(t *testing.T) {
	cases := map[string]string{
		"div after a bullet":   "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Zero\n<div align=\"center\">\n\n- One\n- Two\n\n</div>\n- Three\n",
		"table across bullets": "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Zero\n\n<table>\n\n- One\n\n</table>\n",
		"div around a section": "## [1.0.0] - 2024-01-01\n\n<div>\n\n### Added\n\n- Rupert\n\n</div>\n",
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			err := verifyRendered(t, in)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "raw HTML block")
		})
	}
}

func TestVerifyNoLoss_AllowsHTMLBlockInsideOneItem(t *testing.T) {
	in := "## [1.0.0] - 2024-01-01\n\n### Added\n\n- Rupert\n  <div align=\"center\">\n  Gerald\n  </div>\n- Arthur\n"
	assert.NoError(t, verifyRendered(t, in))
}

func TestVerifyNoLoss_RefusesTemplateDroppingLinksRefsAndDescriptionText(t *testing.T) {
	in := "## [1.0.0][release] - 2024-01-01\n\n### Added\n\n- Rupert bumps dep ([abc1234](https://github.com/o/r/commit/abc1234))\n- Gerald adds thing (abcdef12)\n\n[release]: https://example.test/r\n"
	cases := map[string]struct{ tmpl, want string }{
		"heading reference": {"{{range .Entries}}## [{{.Version}}] - {{.Date}}\n{{range .Sections}}### {{.Name}}\n{{range .Commits}}- {{.Description}} ({{.ShortHash}})\n{{end}}{{end}}{{end}}", "reference"},
		"commit link":       {"{{range .Entries}}## [{{.Version}}]{{.Ref}} - {{.Date}}\n{{range .Sections}}### {{.Name}}\n{{range .Commits}}- {{.Description}} ({{.ShortHash}})\n{{end}}{{end}}{{end}}", "abc1234"},
		"truncated text":    {"{{range .Entries}}## [{{.Version}}]{{.Ref}} - {{.Date}}\n{{range .Sections}}### {{.Name}}\n{{range .Commits}}- {{truncate 8 .Description}} ({{.ShortHash}})\n{{end}}{{end}}{{end}}", "description"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			parsed, err := Parse(in)
			require.NoError(t, err)
			tmpl, err := template.New("t").Funcs(templateFuncMap()).Parse(c.tmpl)
			require.NoError(t, err)
			out, err := Render(tmpl, NewChangelogData("", parsed.Entries).WithFooter(parsed.Footer))
			require.NoError(t, err)
			err = VerifyNoLoss(parsed, in, out)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.want)
		})
	}
}

func TestVerifyNoLoss_ReformattedDateSaysFormatDiffers(t *testing.T) {
	in := "## [1.0.0] - December 20, 2026\n\n### Added\n\n- Rupert\n"
	parsed, err := Parse(in)
	require.NoError(t, err)
	tmpl, err := template.New("t").Funcs(templateFuncMap()).Parse("{{range .Entries}}## [{{.Version}}] - {{dateFormat \"2006-01-02\" .Date}}\n{{range .Sections}}### {{.Name}}\n{{range .Commits}}- {{.Description}}\n{{end}}{{end}}{{end}}")
	require.NoError(t, err)
	out, err := Render(tmpl, NewChangelogData("", parsed.Entries))
	require.NoError(t, err)
	err = VerifyNoLoss(parsed, in, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "different format")
	assert.NotContains(t, err.Error(), "dropping")
}

func TestVerifyNoLoss_RefusesDuplicateSectionsAndMovedReferences(t *testing.T) {
	cases := map[string]struct{ in, want string }{
		"duplicate section":  {"## [1.0.0] - 2024-01-01\n\n### Added\n\n- One\n\n### Fixed\n\n- Gerald\n\n### Added\n\n- Two\n", `"Added" appears more than once`},
		"reference mid file": {"## [1.1.0] - 2024-02-01\n\n- Rupert\n\n[d]: https://example.test/docs\n\n## [1.0.0] - 2024-01-01\n\n- Gerald\n", "moved to the end"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			err := verifyRendered(t, c.in)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.want)
		})
	}
}

func TestVerifyNoLoss_RefusesTemplateDroppingEmptySection(t *testing.T) {
	in := "## [1.0.0] - 2024-01-01\n\n### Added\n\n### Fixed\n\n- Gerald\n"
	parsed, err := Parse(in)
	require.NoError(t, err)
	tmpl, err := template.New("t").Funcs(templateFuncMap()).Parse("{{range .Entries}}## [{{.Version}}] - {{.Date}}\n{{range .Sections}}{{if .Commits}}### {{.Name}}\n{{range .Commits}}- {{.Description}}\n{{end}}{{end}}{{end}}{{end}}")
	require.NoError(t, err)
	out, err := Render(tmpl, NewChangelogData("", parsed.Entries))
	require.NoError(t, err)
	err = VerifyNoLoss(parsed, in, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `"Added"`)
}

func TestVerifyNoLoss_KeepsBlankLinesBetweenFooterGroups(t *testing.T) {
	in := "## [1.0.0] - 2024-01-01\n\n- Rupert\n\n[1.0.0]: https://example.test/1\n\n[docs]: https://example.test/docs\n"
	parsed, err := Parse(in)
	require.NoError(t, err)
	out := render(t, parsed)
	assert.Contains(t, out, "[1.0.0]: https://example.test/1\n\n[docs]: https://example.test/docs\n")
	assert.NoError(t, VerifyNoLoss(parsed, in, out))
}
