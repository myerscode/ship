package config

import (
	"bytes"
	"embed"
	"fmt"
	"strconv"
	"text/template"
)

//go:embed templates/*.yaml
var templateFS embed.FS

// RenderMinimalTemplate renders the minimal config template with git identity values from the repository at dir.
func RenderMinimalTemplate(dir string) (string, error) {
	return renderTemplate(dir, "templates/minimal.yaml")
}

// RenderFullTemplate renders the full config template with git identity values from the repository at dir.
func RenderFullTemplate(dir string) (string, error) {
	return renderTemplate(dir, "templates/full.yaml")
}

func renderTemplate(dir, name string) (string, error) {
	content, err := templateFS.ReadFile(name)
	if err != nil {
		return "", fmt.Errorf("failed to read template %s: %w", name, err)
	}

	tmpl, err := template.New(name).Funcs(template.FuncMap{"yaml": yamlQuote}).Parse(string(content))
	if err != nil {
		return "", fmt.Errorf("failed to parse template %s: %w", name, err)
	}

	data := GetDefaultCommitConfig(dir)

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to render template %s: %w", name, err)
	}

	return buf.String(), nil
}

// yamlQuote renders s as a double-quoted YAML scalar. Go's escapes (\n, \", \xNN, \uNNNN) are all valid YAML.
func yamlQuote(s string) string { return strconv.Quote(s) }
