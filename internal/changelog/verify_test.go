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
