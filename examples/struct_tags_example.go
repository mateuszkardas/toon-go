package main

import (
	"fmt"
	"log"

	"github.com/mateuszkardas/toon-go"
)

// Example structs with tags
type Person struct {
	Name    string   `toon:"name"`
	Age     int      `toon:"age"`
	Email   string   `toon:"email,omitempty"`
	Active  bool     `toon:"active"`
	Hobbies []string `toon:"hobbies,omitempty"`
}

type Company struct {
	Name      string   `json:"name"` // Using json tag (also supported)
	Founded   int      `json:"founded"`
	Employees []Person `json:"employees"`
	Website   string   `json:"website,omitempty"` // omitempty works too
}

// Renamed from main() to structTagsExample() to avoid duplicate main symbol when running `go test ./...`.
// Invoke manually from another demo or run `go run examples/struct_tags_example.go` after adding a tiny wrapper if needed.
func structTagsExample() {
	fmt.Println("=== Marshal Example with Struct Tags ===")
	fmt.Println()

	// Example 1: Simple struct
	person := Person{
		Name:    "Alice",
		Age:     30,
		Email:   "alice@example.com",
		Active:  true,
		Hobbies: []string{"reading", "hiking", "coding"},
	}

	encoded, err := toon.Marshal(person, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Encoded Person:")
	fmt.Println(encoded)
	fmt.Println()

	// Example 2: Struct with omitempty (empty email)
	person2 := Person{
		Name:   "Bob",
		Age:    25,
		Active: false,
		// Email is empty, will be omitted
		// Hobbies is empty, will be omitted
	}

	encoded2, err := toon.Marshal(person2, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Encoded Person (with omitempty):")
	fmt.Println(encoded2)
	fmt.Println()

	// Example 3: Nested struct with json tags
	company := Company{
		Name:    "Tech Corp",
		Founded: 2020,
		Employees: []Person{
			{Name: "Alice", Age: 30, Active: true},
			{Name: "Bob", Age: 25, Active: false},
			{Name: "Charlie", Age: 35, Active: true},
		},
	}

	encoded3, err := toon.Marshal(company, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Encoded Company:")
	fmt.Println(encoded3)
	fmt.Println()

	// Example 4: Unmarshal back to struct
	fmt.Println("=== Unmarshal Example ===")
	fmt.Println()

	toonStr := `name: David
age: 28
email: david@example.com
active: true
hobbies[2]: swimming, cycling`

	var person3 Person
	err = toon.Unmarshal(toonStr, &person3, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Unmarshaled Person:")
	fmt.Printf("Name: %s\n", person3.Name)
	fmt.Printf("Age: %d\n", person3.Age)
	fmt.Printf("Email: %s\n", person3.Email)
	fmt.Printf("Active: %v\n", person3.Active)
	fmt.Printf("Hobbies: %v\n", person3.Hobbies)
	fmt.Println()

	// Example 5: Round-trip (Marshal -> Unmarshal)
	fmt.Println("=== Round-trip Example ===")
	fmt.Println()

	original := Person{
		Name:    "Eve",
		Age:     32,
		Email:   "eve@example.com",
		Active:  true,
		Hobbies: []string{"music", "travel"},
	}

	// Marshal
	encoded4, err := toon.Marshal(original, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Original encoded:")
	fmt.Println(encoded4)
	fmt.Println()

	// Unmarshal
	var decoded Person
	err = toon.Unmarshal(encoded4, &decoded, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Decoded back:")
	fmt.Printf("%+v\n", decoded)
}
