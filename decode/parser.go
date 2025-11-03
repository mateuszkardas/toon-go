package decode

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mateuszkardas/toon-go/shared"
)

// ArrayHeaderInfo contains information parsed from an array header
type ArrayHeaderInfo struct {
	Key             string
	Length          int
	Delimiter       byte
	Fields          []string
	HasLengthMarker bool
}

// ParseArrayHeaderLine parses an array header line
func ParseArrayHeaderLine(content string, defaultDelimiter byte) (*ArrayHeaderInfo, string, error) {
	trimmed := strings.TrimLeft(content, " ")

	// Find the bracket segment
	bracketStart := -1

	// For quoted keys, find bracket after closing quote
	if strings.HasPrefix(trimmed, "\"") {
		closingQuoteIndex := shared.FindClosingQuote(trimmed, 0)
		if closingQuoteIndex == -1 {
			return nil, "", nil
		}

		afterQuote := trimmed[closingQuoteIndex+1:]
		if !strings.HasPrefix(afterQuote, "[") {
			return nil, "", nil
		}

		leadingWhitespace := len(content) - len(trimmed)
		keyEndIndex := leadingWhitespace + closingQuoteIndex + 1
		bracketStart = strings.Index(content[keyEndIndex:], "[")
		if bracketStart != -1 {
			bracketStart += keyEndIndex
		}
	} else {
		bracketStart = strings.Index(content, "[")
	}

	if bracketStart == -1 {
		return nil, "", nil
	}

	bracketEnd := strings.Index(content[bracketStart:], "]")
	if bracketEnd == -1 {
		return nil, "", nil
	}
	bracketEnd += bracketStart

	// Find the colon
	colonIndex := bracketEnd + 1
	braceEnd := colonIndex

	// Check for fields segment
	braceStart := strings.Index(content[bracketEnd:], "{")
	if braceStart != -1 {
		braceStart += bracketEnd
		colonIdx := strings.Index(content[bracketEnd:], ":")
		if colonIdx != -1 {
			colonIdx += bracketEnd
			if braceStart < colonIdx {
				foundBraceEnd := strings.Index(content[braceStart:], "}")
				if foundBraceEnd != -1 {
					braceEnd = braceStart + foundBraceEnd + 1
				}
			}
		}
	}

	colonIndex = strings.Index(content[max(bracketEnd, braceEnd):], ":")
	if colonIndex == -1 {
		return nil, "", nil
	}
	colonIndex += max(bracketEnd, braceEnd)

	// Extract key
	var key string
	if bracketStart > 0 {
		rawKey := strings.TrimSpace(content[:bracketStart])
		if strings.HasPrefix(rawKey, "\"") {
			parsed, err := ParseStringLiteral(rawKey)
			if err != nil {
				return nil, "", err
			}
			key = parsed
		} else {
			key = rawKey
		}
	}

	afterColon := strings.TrimSpace(content[colonIndex+1:])

	bracketContent := content[bracketStart+1 : bracketEnd]

	// Parse bracket segment
	length, delimiter, hasLengthMarker, err := parseBracketSegment(bracketContent, defaultDelimiter)
	if err != nil {
		return nil, "", err
	}

	// Check for fields
	var fields []string
	if braceStart != -1 && braceStart < colonIndex {
		foundBraceEnd := strings.Index(content[braceStart:], "}")
		if foundBraceEnd != -1 {
			foundBraceEnd += braceStart
			if foundBraceEnd < colonIndex {
				fieldsContent := content[braceStart+1 : foundBraceEnd]
				fieldValues := parseDelimitedValues(fieldsContent, delimiter)
				fields = make([]string, len(fieldValues))
				for i, field := range fieldValues {
					trimmedField := strings.TrimSpace(field)
					parsed, err := ParseStringLiteral(trimmedField)
					if err != nil {
						return nil, "", err
					}
					fields[i] = parsed
				}
			}
		}
	}

	headerInfo := &ArrayHeaderInfo{
		Key:             key,
		Length:          length,
		Delimiter:       delimiter,
		Fields:          fields,
		HasLengthMarker: hasLengthMarker,
	}

	return headerInfo, afterColon, nil
}

func parseBracketSegment(seg string, defaultDelimiter byte) (int, byte, bool, error) {
	hasLengthMarker := false
	content := seg

	// Check for length marker
	if strings.HasPrefix(content, "#") {
		hasLengthMarker = true
		content = content[1:]
	}

	// Check for delimiter suffix
	delimiter := defaultDelimiter
	if strings.HasSuffix(content, "\t") {
		delimiter = '\t'
		content = content[:len(content)-1]
	} else if strings.HasSuffix(content, "|") {
		delimiter = '|'
		content = content[:len(content)-1]
	}

	length, err := strconv.Atoi(content)
	if err != nil {
		return 0, 0, false, fmt.Errorf("invalid array length: %s", seg)
	}

	return length, delimiter, hasLengthMarker, nil
}

func parseDelimitedValues(input string, delimiter byte) []string {
	values := []string{}
	current := ""
	inQuotes := false

	for i := 0; i < len(input); i++ {
		char := input[i]

		if char == '\\' && i+1 < len(input) && inQuotes {
			current += string(char) + string(input[i+1])
			i++
			continue
		}

		if char == '"' {
			inQuotes = !inQuotes
			current += string(char)
			continue
		}

		if char == delimiter && !inQuotes {
			values = append(values, strings.TrimSpace(current))
			current = ""
			continue
		}

		current += string(char)
	}

	// Add last value
	if current != "" || len(values) > 0 {
		values = append(values, strings.TrimSpace(current))
	}

	return values
}

// ParsePrimitiveToken parses a primitive token
func ParsePrimitiveToken(token string) (interface{}, error) {
	trimmed := strings.TrimSpace(token)

	// Empty token
	if trimmed == "" {
		return "", nil
	}

	// Check for quoted string
	if strings.HasPrefix(trimmed, "\"") {
		return ParseStringLiteral(trimmed)
	}

	// Check for null
	if trimmed == "null" {
		return nil, nil
	}

	// Check for boolean
	if trimmed == "true" {
		return true, nil
	}
	if trimmed == "false" {
		return false, nil
	}

	// Try to parse as number
	if shared.IsNumericLiteral(trimmed) {
		// Try int first
		if !strings.Contains(trimmed, ".") && !strings.Contains(trimmed, "e") && !strings.Contains(trimmed, "E") {
			if val, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
				return val, nil
			}
		}
		// Try float
		if val, err := strconv.ParseFloat(trimmed, 64); err == nil {
			return val, nil
		}
	}

	// Return as unquoted string
	return trimmed, nil
}

// ParseStringLiteral parses a quoted or unquoted string literal
func ParseStringLiteral(s string) (string, error) {
	trimmed := strings.TrimSpace(s)

	// Check for quoted string
	if strings.HasPrefix(trimmed, "\"") {
		if len(trimmed) < 2 || !strings.HasSuffix(trimmed, "\"") {
			return "", fmt.Errorf("unclosed quoted string: %s", s)
		}
		// Remove quotes and unescape
		content := trimmed[1 : len(trimmed)-1]
		return shared.UnescapeString(content)
	}

	// Unquoted string
	return trimmed, nil
}

// ParseKeyToken parses a key token and returns the key and the position after the colon
func ParseKeyToken(content string) (string, int, error) {
	// Find the colon
	colonIndex := shared.FindUnquotedChar(content, ':', 0)
	if colonIndex == -1 {
		return "", 0, fmt.Errorf("missing colon in key-value pair")
	}

	keyPart := strings.TrimSpace(content[:colonIndex])
	key, err := ParseStringLiteral(keyPart)
	if err != nil {
		return "", 0, err
	}

	return key, colonIndex + 1, nil
}

// IsArrayHeaderAfterHyphen checks if content starts with a list item that contains an array header
func IsArrayHeaderAfterHyphen(content string) bool {
	if !strings.HasPrefix(content, "- ") && content != "-" {
		return false
	}

	// Remove the hyphen prefix
	rest := content[1:]
	if strings.HasPrefix(rest, " ") {
		rest = rest[1:]
	}

	// Check if it looks like an array header
	return strings.Contains(rest, "[") && strings.Contains(rest, "]") && strings.Contains(rest, ":")
}

// IsObjectFirstFieldAfterHyphen checks if content starts with a list item that contains an object field
func IsObjectFirstFieldAfterHyphen(content string) bool {
	if !strings.HasPrefix(content, "- ") && content != "-" {
		return false
	}

	rest := content[2:]
	return strings.Contains(rest, ":")
}

// MapRowValuesToPrimitives converts string values to primitives
func MapRowValuesToPrimitives(values []string) ([]interface{}, error) {
	primitives := make([]interface{}, len(values))
	for i, v := range values {
		parsed, err := ParsePrimitiveToken(v)
		if err != nil {
			return nil, err
		}
		primitives[i] = parsed
	}
	return primitives, nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
