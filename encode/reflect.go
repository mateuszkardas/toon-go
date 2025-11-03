package encode

import (
	"reflect"
	"strings"
)

// StructToMap converts a struct to a map using struct tags
// Supports both "toon" and "json" tags (toon takes precedence)
func StructToMap(v interface{}) interface{} {
	return structToValue(reflect.ValueOf(v))
}

func structToValue(v reflect.Value) interface{} {
	// Handle pointers
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Struct:
		return structToMap(v)
	case reflect.Slice, reflect.Array:
		return sliceToArray(v)
	case reflect.Map:
		return mapToMap(v)
	case reflect.Interface:
		if v.IsNil() {
			return nil
		}
		return structToValue(v.Elem())
	default:
		return v.Interface()
	}
}

func structToMap(v reflect.Value) map[string]interface{} {
	t := v.Type()
	result := make(map[string]interface{})

	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		// Get tag name and options
		tagName, omitEmpty := parseStructTag(field)
		
		// Skip field with "-" tag
		if tagName == "-" {
			continue
		}

		// Use field name if no tag specified
		if tagName == "" {
			tagName = field.Name
		}

		// Get the actual value
		value := structToValue(fieldValue)

		// Skip if omitempty and value is empty
		if omitEmpty && isEmpty(value) {
			continue
		}

		result[tagName] = value
	}

	return result
}

func sliceToArray(v reflect.Value) []interface{} {
	result := make([]interface{}, v.Len())
	for i := 0; i < v.Len(); i++ {
		result[i] = structToValue(v.Index(i))
	}
	return result
}

func mapToMap(v reflect.Value) map[string]interface{} {
	result := make(map[string]interface{})
	iter := v.MapRange()
	for iter.Next() {
		key := iter.Key()
		value := iter.Value()
		
		// Only support string keys
		if key.Kind() == reflect.String {
			result[key.String()] = structToValue(value)
		}
	}
	return result
}

// parseStructTag extracts the field name and options from struct tags
// Priority: "toon" tag, then "json" tag, then field name
func parseStructTag(field reflect.StructField) (name string, omitEmpty bool) {
	// Try "toon" tag first
	if tag, ok := field.Tag.Lookup("toon"); ok {
		return parseTag(tag)
	}
	
	// Fallback to "json" tag
	if tag, ok := field.Tag.Lookup("json"); ok {
		return parseTag(tag)
	}
	
	return "", false
}

// parseTag parses a struct tag value (e.g., "name,omitempty")
func parseTag(tag string) (name string, omitEmpty bool) {
	parts := strings.Split(tag, ",")
	name = parts[0]
	
	// Check for omitempty option
	for i := 1; i < len(parts); i++ {
		if parts[i] == "omitempty" {
			omitEmpty = true
			break
		}
	}
	
	return name, omitEmpty
}

// isEmpty checks if a value is considered empty for omitempty
func isEmpty(v interface{}) bool {
	if v == nil {
		return true
	}

	switch val := v.(type) {
	case string:
		return val == ""
	case bool:
		return !val
	case int, int8, int16, int32, int64:
		return val == 0
	case uint, uint8, uint16, uint32, uint64:
		return val == 0
	case float32, float64:
		return val == 0
	case []interface{}:
		return len(val) == 0
	case map[string]interface{}:
		return len(val) == 0
	default:
		return false
	}
}
