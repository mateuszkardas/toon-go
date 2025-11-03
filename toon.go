package toon

import (
	"fmt"

	"github.com/mateuszkardas/toon-go/decode"
	"github.com/mateuszkardas/toon-go/encode"
)

// Encode converts a value to TOON format
func Encode(input interface{}, options *EncodeOptions) (string, error) {
	normalizedValue := encode.NormalizeValue(input)
	opts := resolveEncodeOptions(options)

	return encode.EncodeValue(normalizedValue, opts.Indent, byte(opts.Delimiter), opts.LengthMarker), nil
}

// Decode converts TOON format to a Go value
func Decode(input string, options *DecodeOptions) (interface{}, error) {
	opts := resolveDecodeOptions(options)

	scanResult, err := decode.ToParsedLines(input, opts.Indent, opts.Strict)
	if err != nil {
		return nil, err
	}

	if len(scanResult.Lines) == 0 {
		return nil, fmt.Errorf("cannot decode empty input: input must be a non-empty string")
	}

	cursor := decode.NewLineCursor(scanResult.Lines, scanResult.BlankLines)
	return decode.DecodeValueFromLines(cursor, opts.Indent, opts.Strict, byte(DefaultDelimiter))
}

func resolveEncodeOptions(options *EncodeOptions) *EncodeOptions {
	if options == nil {
		return &EncodeOptions{
			Indent:       2,
			Delimiter:    DefaultDelimiter,
			LengthMarker: "",
		}
	}

	opts := *options
	if opts.Indent == 0 {
		opts.Indent = 2
	}
	if opts.Delimiter == 0 {
		opts.Delimiter = DefaultDelimiter
	}

	return &opts
}

func resolveDecodeOptions(options *DecodeOptions) *DecodeOptions {
	if options == nil {
		return &DecodeOptions{
			Indent: 2,
			Strict: true,
		}
	}

	opts := *options
	if opts.Indent == 0 {
		opts.Indent = 2
	}

	return &opts
}

// Marshal converts a Go struct to TOON format string using struct tags
// Supports both "toon" and "json" tags (toon takes precedence)
// Tag options: omitempty (skip field if empty), - (skip field)
// Example: `toon:"name,omitempty"` or `json:"age"`
func Marshal(v interface{}, options *EncodeOptions) (string, error) {
	// Convert struct to map using reflection and tags
	converted := encode.StructToMap(v)

	// Use existing Encode function
	return Encode(converted, options)
}

// Unmarshal parses TOON format string and stores result in the struct pointed to by v
// Supports both "toon" and "json" tags (toon takes precedence)
func Unmarshal(data string, v interface{}, options *DecodeOptions) error {
	// Decode TOON string to generic data
	decoded, err := Decode(data, options)
	if err != nil {
		return err
	}

	// Fill struct using reflection and tags
	return decode.MapToStruct(decoded, v)
}
