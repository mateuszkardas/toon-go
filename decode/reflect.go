package decode

import (
	"fmt"
	"reflect"
	"strings"
)

// MapToStruct fills a struct from decoded data using struct tags
func MapToStruct(data interface{}, v interface{}) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return fmt.Errorf("unmarshal target must be a non-nil pointer")
	}

	return setValue(rv.Elem(), data)
}

func setValue(target reflect.Value, data interface{}) error {
	// Handle nil data
	if data == nil {
		return nil
	}

	// Unwrap pointers
	for target.Kind() == reflect.Ptr {
		if target.IsNil() {
			target.Set(reflect.New(target.Type().Elem()))
		}
		target = target.Elem()
	}

	switch target.Kind() {
	case reflect.Struct:
		dataMap, ok := data.(map[string]interface{})
		if !ok {
			return fmt.Errorf("cannot unmarshal %T into struct", data)
		}
		return setStruct(target, dataMap)

	case reflect.Slice:
		dataSlice, ok := data.([]interface{})
		if !ok {
			return fmt.Errorf("cannot unmarshal %T into slice", data)
		}
		return setSlice(target, dataSlice)

	case reflect.Map:
		dataMap, ok := data.(map[string]interface{})
		if !ok {
			return fmt.Errorf("cannot unmarshal %T into map", data)
		}
		return setMap(target, dataMap)

	case reflect.Interface:
		if target.NumMethod() == 0 {
			// Empty interface, just set the value
			target.Set(reflect.ValueOf(data))
			return nil
		}
		return fmt.Errorf("cannot unmarshal into non-empty interface")

	case reflect.String:
		if str, ok := data.(string); ok {
			target.SetString(str)
			return nil
		}
		return fmt.Errorf("cannot unmarshal %T into string", data)

	case reflect.Bool:
		if b, ok := data.(bool); ok {
			target.SetBool(b)
			return nil
		}
		return fmt.Errorf("cannot unmarshal %T into bool", data)

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return setInt(target, data)

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return setUint(target, data)

	case reflect.Float32, reflect.Float64:
		return setFloat(target, data)

	default:
		return fmt.Errorf("unsupported type: %v", target.Kind())
	}
}

func setStruct(target reflect.Value, dataMap map[string]interface{}) error {
	t := target.Type()

	// Build a map of tag names to field indices
	tagToField := make(map[string]int)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		tagName, _ := parseStructTag(field)
		if tagName == "-" {
			continue
		}
		if tagName == "" {
			tagName = field.Name
		}

		tagToField[tagName] = i
	}

	// Set values from the map
	for key, value := range dataMap {
		if fieldIndex, ok := tagToField[key]; ok {
			fieldValue := target.Field(fieldIndex)
			if err := setValue(fieldValue, value); err != nil {
				return fmt.Errorf("field %s: %w", key, err)
			}
		}
	}

	return nil
}

func setSlice(target reflect.Value, dataSlice []interface{}) error {
	slice := reflect.MakeSlice(target.Type(), len(dataSlice), len(dataSlice))

	for i, item := range dataSlice {
		elem := slice.Index(i)
		if err := setValue(elem, item); err != nil {
			return fmt.Errorf("index %d: %w", i, err)
		}
	}

	target.Set(slice)
	return nil
}

func setMap(target reflect.Value, dataMap map[string]interface{}) error {
	if target.Type().Key().Kind() != reflect.String {
		return fmt.Errorf("only maps with string keys are supported")
	}

	mapValue := reflect.MakeMap(target.Type())
	elemType := target.Type().Elem()

	for key, value := range dataMap {
		elem := reflect.New(elemType).Elem()
		if err := setValue(elem, value); err != nil {
			return fmt.Errorf("key %s: %w", key, err)
		}
		mapValue.SetMapIndex(reflect.ValueOf(key), elem)
	}

	target.Set(mapValue)
	return nil
}

func setInt(target reflect.Value, data interface{}) error {
	switch v := data.(type) {
	case int:
		target.SetInt(int64(v))
	case int64:
		target.SetInt(v)
	case float64:
		target.SetInt(int64(v))
	default:
		return fmt.Errorf("cannot unmarshal %T into int", data)
	}
	return nil
}

func setUint(target reflect.Value, data interface{}) error {
	switch v := data.(type) {
	case uint:
		target.SetUint(uint64(v))
	case uint64:
		target.SetUint(v)
	case int:
		if v < 0 {
			return fmt.Errorf("cannot unmarshal negative value into uint")
		}
		target.SetUint(uint64(v))
	case float64:
		if v < 0 {
			return fmt.Errorf("cannot unmarshal negative value into uint")
		}
		target.SetUint(uint64(v))
	default:
		return fmt.Errorf("cannot unmarshal %T into uint", data)
	}
	return nil
}

func setFloat(target reflect.Value, data interface{}) error {
	switch v := data.(type) {
	case float64:
		target.SetFloat(v)
	case float32:
		target.SetFloat(float64(v))
	case int:
		target.SetFloat(float64(v))
	case int64:
		target.SetFloat(float64(v))
	default:
		return fmt.Errorf("cannot unmarshal %T into float", data)
	}
	return nil
}

// parseStructTag extracts the field name from struct tags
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
