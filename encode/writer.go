package encode

import (
	"fmt"
	"strings"
)

// LineWriter is a helper for building indented TOON output
type LineWriter struct {
	lines            []string
	indentationString string
}

// NewLineWriter creates a new LineWriter with the specified indent size
func NewLineWriter(indentSize int) *LineWriter {
	return &LineWriter{
		lines:            make([]string, 0),
		indentationString: strings.Repeat(" ", indentSize),
	}
}

// Push adds a line with the specified depth
func (w *LineWriter) Push(depth int, content string) {
	indent := strings.Repeat(w.indentationString, depth)
	w.lines = append(w.lines, indent+content)
}

// PushListItem adds a list item line with the specified depth
func (w *LineWriter) PushListItem(depth int, content string) {
	w.Push(depth, fmt.Sprintf("- %s", content))
}

// String returns the final output as a string
func (w *LineWriter) String() string {
	return strings.Join(w.lines, "\n")
}
