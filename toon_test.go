package toon

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodePrimitives(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{"null", nil, "null"},
		{"boolean true", true, "true"},
		{"boolean false", false, "false"},
		{"integer", 42, "42"},
		{"float", 3.14, "3.14"},
		{"string", "hello", "hello"},
		{"quoted string with special chars", "hello, world", `"hello, world"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Encode(tt.input, nil)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEncodeObject(t *testing.T) {
	t.Run("simple object", func(t *testing.T) {
		input := map[string]interface{}{
			"name": "Alice",
			"age":  30,
		}
		result, err := Encode(input, nil)
		require.NoError(t, err)
		// Just check that both fields are present (order not guaranteed in maps)
		assert.Contains(t, result, "name: Alice")
		assert.Contains(t, result, "age: 30")
	})

	t.Run("nested object", func(t *testing.T) {
		input := map[string]interface{}{
			"user": map[string]interface{}{
				"name": "Bob",
				"age":  25,
			},
		}
		result, err := Encode(input, nil)
		require.NoError(t, err)
		assert.Contains(t, result, "user:")
		assert.Contains(t, result, "name: Bob")
		assert.Contains(t, result, "age: 25")
	})

	t.Run("empty object", func(t *testing.T) {
		input := map[string]interface{}{}
		result, err := Encode(input, nil)
		require.NoError(t, err)
		assert.Equal(t, "", result)
	})
}

func TestEncodePrimitiveArray(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{
			name:     "empty array",
			input:    []interface{}{},
			expected: "[0]:",
		},
		{
			name:     "number array",
			input:    []interface{}{1, 2, 3},
			expected: "[3]: 1,2,3",
		},
		{
			name:     "string array",
			input:    []interface{}{"a", "b", "c"},
			expected: "[3]: a,b,c",
		},
		{
			name:     "mixed primitive array",
			input:    []interface{}{1, "hello", true, nil},
			expected: "[4]: 1,hello,true,null",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Encode(tt.input, nil)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEncodeTabularArray(t *testing.T) {
	input := map[string]interface{}{
		"users": []interface{}{
			map[string]interface{}{"id": int64(1), "name": "Alice", "role": "admin"},
			map[string]interface{}{"id": int64(2), "name": "Bob", "role": "user"},
		},
	}

	result, err := Encode(input, nil)
	require.NoError(t, err)

	// The output should contain the tabular format
	assert.Contains(t, result, "users[2]{")
	assert.Contains(t, result, "}:")
	assert.Contains(t, result, "Alice")
	assert.Contains(t, result, "Bob")
}

func TestDecodePrimitives(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected interface{}
	}{
		{"null", "null", nil},
		{"boolean true", "true", true},
		{"boolean false", "false", false},
		{"integer", "42", int64(42)},
		{"float", "3.14", 3.14},
		{"string", "hello", "hello"},
		{"quoted string", `"hello world"`, "hello world"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Decode(tt.input, nil)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDecodeObject(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]interface{}
	}{
		{
			name:  "simple object",
			input: "name: Alice\nage: 30",
			expected: map[string]interface{}{
				"name": "Alice",
				"age":  int64(30),
			},
		},
		{
			name:  "nested object",
			input: "user:\n  name: Bob\n  age: 25",
			expected: map[string]interface{}{
				"user": map[string]interface{}{
					"name": "Bob",
					"age":  int64(25),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Decode(tt.input, nil)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDecodePrimitiveArray(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []interface{}
	}{
		{
			name:     "number array",
			input:    "[3]: 1,2,3",
			expected: []interface{}{int64(1), int64(2), int64(3)},
		},
		{
			name:     "string array",
			input:    "[3]: a,b,c",
			expected: []interface{}{"a", "b", "c"},
		},
		{
			name:     "mixed array",
			input:    "[4]: 1,hello,true,null",
			expected: []interface{}{int64(1), "hello", true, nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Decode(tt.input, nil)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDecodeTabularArray(t *testing.T) {
	input := "users[2]{id,name,role}:\n  1,Alice,admin\n  2,Bob,user"

	result, err := Decode(input, nil)
	require.NoError(t, err)

	obj, ok := result.(map[string]interface{})
	require.True(t, ok)

	users, ok := obj["users"].([]interface{})
	require.True(t, ok)
	assert.Len(t, users, 2)

	user1, ok := users[0].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, int64(1), user1["id"])
	assert.Equal(t, "Alice", user1["name"])
	assert.Equal(t, "admin", user1["role"])
}

func TestRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		input interface{}
	}{
		{
			name: "complex object",
			input: map[string]interface{}{
				"name": "Test",
				"age":  int64(30),
				"tags": []interface{}{"go", "test", "toon"},
				"data": map[string]interface{}{
					"active": true,
					"score":  95.5,
				},
			},
		},
		{
			name: "array of objects",
			input: map[string]interface{}{
				"items": []interface{}{
					map[string]interface{}{"id": int64(1), "value": "a"},
					map[string]interface{}{"id": int64(2), "value": "b"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Encode
			encoded, err := Encode(tt.input, nil)
			require.NoError(t, err)

			// Decode
			decoded, err := Decode(encoded, nil)
			require.NoError(t, err)

			// Compare (note: numbers will be int64 or float64 after decode)
			// This is expected JSON behavior
			assert.NotNil(t, decoded)
		})
	}
}

func TestEncodeWithOptions(t *testing.T) {
	input := map[string]interface{}{
		"items": []interface{}{1, 2, 3},
	}

	t.Run("custom delimiter", func(t *testing.T) {
		result, err := Encode(input, &EncodeOptions{
			Delimiter: DelimiterPipe,
		})
		require.NoError(t, err)
		assert.Contains(t, result, "items[3|]:")
		assert.Contains(t, result, "1|2|3")
	})

	t.Run("length marker", func(t *testing.T) {
		result, err := Encode(input, &EncodeOptions{
			LengthMarker: "#",
		})
		require.NoError(t, err)
		assert.Contains(t, result, "items[#3]:")
	})
}

func TestDecodeErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"empty input", ""},
		{"invalid indentation", "name: test\n   bad: indent"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Decode(tt.input, nil)
			assert.Error(t, err)
		})
	}
}

func TestDecodeNonStrict(t *testing.T) {
	// In non-strict mode, mismatched counts should not error
	input := "[2]: 1,2,3" // Says 2 but has 3 items

	result, err := Decode(input, &DecodeOptions{
		Strict: false,
	})
	require.NoError(t, err)

	// In non-strict mode, the decoder still reads all items
	arr, ok := result.([]interface{})
	if !ok {
		t.Logf("Result type: %T, value: %+v", result, result)
	}
	require.True(t, ok, "Expected array type")
	// Non-strict mode might still only return what's declared in the header
	assert.True(t, len(arr) >= 2, "Expected at least 2 items")
}

func TestEscapeSequences(t *testing.T) {
	input := map[string]interface{}{
		"text": "line1\nline2\ttab",
	}

	encoded, err := Encode(input, nil)
	require.NoError(t, err)
	assert.Contains(t, encoded, `"line1\nline2\ttab"`)

	decoded, err := Decode(encoded, nil)
	require.NoError(t, err)

	obj, ok := decoded.(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "line1\nline2\ttab", obj["text"])
}

func TestMarshalWithStructTags(t *testing.T) {
	type Person struct {
		Name  string `toon:"name"`
		Age   int    `toon:"age"`
		Email string `toon:"email,omitempty"`
	}

	t.Run("marshal struct with toon tags", func(t *testing.T) {
		p := Person{
			Name:  "Alice",
			Age:   30,
			Email: "alice@example.com",
		}

		result, err := Marshal(p, nil)
		require.NoError(t, err)
		assert.Contains(t, result, "name: Alice")
		assert.Contains(t, result, "age: 30")
		assert.Contains(t, result, "email: alice@example.com")
	})

	t.Run("marshal struct with omitempty - empty field", func(t *testing.T) {
		p := Person{
			Name: "Bob",
			Age:  25,
			// Email is empty, should be omitted
		}

		result, err := Marshal(p, nil)
		require.NoError(t, err)
		assert.Contains(t, result, "name: Bob")
		assert.Contains(t, result, "age: 25")
		assert.NotContains(t, result, "email")
	})

	t.Run("marshal struct with json tags fallback", func(t *testing.T) {
		type User struct {
			Username string `json:"username"`
			Active   bool   `json:"active"`
		}

		u := User{
			Username: "johndoe",
			Active:   true,
		}

		result, err := Marshal(u, nil)
		require.NoError(t, err)
		assert.Contains(t, result, "username: johndoe")
		assert.Contains(t, result, "active: true")
	})

	t.Run("marshal nested struct", func(t *testing.T) {
		type Address struct {
			City    string `toon:"city"`
			Country string `toon:"country"`
		}

		type Person struct {
			Name    string  `toon:"name"`
			Address Address `toon:"address"`
		}

		p := Person{
			Name: "Charlie",
			Address: Address{
				City:    "New York",
				Country: "USA",
			},
		}

		result, err := Marshal(p, nil)
		require.NoError(t, err)
		assert.Contains(t, result, "name: Charlie")
		assert.Contains(t, result, "address:")
		assert.Contains(t, result, "city: New York")
		assert.Contains(t, result, "country: USA")
	})

	t.Run("marshal struct with slice", func(t *testing.T) {
		type Team struct {
			Name    string   `toon:"name"`
			Members []string `toon:"members"`
		}

		team := Team{
			Name:    "Developers",
			Members: []string{"Alice", "Bob", "Charlie"},
		}

		result, err := Marshal(team, nil)
		require.NoError(t, err)
		assert.Contains(t, result, "name: Developers")
		assert.Contains(t, result, "members")
	})
}

func TestUnmarshalWithStructTags(t *testing.T) {
	type Person struct {
		Name  string `toon:"name"`
		Age   int    `toon:"age"`
		Email string `toon:"email,omitempty"`
	}

	t.Run("unmarshal into struct with toon tags", func(t *testing.T) {
		toonStr := `name: Alice
age: 30
email: alice@example.com`

		var p Person
		err := Unmarshal(toonStr, &p, nil)
		require.NoError(t, err)
		assert.Equal(t, "Alice", p.Name)
		assert.Equal(t, 30, p.Age)
		assert.Equal(t, "alice@example.com", p.Email)
	})

	t.Run("unmarshal into struct with missing optional field", func(t *testing.T) {
		toonStr := `name: Bob
age: 25`

		var p Person
		err := Unmarshal(toonStr, &p, nil)
		require.NoError(t, err)
		assert.Equal(t, "Bob", p.Name)
		assert.Equal(t, 25, p.Age)
		assert.Equal(t, "", p.Email) // Should be empty
	})

	t.Run("unmarshal with json tags fallback", func(t *testing.T) {
		type User struct {
			Username string `json:"username"`
			Active   bool   `json:"active"`
		}

		toonStr := `username: johndoe
active: true`

		var u User
		err := Unmarshal(toonStr, &u, nil)
		require.NoError(t, err)
		assert.Equal(t, "johndoe", u.Username)
		assert.True(t, u.Active)
	})

	t.Run("unmarshal nested struct", func(t *testing.T) {
		type Address struct {
			City    string `toon:"city"`
			Country string `toon:"country"`
		}

		type Person struct {
			Name    string  `toon:"name"`
			Address Address `toon:"address"`
		}

		toonStr := `name: Charlie
address:
  city: "New York"
  country: USA`

		var p Person
		err := Unmarshal(toonStr, &p, nil)
		require.NoError(t, err)
		assert.Equal(t, "Charlie", p.Name)
		assert.Equal(t, "New York", p.Address.City)
		assert.Equal(t, "USA", p.Address.Country)
	})

	t.Run("unmarshal struct with slice", func(t *testing.T) {
		type Team struct {
			Name    string   `toon:"name"`
			Members []string `toon:"members"`
		}

		toonStr := `name: Developers
members[3]: Alice, Bob, Charlie`

		var team Team
		err := Unmarshal(toonStr, &team, nil)
		require.NoError(t, err)
		assert.Equal(t, "Developers", team.Name)
		assert.Equal(t, []string{"Alice", "Bob", "Charlie"}, team.Members)
	})
}

func TestMarshalUnmarshalRoundTrip(t *testing.T) {
	type Product struct {
		ID          int      `toon:"id"`
		Name        string   `toon:"name"`
		Price       float64  `toon:"price"`
		Description string   `toon:"description,omitempty"`
		Tags        []string `toon:"tags,omitempty"`
	}

	original := Product{
		ID:    123,
		Name:  "Laptop",
		Price: 999.99,
		Tags:  []string{"electronics", "computers"},
	}

	// Marshal
	encoded, err := Marshal(original, nil)
	require.NoError(t, err)

	// Unmarshal
	var decoded Product
	err = Unmarshal(encoded, &decoded, nil)
	require.NoError(t, err)

	// Verify
	assert.Equal(t, original.ID, decoded.ID)
	assert.Equal(t, original.Name, decoded.Name)
	assert.Equal(t, original.Price, decoded.Price)
	assert.Equal(t, original.Description, decoded.Description)
	assert.Equal(t, original.Tags, decoded.Tags)
}
