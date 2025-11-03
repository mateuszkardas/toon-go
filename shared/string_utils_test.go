package shared

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEscapeString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"no escape needed", "hello", "hello"},
		{"backslash", `hello\world`, `hello\\world`},
		{"double quote", `hello"world`, `hello\"world`},
		{"newline", "hello\nworld", `hello\nworld`},
		{"tab", "hello\tworld", `hello\tworld`},
		{"carriage return", "hello\rworld", `hello\rworld`},
		{"mixed", "line1\nline2\ttab", `line1\nline2\ttab`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EscapeString(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUnescapeString(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    string
		shouldError bool
	}{
		{"no escape", "hello", "hello", false},
		{"backslash", `hello\\world`, `hello\world`, false},
		{"double quote", `hello\"world`, `hello"world`, false},
		{"newline", `hello\nworld`, "hello\nworld", false},
		{"tab", `hello\tworld`, "hello\tworld", false},
		{"carriage return", `hello\rworld`, "hello\rworld", false},
		{"mixed", `line1\nline2\ttab`, "line1\nline2\ttab", false},
		{"invalid escape", `hello\xworld`, "", true},
		{"trailing backslash", `hello\`, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := UnescapeString(tt.input)
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestFindClosingQuote(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		start    int
		expected int
	}{
		{"simple", `"hello"`, 0, 6},
		{"with escape", `"hello\"world"`, 0, 13},
		{"no closing", `"hello`, 0, -1},
		{"multiple escapes", `"a\\b\"c"`, 0, 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindClosingQuote(tt.input, tt.start)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFindUnquotedChar(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		char     byte
		start    int
		expected int
	}{
		{"simple", "hello:world", ':', 0, 5},
		{"inside quotes", `"hello:world":value`, ':', 0, 13}, // Position after closing quote
		{"not found", "hello", ':', 0, -1},
		{"with escape", `"hello\":world":value`, ':', 0, 15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindUnquotedChar(tt.input, tt.char, tt.start)
			assert.Equal(t, tt.expected, result)
		})
	}
}
