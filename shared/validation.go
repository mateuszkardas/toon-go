package shared

import (
	"strings"
	"unicode"
)

// IsSafeUnquoted checks if a string value can be safely written without quotes
func IsSafeUnquoted(value string, delimiter byte) bool {
	if len(value) == 0 {
		return false
	}

	// Check for reserved literals that must be quoted to avoid ambiguity
	if value == "null" || value == "true" || value == "false" {
		return false
	}

	// Check for structural characters that require quoting
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if ch == delimiter || ch == ':' || ch == '[' || ch == ']' ||
			ch == '{' || ch == '}' || ch == '"' || ch == '\\' ||
			ch == '\n' || ch == '\r' || ch == '\t' || ch == '#' || ch == '-' {
			return false
		}
	}

	// Check for leading/trailing whitespace
	if unicode.IsSpace(rune(value[0])) || unicode.IsSpace(rune(value[len(value)-1])) {
		return false
	}

	return true
}

// IsValidUnquotedKey checks if a key can be written without quotes
func IsValidUnquotedKey(key string) bool {
	if len(key) == 0 {
		return false
	}

	// Keys have similar rules to values but are even stricter
	// Check for structural characters
	for i := 0; i < len(key); i++ {
		ch := key[i]
		if ch == ':' || ch == '[' || ch == ']' || ch == '{' || ch == '}' ||
			ch == '"' || ch == '\\' || ch == '\n' || ch == '\r' || ch == '\t' ||
			ch == ',' || ch == '|' || ch == '#' || ch == '-' {
			return false
		}
	}

	// Check for leading/trailing whitespace
	trimmed := strings.TrimSpace(key)
	if trimmed != key {
		return false
	}

	return true
}
