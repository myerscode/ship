package format

import "fmt"

// Value formats a value for display, handling nil, empty string, and bool cases.
func Value(value any) string {
	if value == nil {
		return "<nil>"
	}

	switch v := value.(type) {
	case string:
		if v == "" {
			return `""`
		}
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", v)
	}
}
