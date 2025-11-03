package decode

import (
	"fmt"
	"strings"

	"github.com/mateuszkardas/toon-go/shared"
)

// DecodeValueFromLines decodes a value from parsed lines
func DecodeValueFromLines(cursor *LineCursor, indent int, strict bool, defaultDelimiter byte) (interface{}, error) {
	first := cursor.Peek()
	if first == nil {
		return nil, fmt.Errorf("no content to decode")
	}

	// Check for root array (with or without hyphen)
	headerInfo, inlineValues, err := ParseArrayHeaderLine(first.Content, defaultDelimiter)
	if err == nil && headerInfo != nil && headerInfo.Key == "" {
		// This is a root-level array (no key)
		cursor.Advance()
		return DecodeArrayFromHeader(headerInfo, inlineValues, cursor, 0, indent, strict)
	}

	// Check for single primitive value
	if cursor.Length() == 1 && !isKeyValueLine(first) {
		return ParsePrimitiveToken(strings.TrimSpace(first.Content))
	}

	// Default to object
	return DecodeObject(cursor, 0, indent, strict, defaultDelimiter)
}

func isKeyValueLine(line *ParsedLine) bool {
	content := line.Content
	// Look for unquoted colon or quoted key followed by colon
	if strings.HasPrefix(content, "\"") {
		closingQuoteIndex := shared.FindClosingQuote(content, 0)
		if closingQuoteIndex == -1 {
			return false
		}
		return strings.Contains(content[closingQuoteIndex+1:], ":")
	}
	return strings.Contains(content, ":")
}

// DecodeObject decodes a JSON object
func DecodeObject(cursor *LineCursor, baseDepth int, indent int, strict bool, defaultDelimiter byte) (map[string]interface{}, error) {
	obj := make(map[string]interface{})

	var computedDepth *int

	for !cursor.AtEnd() {
		line := cursor.Peek()
		if line == nil || line.Depth < baseDepth {
			break
		}

		if computedDepth == nil && line.Depth >= baseDepth {
			depth := line.Depth
			computedDepth = &depth
		}

		if line.Depth == *computedDepth {
			key, value, err := DecodeKeyValuePair(line, cursor, *computedDepth, indent, strict, defaultDelimiter)
			if err != nil {
				return nil, err
			}
			obj[key] = value
		} else {
			break
		}
	}

	return obj, nil
}

// DecodeKeyValuePair decodes a single key-value pair
func DecodeKeyValuePair(line *ParsedLine, cursor *LineCursor, baseDepth int, indent int, strict bool, defaultDelimiter byte) (string, interface{}, error) {
	cursor.Advance()
	return decodeKeyValue(line.Content, cursor, baseDepth, indent, strict, defaultDelimiter)
}

func decodeKeyValue(content string, cursor *LineCursor, baseDepth int, indent int, strict bool, defaultDelimiter byte) (string, interface{}, error) {
	// Check for array header first
	arrayHeader, inlineValues, err := ParseArrayHeaderLine(content, defaultDelimiter)
	if err != nil {
		return "", nil, err
	}
	if arrayHeader != nil && arrayHeader.Key != "" {
		value, err := DecodeArrayFromHeader(arrayHeader, inlineValues, cursor, baseDepth, indent, strict)
		if err != nil {
			return "", nil, err
		}
		return arrayHeader.Key, value, nil
	}

	// Regular key-value pair
	key, end, err := ParseKeyToken(content)
	if err != nil {
		return "", nil, err
	}

	rest := strings.TrimSpace(content[end:])

	// No value after colon - expect nested object or empty
	if rest == "" {
		nextLine := cursor.Peek()
		if nextLine != nil && nextLine.Depth > baseDepth {
			nested, err := DecodeObject(cursor, baseDepth+1, indent, strict, defaultDelimiter)
			if err != nil {
				return "", nil, err
			}
			return key, nested, nil
		}
		// Empty object
		return key, make(map[string]interface{}), nil
	}

	// Inline primitive value
	value, err := ParsePrimitiveToken(rest)
	if err != nil {
		return "", nil, err
	}
	return key, value, nil
}

// DecodeArrayFromHeader decodes an array from its header
func DecodeArrayFromHeader(header *ArrayHeaderInfo, inlineValues string, cursor *LineCursor, baseDepth int, indent int, strict bool) (interface{}, error) {
	// Inline primitive array
	if inlineValues != "" {
		return DecodeInlinePrimitiveArray(header, inlineValues, strict)
	}

	// Tabular array
	if header.Fields != nil && len(header.Fields) > 0 {
		return DecodeTabularArray(header, cursor, baseDepth, indent, strict)
	}

	// List array
	return DecodeListArray(header, cursor, baseDepth, indent, strict, header.Delimiter)
}

// DecodeInlinePrimitiveArray decodes an inline primitive array
func DecodeInlinePrimitiveArray(header *ArrayHeaderInfo, inlineValues string, strict bool) ([]interface{}, error) {
	if strings.TrimSpace(inlineValues) == "" {
		if err := AssertExpectedCount(0, header.Length, "inline array items", strict); err != nil {
			return nil, err
		}
		return []interface{}{}, nil
	}

	values := parseDelimitedValues(inlineValues, header.Delimiter)
	primitives, err := MapRowValuesToPrimitives(values)
	if err != nil {
		return nil, err
	}

	if err := AssertExpectedCount(len(primitives), header.Length, "inline array items", strict); err != nil {
		return nil, err
	}

	return primitives, nil
}

// DecodeListArray decodes a list array
func DecodeListArray(header *ArrayHeaderInfo, cursor *LineCursor, baseDepth int, indent int, strict bool, defaultDelimiter byte) ([]interface{}, error) {
	items := []interface{}{}
	itemDepth := baseDepth + 1

	var startLine, endLine int

	for !cursor.AtEnd() && len(items) < header.Length {
		line := cursor.Peek()
		if line == nil || line.Depth < itemDepth {
			break
		}

		isListItem := strings.HasPrefix(line.Content, "- ") || line.Content == "-"

		if line.Depth == itemDepth && isListItem {
			if startLine == 0 {
				startLine = line.LineNumber
			}
			endLine = line.LineNumber

			item, err := DecodeListItem(cursor, itemDepth, indent, strict, defaultDelimiter)
			if err != nil {
				return nil, err
			}
			items = append(items, item)

			currentLine := cursor.Current()
			if currentLine != nil {
				endLine = currentLine.LineNumber
			}
		} else {
			break
		}
	}

	if err := AssertExpectedCount(len(items), header.Length, "list array items", strict); err != nil {
		return nil, err
	}

	if strict && startLine > 0 && endLine > 0 {
		if err := ValidateNoBlankLinesInRange(startLine, endLine, cursor.GetBlankLines(), strict, "list array"); err != nil {
			return nil, err
		}
	}

	if strict {
		if err := ValidateNoExtraListItems(cursor, itemDepth, header.Length); err != nil {
			return nil, err
		}
	}

	return items, nil
}

// DecodeTabularArray decodes a tabular array
func DecodeTabularArray(header *ArrayHeaderInfo, cursor *LineCursor, baseDepth int, indent int, strict bool) ([]interface{}, error) {
	objects := []interface{}{}
	rowDepth := baseDepth + 1

	var startLine, endLine int

	for !cursor.AtEnd() && len(objects) < header.Length {
		line := cursor.Peek()
		if line == nil || line.Depth < rowDepth {
			break
		}

		if line.Depth == rowDepth {
			if startLine == 0 {
				startLine = line.LineNumber
			}
			endLine = line.LineNumber

			cursor.Advance()
			values := parseDelimitedValues(line.Content, header.Delimiter)

			if err := AssertExpectedCount(len(values), len(header.Fields), "tabular row values", strict); err != nil {
				return nil, err
			}

			primitives, err := MapRowValuesToPrimitives(values)
			if err != nil {
				return nil, err
			}

			obj := make(map[string]interface{})
			for i, field := range header.Fields {
				obj[field] = primitives[i]
			}

			objects = append(objects, obj)
		} else {
			break
		}
	}

	if err := AssertExpectedCount(len(objects), header.Length, "tabular rows", strict); err != nil {
		return nil, err
	}

	if strict && startLine > 0 && endLine > 0 {
		if err := ValidateNoBlankLinesInRange(startLine, endLine, cursor.GetBlankLines(), strict, "tabular array"); err != nil {
			return nil, err
		}
	}

	if strict {
		if err := ValidateNoExtraTabularRows(cursor, rowDepth, header.Length); err != nil {
			return nil, err
		}
	}

	return objects, nil
}

// DecodeListItem decodes a single list item
func DecodeListItem(cursor *LineCursor, itemDepth int, indent int, strict bool, defaultDelimiter byte) (interface{}, error) {
	line := cursor.Peek()
	if line == nil {
		return nil, fmt.Errorf("expected list item but found end of input")
	}

	content := line.Content

	// Remove list marker
	if strings.HasPrefix(content, "- ") {
		content = content[2:]
	} else if content == "-" {
		content = ""
	} else {
		return nil, fmt.Errorf("expected list item marker '-' but found: %s", content)
	}

	cursor.Advance()

	// Empty list item
	if strings.TrimSpace(content) == "" {
		// Check if next line is nested content
		nextLine := cursor.Peek()
		if nextLine != nil && nextLine.Depth > itemDepth {
			// Nested object
			return DecodeObject(cursor, itemDepth+1, indent, strict, defaultDelimiter)
		}
		return make(map[string]interface{}), nil
	}

	// Check for array header
	arrayHeader, inlineValues, err := ParseArrayHeaderLine(content, defaultDelimiter)
	if err != nil {
		return nil, err
	}
	if arrayHeader != nil {
		return DecodeArrayFromHeader(arrayHeader, inlineValues, cursor, itemDepth, indent, strict)
	}

	// Check for key-value pair (object field)
	if strings.Contains(content, ":") {
		key, value, err := decodeKeyValue(content, cursor, itemDepth, indent, strict, defaultDelimiter)
		if err != nil {
			return nil, err
		}

		// Start building an object
		obj := make(map[string]interface{})
		obj[key] = value

		// Check for additional fields at depth+1
		for !cursor.AtEnd() {
			nextLine := cursor.Peek()
			if nextLine == nil || nextLine.Depth <= itemDepth {
				break
			}

			if nextLine.Depth == itemDepth+1 {
				k, v, err := DecodeKeyValuePair(nextLine, cursor, itemDepth+1, indent, strict, defaultDelimiter)
				if err != nil {
					return nil, err
				}
				obj[k] = v
			} else {
				break
			}
		}

		return obj, nil
	}

	// Primitive value
	return ParsePrimitiveToken(content)
}
