package shared

import (
	"fmt"
	"strings"
)

// EscapeString escapes special characters in a string for encoding
func EscapeString(value string) string {
	var result strings.Builder
	result.Grow(len(value) * 2) // Pre-allocate for efficiency

	for _, ch := range value {
		switch ch {
		case '\\':
			result.WriteString("\\\\")
		case '"':
			result.WriteString("\\\"")
		case '\n':
			result.WriteString("\\n")
		case '\r':
			result.WriteString("\\r")
		case '\t':
			result.WriteString("\\t")
		default:
			result.WriteRune(ch)
		}
	}

	return result.String()
}

// UnescapeString unescapes a string by processing escape sequences
func UnescapeString(value string) (string, error) {
	var result strings.Builder
	result.Grow(len(value))

	i := 0
	for i < len(value) {
		if value[i] == '\\' {
			if i+1 >= len(value) {
				return "", fmt.Errorf("invalid escape sequence: backslash at end of string")
			}

			next := value[i+1]
			switch next {
			case 'n':
				result.WriteByte('\n')
				i += 2
			case 't':
				result.WriteByte('\t')
				i += 2
			case 'r':
				result.WriteByte('\r')
				i += 2
			case '\\':
				result.WriteByte('\\')
				i += 2
			case '"':
				result.WriteByte('"')
				i += 2
			default:
				return "", fmt.Errorf("invalid escape sequence: \\%c", next)
			}
		} else {
			result.WriteByte(value[i])
			i++
		}
	}

	return result.String(), nil
}

// FindClosingQuote finds the index of the closing double quote in a string,
// accounting for escape sequences
func FindClosingQuote(content string, start int) int {
	i := start + 1
	for i < len(content) {
		if content[i] == '\\' && i+1 < len(content) {
			// Skip escaped character
			i += 2
			continue
		}
		if content[i] == '"' {
			return i
		}
		i++
	}
	return -1 // Not found
}

// FindUnquotedChar finds the index of a specific character outside of quoted sections
func FindUnquotedChar(content string, char byte, start int) int {
	inQuotes := false
	i := start

	for i < len(content) {
		if content[i] == '\\' && i+1 < len(content) && inQuotes {
			// Skip escaped character
			i += 2
			continue
		}

		if content[i] == '"' {
			inQuotes = !inQuotes
			i++
			continue
		}

		if content[i] == char && !inQuotes {
			return i
		}

		i++
	}

	return -1
}
