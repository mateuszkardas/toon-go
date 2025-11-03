package shared

import (
	"strconv"
	"strings"
)

// IsNumericLiteral checks if a string represents a valid number
func IsNumericLiteral(s string) bool {
	if len(s) == 0 {
		return false
	}

	// Try parsing as float
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

// IsBooleanOrNullLiteral checks if a string is a boolean or null literal
func IsBooleanOrNullLiteral(s string) bool {
	return s == "true" || s == "false" || s == "null"
}

// ParseLiteral attempts to parse a string as a primitive value
func ParseLiteral(s string) interface{} {
	trimmed := strings.TrimSpace(s)

	// Check for null
	if trimmed == "null" {
		return nil
	}

	// Check for boolean
	if trimmed == "true" {
		return true
	}
	if trimmed == "false" {
		return false
	}

	// Try to parse as number
	if IsNumericLiteral(trimmed) {
		// Try int first
		if !strings.Contains(trimmed, ".") && !strings.Contains(trimmed, "e") && !strings.Contains(trimmed, "E") {
			if val, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
				return val
			}
		}
		// Try float
		if val, err := strconv.ParseFloat(trimmed, 64); err == nil {
			return val
		}
	}

	// Return as string (will need unescaping if quoted)
	return trimmed
}
