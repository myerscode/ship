package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func TestTemplates_DoNotSetGitCommitMessage(t *testing.T) {
	dir := repoWithIdentity(t, "Rupert", "rupert@example.com")
	for name, render := range map[string]func(string) (string, error){
		"minimal": RenderMinimalTemplate,
		"full":    RenderFullTemplate,
	} {
		t.Run(name, func(t *testing.T) {
			out, err := render(dir)
			require.NoError(t, err)

			var parsed map[string]any
			require.NoError(t, yaml.Unmarshal([]byte(out), &parsed))
			assert.NotContains(t, parsed, "git-commit-message")
		})
	}
}

func TestTemplates_HostileIdentityRoundTrips(t *testing.T) {
	hostile := "Rupert\"\npush: true #\\ \t\u00e9"
	dir := repoWithIdentity(t, hostile, "gerald@example.com")
	for name, render := range map[string]func(string) (string, error){
		"minimal": RenderMinimalTemplate,
		"full":    RenderFullTemplate,
	} {
		t.Run(name, func(t *testing.T) {
			out, err := render(dir)
			require.NoError(t, err)

			var parsed map[string]any
			require.NoError(t, yaml.Unmarshal([]byte(out), &parsed))
			assert.NotEqual(t, true, parsed["push"])
			assert.NotContains(t, parsed, "git-commit-user-name", "the identity is only a commented example")

			// Uncommenting the example gives back exactly the hostile value.
			uncommented := strings.Replace(out, "# git-commit-user-name: ", "git-commit-user-name: ", 1)
			var active map[string]any
			require.NoError(t, yaml.Unmarshal([]byte(uncommented), &active))
			assert.Equal(t, hostile, active["git-commit-user-name"])
		})
	}
}

func TestTemplates_NeverWriteAnActiveGitIdentity(t *testing.T) {
	dir := repoWithIdentity(t, "Rupert", "rupert@example.com")
	renders := map[string]func() (string, error){
		"minimal": func() (string, error) { return RenderMinimalTemplate(dir) },
		"full":    func() (string, error) { return RenderFullTemplate(dir) },
		"wizard": func() (string, error) {
			return RenderWizardTemplate(dir, WizardAnswers{Push: true, ReleaseCommit: true})
		},
	}
	for name, render := range renders {
		t.Run(name, func(t *testing.T) {
			out, err := render()
			require.NoError(t, err)

			var parsed map[string]any
			require.NoError(t, yaml.Unmarshal([]byte(out), &parsed))
			assert.NotContains(t, parsed, "git-commit-user-name")
			assert.NotContains(t, parsed, "git-commit-user-email")
			assert.Contains(t, out, "# git-commit-user-name: \"Rupert\"")
			assert.Contains(t, out, "git user.name")
		})
	}
}

func TestRenderWizardTemplate_WritesTheAnswers(t *testing.T) {
	dir := repoWithIdentity(t, "Gerald", "gerald@example.com")

	out, err := RenderWizardTemplate(dir, WizardAnswers{Push: true, AutoApprove: false, ReleaseCommit: true})

	require.NoError(t, err)
	var parsed map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, true, parsed["push"])
	assert.Equal(t, false, parsed["auto-approve"])
	assert.Equal(t, true, parsed["release-commit"])
}
