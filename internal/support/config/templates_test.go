package config

import (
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
			assert.Equal(t, "Rupert", parsed["git-commit-user-name"])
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
			assert.Equal(t, hostile, parsed["git-commit-user-name"])
			assert.NotEqual(t, true, parsed["push"])
		})
	}
}
