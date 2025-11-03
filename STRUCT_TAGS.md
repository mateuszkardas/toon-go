# Struct Tags w toon-go

## Obsługa tagów strukturalnych

Biblioteka `toon-go` wspiera tagi strukturalne (struct tags) podobnie jak `encoding/json` w standardowej bibliotece Go.

### Wspierane tagi

- **`toon`** - priorytetowy tag dla toon-go
- **`json`** - tag używany jako fallback, jeśli brak tagu `toon`

### Opcje tagów

- **`omitempty`** - pomija pole w kodowaniu, jeśli wartość jest pusta (zero value)
- **`-`** - całkowicie ignoruje pole

## Funkcje

### Marshal

```go
func Marshal(v interface{}, options *EncodeOptions) (string, error)
```

Konwertuje strukturę Go na format TOON używając tagów strukturalnych.

### Unmarshal

```go
func Unmarshal(data string, v interface{}, options *DecodeOptions) error
```

Parsuje format TOON i wypełnia strukturę używając tagów strukturalnych.

## Przykłady użycia

### Podstawowe użycie

```go
type Person struct {
    Name  string `toon:"name"`
    Age   int    `toon:"age"`
    Email string `toon:"email,omitempty"`
}

person := Person{
    Name:  "Alice",
    Age:   30,
    Email: "alice@example.com",
}

// Marshal
encoded, err := toon.Marshal(person, nil)
// Output:
// name: Alice
// age: 30
// email: alice@example.com

// Unmarshal
var decoded Person
err = toon.Unmarshal(encoded, &decoded, nil)
```

### Opcja omitempty

```go
type User struct {
    Username string `toon:"username"`
    Email    string `toon:"email,omitempty"`
    Phone    string `toon:"phone,omitempty"`
}

user := User{
    Username: "johndoe",
    // Email i Phone są puste, więc zostaną pominięte
}

encoded, _ := toon.Marshal(user, nil)
// Output:
// username: johndoe
```

### Używanie tagów JSON jako fallback

Jeśli nie określisz tagu `toon`, biblioteka użyje tagu `json`:

```go
type Product struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Price float64 `json:"price,omitempty"`
}

product := Product{
    ID:   123,
    Name: "Laptop",
}

encoded, _ := toon.Marshal(product, nil)
// Output:
// id: 123
// name: Laptop
```

### Zagnieżdżone struktury

```go
type Address struct {
    City    string `toon:"city"`
    Country string `toon:"country"`
}

type Person struct {
    Name    string  `toon:"name"`
    Address Address `toon:"address"`
}

person := Person{
    Name: "Bob",
    Address: Address{
        City:    "New York",
        Country: "USA",
    },
}

encoded, _ := toon.Marshal(person, nil)
// Output:
// name: Bob
// address:
//   city: New York
//   country: USA
```

### Tablice i slice'y

```go
type Team struct {
    Name    string   `toon:"name"`
    Members []string `toon:"members"`
}

team := Team{
    Name:    "Developers",
    Members: []string{"Alice", "Bob", "Charlie"},
}

encoded, _ := toon.Marshal(team, nil)
// Output:
// name: Developers
// members[3]: Alice,Bob,Charlie
```

### Ignorowanie pól

```go
type User struct {
    Username string `toon:"username"`
    Password string `toon:"-"` // To pole będzie zignorowane
    Email    string `toon:"email"`
}

user := User{
    Username: "alice",
    Password: "secret123",
    Email:    "alice@example.com",
}

encoded, _ := toon.Marshal(user, nil)
// Output:
// username: alice
// email: alice@example.com
// (Password nie jest uwzględnione)
```

## Różnice między Marshal/Unmarshal a Encode/Decode

- **`Encode/Decode`** - pracują na `interface{}` (map[string]interface{}, []interface{}, itp.)
- **`Marshal/Unmarshal`** - pracują na strukturach i używają refleksji z tagami

## Typy obsługiwane

- `string`
- `bool`
- `int`, `int8`, `int16`, `int32`, `int64`
- `uint`, `uint8`, `uint16`, `uint32`, `uint64`
- `float32`, `float64`
- `[]T` (slice dowolnego typu)
- `map[string]T`
- zagnieżdżone struktury
- wskaźniki do struktur

## Uruchomienie przykładu

```bash
go run examples/struct_tags_example.go
```

## Testy

```bash
go test -v -run "TestMarshal|TestUnmarshal"
```
