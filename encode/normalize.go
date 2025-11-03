package encode

import (
	"fmt"
	"math"
	"reflect"
	"time"
)

// NormalizeValue converts unknown values to JSON-compatible types
func NormalizeValue(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	v := reflect.ValueOf(value)

	// Dereference pointers
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Bool:
		return v.Bool()

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return int64(v.Uint())

	case reflect.Float32, reflect.Float64:
		f := v.Float()
		// Handle special float values
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil
		}
		// Canonicalize -0 to 0
		if f == 0 {
			return 0.0
		}
		return f

	case reflect.String:
		return v.String()

	case reflect.Slice, reflect.Array:
		result := make([]interface{}, v.Len())
		for i := 0; i < v.Len(); i++ {
			result[i] = NormalizeValue(v.Index(i).Interface())
		}
		return result

	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			// Convert non-string keys to strings
			result := make(map[string]interface{})
			iter := v.MapRange()
			for iter.Next() {
				key := fmt.Sprintf("%v", iter.Key().Interface())
				result[key] = NormalizeValue(iter.Value().Interface())
			}
			return result
		}
		result := make(map[string]interface{})
		iter := v.MapRange()
		for iter.Next() {
			key := iter.Key().String()
			result[key] = NormalizeValue(iter.Value().Interface())
		}
		return result

	case reflect.Struct:
		// Handle time.Time specially
		if t, ok := value.(time.Time); ok {
			return t.Format(time.RFC3339)
		}

		// Convert struct to map
		result := make(map[string]interface{})
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			field := t.Field(i)
			// Skip unexported fields
			if !field.IsExported() {
				continue
			}
			fieldValue := v.Field(i)
			// Use json tag if available
			tag := field.Tag.Get("json")
			name := field.Name
			if tag != "" && tag != "-" {
				name = tag
			}
			result[name] = NormalizeValue(fieldValue.Interface())
		}
		return result

	default:
		return nil
	}
}

// IsArrayOfPrimitives checks if all elements in an array are primitives
func IsArrayOfPrimitives(arr []interface{}) bool {
	for _, item := range arr {
		if !IsPrimitive(item) {
			return false
		}
	}
	return true
}

// IsArrayOfObjects checks if all elements in an array are objects
func IsArrayOfObjects(arr []interface{}) bool {
	for _, item := range arr {
		if _, ok := item.(map[string]interface{}); !ok {
			return false
		}
	}
	return true
}

// IsArrayOfArrays checks if all elements in an array are arrays
func IsArrayOfArrays(arr []interface{}) bool {
	for _, item := range arr {
		if _, ok := item.([]interface{}); !ok {
			return false
		}
	}
	return true
}

// IsPrimitive checks if a value is a JSON primitive
func IsPrimitive(v interface{}) bool {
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
