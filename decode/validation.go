package decode

import (
	"fmt"
)

// AssertExpectedCount validates that the actual count matches the expected count
func AssertExpectedCount(actual, expected int, itemType string, strict bool) error {
	if strict && actual != expected {
		return fmt.Errorf("expected %d %s but found %d", expected, itemType, actual)
	}
	return nil
}

// ValidateNoBlankLinesInRange checks for blank lines within a range
func ValidateNoBlankLinesInRange(startLine, endLine int, blankLines []BlankLineInfo, strict bool, arrayType string) error {
	if !strict {
		return nil
	}

	for _, blank := range blankLines {
		if blank.LineNumber >= startLine && blank.LineNumber <= endLine {
			return fmt.Errorf("blank line %d found inside %s (lines %d-%d)", blank.LineNumber, arrayType, startLine, endLine)
		}
	}

	return nil
}

// ValidateNoExtraListItems checks for extra list items beyond expected count
func ValidateNoExtraListItems(cursor *LineCursor, itemDepth int, expectedCount int) error {
	line := cursor.Peek()
	if line != nil && line.Depth == itemDepth {
		content := line.Content
		if len(content) >= 2 && content[:2] == "- " || content == "-" {
			return fmt.Errorf("extra list items found: expected %d items", expectedCount)
		}
	}
	return nil
}

// ValidateNoExtraTabularRows checks for extra tabular rows beyond expected count
func ValidateNoExtraTabularRows(cursor *LineCursor, rowDepth int, expectedCount int) error {
	line := cursor.Peek()
	if line != nil && line.Depth == rowDepth {
		return fmt.Errorf("extra tabular rows found: expected %d rows", expectedCount)
	}
	return nil
}
