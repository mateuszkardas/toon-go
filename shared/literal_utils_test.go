package shared

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsNumericLiteral(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"integer", "42", true},
		{"negative", "-42", true},
		{"float", "3.14", true},
		{"scientific", "1e10", true},
		{"negative float", "-3.14", true},
		{"zero", "0", true},
		{"not a number", "abc", false},
		{"empty", "", false},
		{"with letters", "12abc", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsNumericLiteral(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsBooleanOrNullLiteral(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"true", "true", true},
		{"false", "false", true},
		{"null", "null", true},
		{"True", "True", false},
		{"FALSE", "FALSE", false},
		{"nil", "nil", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsBooleanOrNullLiteral(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestParseLiteral(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected interface{}
	}{
		{"null", "null", nil},
		{"true", "true", true},
		{"false", "false", false},
		{"integer", "42", int64(42)},
		{"float", "3.14", 3.14},
		{"string", "hello", "hello"},
		{"with spaces", "  hello  ", "hello"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ParseLiteral(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
