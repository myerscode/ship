package changelog

import (
	"slices"
	"sort"

	"github.com/myerscode/ship/internal/support/config"
)

// sectionOrder is the order built-in section headers render in: Breaking Changes,
// then the default type headers.
var sectionOrder = func() []string {
	headers := []string{"Breaking Changes"}
	for _, ct := range config.DefaultChangelogTypes {
		headers = append(headers, ct.Header)
	}
	return headers
}()

// orderedSectionNames returns the names in sections in render order: built-in
// headers first, then every other header (including ones set through
// changelog-types, which viper hands over unordered) alphabetically. Markdown
// and JSON output both use it so they list sections the same way.
func orderedSectionNames[T any](sections map[string][]T) []string {
	names := make([]string, 0, len(sections))
	for _, name := range sectionOrder {
		if _, ok := sections[name]; ok {
			names = append(names, name)
		}
	}
	var extra []string
	for name := range sections {
		if !slices.Contains(sectionOrder, name) {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	return append(names, extra...)
}
