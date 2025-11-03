package encode

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mateuszkardas/toon-go/shared"
)

// EncodePrimitive encodes a primitive value to string
func EncodePrimitive(value interface{}, delimiter byte) string {
	if value == nil {
		return "null"
	}

	switch v := value.(type) {
	case bool:
		if v {
			return "true"
		}
		return "false"

	case int:
		return strconv.Itoa(v)

	case int64:
		return strconv.FormatInt(v, 10)

	case uint64:
		return strconv.FormatUint(v, 10)

	case float64:
		return strconv.FormatFloat(v, 'g', -1, 64)

	case string:
		return EncodeStringLiteral(v, delimiter)

	default:
		return fmt.Sprintf("%v", v)
	}
}

// EncodeStringLiteral encodes a string, adding quotes if necessary
func EncodeStringLiteral(value string, delimiter byte) string {
	if shared.IsSafeUnquoted(value, delimiter) {
		return value
	}
	return fmt.Sprintf("\"%s\"", shared.EscapeString(value))
}

// EncodeKey encodes an object key, adding quotes if necessary
func EncodeKey(key string) string {
	if shared.IsValidUnquotedKey(key) {
		return key
	}
	return fmt.Sprintf("\"%s\"", shared.EscapeString(key))
}

// EncodeAndJoinPrimitives encodes and joins an array of primitives
func EncodeAndJoinPrimitives(values []interface{}, delimiter byte) string {
	encoded := make([]string, len(values))
	for i, v := range values {
		encoded[i] = EncodePrimitive(v, delimiter)
	}
	return strings.Join(encoded, string(delimiter))
}

// FormatHeader formats an array header line
func FormatHeader(length int, options HeaderOptions) string {
	var header strings.Builder

	if options.Key != "" {
		header.WriteString(EncodeKey(options.Key))
	}

	// Array length bracket
	header.WriteByte('[')
	if options.LengthMarker != "" {
		header.WriteString(options.LengthMarker)
	}
	header.WriteString(strconv.Itoa(length))

	// Add delimiter suffix if not default (comma)
	if options.Delimiter != ',' {
		header.WriteByte(options.Delimiter)
	}
	header.WriteByte(']')

	// Add fields if present
	if len(options.Fields) > 0 {
		header.WriteByte('{')
		for i, field := range options.Fields {
			if i > 0 {
				header.WriteByte(options.Delimiter)
			}
			header.WriteString(EncodeKey(field))
		}
		header.WriteByte('}')
	}

	header.WriteByte(':')

	return header.String()
}

// HeaderOptions configures header formatting
type HeaderOptions struct {
	Key          string
	Fields       []string
	Delimiter    byte
	LengthMarker string
}
