package main

import (
	"fmt"
	"log"

	"github.com/mateuszkardas/toon-go"
)

func main() {
	fmt.Println("=== TOON Format Examples ===")

	// Example 1: Simple Object
	example1()

	// Example 2: Tabular Array
	example2()

	// Example 3: Nested Structure
	example3()

	// Example 4: Custom Options
	example4()

	// Example 5: Round-trip
	example5()
}

func example1() {
	fmt.Println("Example 1: Simple Object")
	fmt.Println("------------------------")

	data := map[string]interface{}{
		"name":   "Alice",
		"age":    30,
		"active": true,
	}

	encoded, err := toon.Encode(data, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Encoded:")
	fmt.Println(encoded)
	fmt.Println()
}

func example2() {
	fmt.Println("Example 2: Tabular Array (Most Efficient Format)")
	fmt.Println("-----------------------------------------------")

	data := map[string]interface{}{
		"users": []interface{}{
			map[string]interface{}{"id": int64(1), "name": "Alice", "role": "admin"},
			map[string]interface{}{"id": int64(2), "name": "Bob", "role": "user"},
			map[string]interface{}{"id": int64(3), "name": "Charlie", "role": "user"},
		},
	}

	encoded, err := toon.Encode(data, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Encoded:")
	fmt.Println(encoded)
	fmt.Println()

	// Decode it back
	decoded, err := toon.Decode(encoded, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Decoded: %+v\n\n", decoded)
}

func example3() {
	fmt.Println("Example 3: Nested Structure")
	fmt.Println("---------------------------")

	data := map[string]interface{}{
		"company": map[string]interface{}{
			"name": "TechCorp",
			"location": map[string]interface{}{
				"city":    "San Francisco",
				"country": "USA",
			},
			"employees": []interface{}{
				map[string]interface{}{"name": "Alice", "department": "Engineering"},
				map[string]interface{}{"name": "Bob", "department": "Sales"},
			},
		},
	}

	encoded, err := toon.Encode(data, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Encoded:")
	fmt.Println(encoded)
	fmt.Println()
}

func example4() {
	fmt.Println("Example 4: Custom Delimiter (Pipe)")
	fmt.Println("----------------------------------")

	data := map[string]interface{}{
		"items": []interface{}{
			map[string]interface{}{"id": int64(1), "name": "Item, with comma", "price": 9.99},
			map[string]interface{}{"id": int64(2), "name": "Another item", "price": 19.99},
		},
	}

	// Using pipe delimiter avoids issues with commas in data
	options := &toon.EncodeOptions{
		Delimiter:    toon.DelimiterPipe,
		LengthMarker: "#", // Add length marker
	}

	encoded, err := toon.Encode(data, options)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Encoded:")
	fmt.Println(encoded)
	fmt.Println()
}

func example5() {
	fmt.Println("Example 5: Round-trip (Encode -> Decode)")
	fmt.Println("---------------------------------------")

	original := map[string]interface{}{
		"name":  "Test Product",
		"price": 29.99,
		"tags":  []interface{}{"electronics", "gadget", "new"},
		"specs": map[string]interface{}{
			"weight": "500g",
			"color":  "black",
		},
	}

	// Encode
	encoded, err := toon.Encode(original, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Original:")
	fmt.Printf("%+v\n\n", original)

	fmt.Println("Encoded TOON:")
	fmt.Println(encoded)
	fmt.Println()

	// Decode
	decoded, err := toon.Decode(encoded, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Decoded:")
	fmt.Printf("%+v\n\n", decoded)
}
