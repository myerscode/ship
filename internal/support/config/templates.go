package config

import (
	"bytes"
	"embed"
	"fmt"
	"text/template"
)

//go:embed templates/*.yaml
var templateFS embed.FS

// RenderMinimalTemplate renders the minimal config template with git identity values.
func RenderMinimalTemplate() (string, error) {
	return renderTemplate("templates/minimal.yaml")
}

// RenderFullTemplate renders the full config template with git identity values.
func RenderFullTemplate() (string, error) {
	return renderTemplate("templates/full.yaml")
}

func renderTemplate(name string) (string, error) {
	content, err := templateFS.ReadFile(name)
	if err != nil {
		return "", fmt.Errorf("failed to read template %s: %w", name, err)
	}

	tmpl, err := template.New(name).Parse(string(content))
	if err != nil {
		return "", fmt.Errorf("failed to parse template %s: %w", name, err)
	}

	data := GetDefaultCommitConfig()

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to render template %s: %w", name, err)
	}

	return buf.String(), nil
}
