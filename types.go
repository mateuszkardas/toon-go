package toon

// JsonValue represents any valid JSON value
type JsonValue interface{}

// JsonPrimitive represents primitive JSON types
type JsonPrimitive interface{}

// JsonObject represents a JSON object
type JsonObject map[string]JsonValue

// JsonArray represents a JSON array
type JsonArray []JsonValue

// EncodeOptions configures the encoding behavior
type EncodeOptions struct {
	// Indent specifies the number of spaces per indentation level (default: 2)
	Indent int
	// Delimiter to use for tabular array rows and inline primitive arrays (default: comma)
	Delimiter Delimiter
	// LengthMarker is an optional marker to prefix array lengths in headers
	// When set to '#', arrays render as [#N] instead of [N]
	LengthMarker string
}

// DecodeOptions configures the decoding behavior
type DecodeOptions struct {
	// Indent specifies the number of spaces per indentation level (default: 2)
	Indent int
	// Strict enforces strict validation of array lengths and tabular row counts (default: true)
	Strict bool
}

// ArrayHeaderInfo contains information parsed from an array header
type ArrayHeaderInfo struct {
	Key             string
	Length          int
	Delimiter       Delimiter
	Fields          []string
	HasLengthMarker bool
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

// IsPrimitive checks if a value is a JSON primitive (string, number, bool, or nil)
func IsPrimitive(v JsonValue) bool {
	if v == nil {
		return true
	}
	switch v.(type) {
	case string, bool, float64, int, int64, uint64:
		return true
	default:
		return false
	}
}

// IsObject checks if a value is a JSON object
func IsObject(v JsonValue) bool {
	_, ok := v.(map[string]interface{})
	return ok
}

// IsArray checks if a value is a JSON array
func IsArray(v JsonValue) bool {
	_, ok := v.([]interface{})
	return ok
}
