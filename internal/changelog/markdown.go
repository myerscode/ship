package changelog

import "github.com/myerscode/ship/internal/support/config"

// sectionOrder defines the rendering order for changelog sections.
// Known sections render in this order; unknown sections are appended alphabetically.
var sectionOrder = func() []string {
	headers := make([]string, 0)
	headers = append(headers, "Breaking Changes")
	for _, ct := range config.DefaultChangelogTypes {
		headers = append(headers, ct.Header)
	}
	return headers
}()
