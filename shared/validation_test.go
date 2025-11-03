package shared

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsSafeUnquoted(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		delimiter byte
		expected  bool
	}{
		{"simple string", "hello", ',', true},
		{"with number", "test123", ',', true},
		{"with underscore", "test_value", ',', true},
		{"empty string", "", ',', false},
		{"null literal", "null", ',', false},
		{"true literal", "true", ',', false},
		{"false literal", "false", ',', false},
		{"with comma", "hello,world", ',', false},
		{"with colon", "hello:world", ',', false},
		{"with bracket", "hello[world", ',', false},
		{"with brace", "hello{world", ',', false},
		{"with quote", `hello"world`, ',', false},
		{"with newline", "hello\nworld", ',', false},
		{"leading space", " hello", ',', false},
		{"trailing space", "hello ", ',', false},
		{"with hyphen", "test-value", ',', false},
		{"with hash", "test#value", ',', false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsSafeUnquoted(tt.value, tt.delimiter)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsValidUnquotedKey(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		expected bool
	}{
		{"simple key", "name", true},
		{"with number", "name123", true},
		{"with underscore", "user_name", true},
		{"empty", "", false},
		{"with colon", "user:name", false},
		{"with comma", "user,name", false},
		{"with bracket", "user[0]", false},
		{"with brace", "user{id}", false},
		{"with quote", `user"name`, false},
		{"leading space", " name", false},
		{"trailing space", "name ", false},
		{"with hyphen", "user-name", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidUnquotedKey(tt.key)
			assert.Equal(t, tt.expected, result)
		})
	}
}
