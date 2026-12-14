package format

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValue(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected string
	}{
		{"nil", nil, "<nil>"},
		{"empty string", "", `""`},
		{"non-empty string", "hello", "hello"},
		{"bool true", true, "true"},
		{"bool false", false, "false"},
		{"integer", 42, "42"},
		{"slice", []string{"a", "b"}, "[a b]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, Value(tt.input))
		})
	}
}
