# TOON (Token-Oriented Object Notation) - Go Implementation

[![Go Reference](https://pkg.go.dev/badge/github.com/mateuszkardas/toon-go.svg)](https://pkg.go.dev/github.com/mateuszkardas/toon-go)

> **Note:** This is a Go implementation based on the original TOON format specification and TypeScript reference implementation from [https://github.com/toon-format/toon](https://github.com/toon-format/toon)

Go implementation of **Token-Oriented Object Notation (TOON)**, a compact, human-readable serialization format designed for passing structured data to Large Language Models with significantly reduced token usage.

TOON is intended for LLM input, not output. It's particularly efficient for **uniform arrays of objects** – multiple fields per row, same structure across items.

## Features

- 💸 **Token-efficient:** typically 30–60% fewer tokens than JSON
- 🤿 **LLM-friendly guardrails:** explicit lengths and fields enable validation
- 🍱 **Minimal syntax:** removes redundant punctuation (braces, brackets, most quotes)
- 📐 **Indentation-based structure:** like YAML, uses whitespace instead of braces
- 🧺 **Tabular arrays:** declare keys once, stream data as rows
- ✅ **Full compatibility:** Implements the [TOON v1.3 specification](https://github.com/toon-format/spec)

## Installation

```bash
go get github.com/mateuszkardas/toon-go
```

## Quick Start

```go
package main

import (
	"fmt"
	"log"
	"github.com/mateuszkardas/toon-go"
)

func main() {
	// Data to encode
	data := map[string]interface{}{
		"users": []interface{}{
			map[string]interface{}{"id": 1, "name": "Alice", "role": "admin"},
			map[string]interface{}{"id": 2, "name": "Bob", "role": "user"},
		},
	}

	// Encode to TOON
	encoded, err := toon.Encode(data, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("TOON format:")
	fmt.Println(encoded)
	// Output:
	// users[2]{id,name,role}:
	//   1,Alice,admin
	//   2,Bob,user

	// Decode back to Go
	decoded, err := toon.Decode(encoded, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nDecoded: %+v\n", decoded)
}
```

## API Reference

### Encoding

```go
func Encode(input interface{}, options *EncodeOptions) (string, error)
```

Convert a Go value to TOON format.

**Options:**
- `Indent` (int): Number of spaces per indentation level (default: 2)
- `Delimiter` (Delimiter): Delimiter for arrays (',' '|' or '\t') (default: comma)
- `LengthMarker` (string): Optional marker to prefix array lengths ("#" or empty) (default: empty)

**Example:**

```go
options := &toon.EncodeOptions{
	Indent:       4,
	Delimiter:    toon.DelimiterPipe,
	LengthMarker: "#",
}
result, err := toon.Encode(data, options)
```

### Decoding

```go
func Decode(input string, options *DecodeOptions) (interface{}, error)
```

Convert TOON format to a Go value.

**Options:**
- `Indent` (int): Number of spaces per indentation level (default: 2)
- `Strict` (bool): Enforce strict validation of array lengths and counts (default: true)

**Example:**

```go
options := &toon.DecodeOptions{
	Indent: 2,
	Strict: true,
}
result, err := toon.Decode(toonString, options)
```

## Format Examples

### Primitives

```go
// String
toon.Encode("hello", nil)
// Output: hello

// Number
toon.Encode(42, nil)
// Output: 42

// Boolean
toon.Encode(true, nil)
// Output: true

// Null
toon.Encode(nil, nil)
// Output: null
```

### Objects

```go
data := map[string]interface{}{
	"name": "Alice",
	"age":  30,
}
toon.Encode(data, nil)
## API Usage

### Basic Encoding
```go
import "github.com/mateuszkardas/toon-go"

data := map[string]interface{}{
    "name": "Alice",
    "age":  30,
}
encoded, _ := toon.Encode(data, nil)
// Output: name: Alice\nage: 30
```

### Basic Decoding
```go
import "github.com/mateuszkardas/toon-go"

toonStr := "name: Alice\nage: 30"
decoded, _ := toon.Decode(toonStr, nil)
// Result: map[string]interface{}{"name": "Alice", "age": 30}
```
```

### Nested Objects

```go
data := map[string]interface{}{
	"user": map[string]interface{}{
		"name": "Bob",
		"age":  25,
	},
}
toon.Encode(data, nil)
// Output:
// user:
//   age: 25
//   name: Bob
```

### Primitive Arrays

```go
data := []interface{}{1, 2, 3, 4, 5}
toon.Encode(data, nil)
// Output: [5]: 1,2,3,4,5
```

### Tabular Arrays (Array of Objects)

```go
data := map[string]interface{}{
	"products": []interface{}{
		map[string]interface{}{"id": 1, "name": "Widget", "price": 9.99},
		map[string]interface{}{"id": 2, "name": "Gadget", "price": 19.99},
		map[string]interface{}{"id": 3, "name": "Doohickey", "price": 29.99},
	},
}
toon.Encode(data, nil)
// Output:
// products[3]{id,name,price}:
//   1,Widget,9.99
//   2,Gadget,19.99
//   3,Doohickey,29.99
```

### Mixed Arrays (List Format)

```go
data := []interface{}{
	map[string]interface{}{"type": "a", "value": 1},
	map[string]interface{}{"type": "b", "value": 2, "extra": true},
}
toon.Encode(data, nil)
// Output:
// [2]:
//   - type: a
//     value: 1
//   - type: b
//     value: 2
//     extra: true
```

## Type Mapping

### Go to TOON (Encoding)

| Go Type                  | TOON Type      | Notes                                    |
|--------------------------|----------------|------------------------------------------|
| `nil`                    | `null`         |                                          |
| `bool`                   | boolean        | `true` or `false`                        |
| `int`, `int64`, `uint64` | number         |                                          |
| `float64`, `float32`     | number         | NaN and Infinity become `null`           |
| `string`                 | string         | Quoted if contains special chars         |
| `[]interface{}`          | array          | Inline, tabular, or list format          |
| `map[string]interface{}` | object         |                                          |
| `time.Time`              | string         | ISO 8601 format                          |
| `struct`                 | object         | Exported fields only (respects json tags)|

### TOON to Go (Decoding)

| TOON Type | Go Type                  | Notes                     |
|-----------|--------------------------|---------------------------|
| `null`    | `nil`                    |                           |
| boolean   | `bool`                   |                           |
| number    | `int64` or `float64`     | Integers as int64         |
| string    | `string`                 |                           |
| array     | `[]interface{}`          |                           |
| object    | `map[string]interface{}` |                           |

## Struct Support

The encoder automatically converts Go structs to TOON objects, respecting `json` tags:

```go
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

user := User{ID: 1, Name: "Alice", Age: 30}
encoded, _ := toon.Encode(user, nil)
// Output:
// age: 30
// id: 1
// name: Alice
```

## Testing

Run the test suite:

```bash
go test -v ./...
```

The test suite includes:
- Primitive encoding/decoding tests
- Object and nested object tests
- Array format tests (inline, tabular, list)
- Round-trip tests
- Error handling tests
- Escape sequence tests
- Options tests (delimiters, length markers)

## Comparison with JSON

**JSON** (257 tokens):
```json
{
  "users": [
    { "id": 1, "name": "Alice", "role": "admin" },
    { "id": 2, "name": "Bob", "role": "user" }
  ]
}
```

**TOON** (166 tokens, 35% reduction):
```
users[2]{id,name,role}:
  1,Alice,admin
  2,Bob,user
```

## Specification

This implementation follows the [TOON v1.3 specification](https://github.com/toon-format/spec/blob/main/SPEC.md).

## Related Projects

- [TypeScript/JavaScript implementation](https://github.com/toon-format/toon) (Official)
- [Python implementation](https://github.com/toon-format/toon-py)
- [Format specification](https://github.com/toon-format/spec)

## License

MIT License - see LICENSE file for details

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Links

- [TOON Format Website](https://toonformat.dev)
- [Specification](https://github.com/toon-format/spec)
- [Format Tokenization Playground](https://www.curiouslychase.com/playground/format-tokenization-exploration)
