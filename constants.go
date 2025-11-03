package toon

// List markers
const (
	ListItemMarker = '-'
	ListItemPrefix = "- "
)

// Structural characters
const (
	Comma = ','
	Colon = ':'
	Space = ' '
	Pipe  = '|'
	Hash  = '#'
)

// Brackets and braces
const (
	OpenBracket  = '['
	CloseBracket = ']'
	OpenBrace    = '{'
	CloseBrace   = '}'
)

// Literals
const (
	NullLiteral  = "null"
	TrueLiteral  = "true"
	FalseLiteral = "false"
)

// Escape characters
const (
	Backslash      = '\\'
	DoubleQuote    = '"'
	Newline        = '\n'
	CarriageReturn = '\r'
	Tab            = '\t'
)

// Delimiter type and values
type Delimiter byte

const (
	DelimiterComma Delimiter = ','
	DelimiterTab   Delimiter = '\t'
	DelimiterPipe  Delimiter = '|'
)

var DefaultDelimiter = DelimiterComma

// DelimiterFromString converts a string to a Delimiter
func DelimiterFromString(s string) Delimiter {
	if len(s) == 0 {
		return DefaultDelimiter
	}
	switch s[0] {
	case ',':
		return DelimiterComma
	case '\t':
		return DelimiterTab
	case '|':
		return DelimiterPipe
	default:
		return DefaultDelimiter
	}
}
