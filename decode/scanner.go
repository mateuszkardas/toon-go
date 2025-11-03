package decode

import (
	"fmt"
	"strings"
)

// LineCursor provides cursor-based access to parsed lines
type LineCursor struct {
	lines      []ParsedLine
	index      int
	blankLines []BlankLineInfo
}

// ParsedLine represents a parsed line with depth information
type ParsedLine struct {
	Raw        string
	Depth      int
	Indent     int
	Content    string
	LineNumber int
}

// BlankLineInfo contains information about blank lines
type BlankLineInfo struct {
	LineNumber int
	Indent     int
	Depth      int
}

// ScanResult contains the result of scanning input
type ScanResult struct {
	Lines      []ParsedLine
	BlankLines []BlankLineInfo
}

// NewLineCursor creates a new LineCursor
func NewLineCursor(lines []ParsedLine, blankLines []BlankLineInfo) *LineCursor {
	return &LineCursor{
		lines:      lines,
		index:      0,
		blankLines: blankLines,
	}
}

// GetBlankLines returns the blank lines
func (c *LineCursor) GetBlankLines() []BlankLineInfo {
	return c.blankLines
}

// Peek returns the current line without advancing
func (c *LineCursor) Peek() *ParsedLine {
	if c.index >= len(c.lines) {
		return nil
	}
	return &c.lines[c.index]
}

// Next returns the current line and advances
func (c *LineCursor) Next() *ParsedLine {
	if c.index >= len(c.lines) {
		return nil
	}
	line := &c.lines[c.index]
	c.index++
	return line
}

// Current returns the previously consumed line
func (c *LineCursor) Current() *ParsedLine {
	if c.index == 0 {
		return nil
	}
	return &c.lines[c.index-1]
}

// Advance moves the cursor forward
func (c *LineCursor) Advance() {
	c.index++
}

// AtEnd checks if we've reached the end
func (c *LineCursor) AtEnd() bool {
	return c.index >= len(c.lines)
}

// Length returns the total number of lines
func (c *LineCursor) Length() int {
	return len(c.lines)
}

// ToParsedLines parses input text into lines with depth information
func ToParsedLines(source string, indentSize int, strict bool) (*ScanResult, error) {
	trimmed := strings.TrimSpace(source)
	if trimmed == "" {
		return &ScanResult{Lines: []ParsedLine{}, BlankLines: []BlankLineInfo{}}, nil
	}

	lines := strings.Split(source, "\n")
	parsed := make([]ParsedLine, 0)
	blankLines := make([]BlankLineInfo, 0)

	for i, raw := range lines {
		lineNumber := i + 1
		indent := 0

		// Count leading spaces
		for indent < len(raw) && raw[indent] == ' ' {
			indent++
		}

		content := raw[indent:]

		// Track blank lines
		if strings.TrimSpace(content) == "" {
			depth := computeDepthFromIndent(indent, indentSize)
			blankLines = append(blankLines, BlankLineInfo{
				LineNumber: lineNumber,
				Indent:     indent,
				Depth:      depth,
			})
			continue
		}

		depth := computeDepthFromIndent(indent, indentSize)

		// Strict mode validation
		if strict {
			// Check for tabs in leading whitespace
			wsEnd := 0
			for wsEnd < len(raw) && (raw[wsEnd] == ' ' || raw[wsEnd] == '\t') {
				wsEnd++
			}

			if strings.Contains(raw[:wsEnd], "\t") {
				return nil, fmt.Errorf("line %d: tabs are not allowed in indentation in strict mode", lineNumber)
			}

			// Check for exact multiples of indentSize
			if indent > 0 && indent%indentSize != 0 {
				return nil, fmt.Errorf("line %d: indentation must be exact multiple of %d, but found %d spaces", lineNumber, indentSize, indent)
			}
		}

		parsed = append(parsed, ParsedLine{
			Raw:        raw,
			Indent:     indent,
			Content:    content,
			Depth:      depth,
			LineNumber: lineNumber,
		})
	}

	return &ScanResult{Lines: parsed, BlankLines: blankLines}, nil
}

func computeDepthFromIndent(indentSpaces int, indentSize int) int {
	return indentSpaces / indentSize
}
