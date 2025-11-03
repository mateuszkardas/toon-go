package encode

import (
	"fmt"
)

// EncodeValue encodes a normalized JSON value to TOON format
func EncodeValue(value interface{}, indent int, delimiter byte, lengthMarker string) string {
	if IsPrimitive(value) {
		return EncodePrimitive(value, delimiter)
	}

	writer := NewLineWriter(indent)

	if arr, ok := value.([]interface{}); ok {
		EncodeArray("", arr, writer, 0, delimiter, lengthMarker)
	} else if obj, ok := value.(map[string]interface{}); ok {
		EncodeObject(obj, writer, 0, delimiter, lengthMarker)
	}

	return writer.String()
}

// EncodeObject encodes a JSON object
func EncodeObject(obj map[string]interface{}, writer *LineWriter, depth int, delimiter byte, lengthMarker string) {
	for key, value := range obj {
		EncodeKeyValuePair(key, value, writer, depth, delimiter, lengthMarker)
	}
}

// EncodeKeyValuePair encodes a single key-value pair
func EncodeKeyValuePair(key string, value interface{}, writer *LineWriter, depth int, delimiter byte, lengthMarker string) {
	encodedKey := EncodeKey(key)

	if IsPrimitive(value) {
		writer.Push(depth, fmt.Sprintf("%s: %s", encodedKey, EncodePrimitive(value, delimiter)))
	} else if arr, ok := value.([]interface{}); ok {
		EncodeArray(key, arr, writer, depth, delimiter, lengthMarker)
	} else if obj, ok := value.(map[string]interface{}); ok {
		if len(obj) == 0 {
			writer.Push(depth, encodedKey+":")
		} else {
			writer.Push(depth, encodedKey+":")
			EncodeObject(obj, writer, depth+1, delimiter, lengthMarker)
		}
	}
}

// EncodeArray encodes a JSON array
func EncodeArray(key string, arr []interface{}, writer *LineWriter, depth int, delimiter byte, lengthMarker string) {
	if len(arr) == 0 {
		header := FormatHeader(0, HeaderOptions{
			Key:          key,
			Delimiter:    delimiter,
			LengthMarker: lengthMarker,
		})
		writer.Push(depth, header)
		return
	}

	// Primitive array
	if IsArrayOfPrimitives(arr) {
		formatted := EncodeInlineArrayLine(arr, delimiter, key, lengthMarker)
		writer.Push(depth, formatted)
		return
	}

	// Array of arrays (all primitives)
	if IsArrayOfArrays(arr) {
		allPrimitiveArrays := true
		for _, item := range arr {
			if itemArr, ok := item.([]interface{}); ok {
				if !IsArrayOfPrimitives(itemArr) {
					allPrimitiveArrays = false
					break
				}
			}
		}
		if allPrimitiveArrays {
			EncodeArrayOfArraysAsListItems(key, arr, writer, depth, delimiter, lengthMarker)
			return
		}
	}

	// Array of objects
	if IsArrayOfObjects(arr) {
		objects := make([]map[string]interface{}, len(arr))
		for i, item := range arr {
			objects[i] = item.(map[string]interface{})
		}
		header := ExtractTabularHeader(objects)
		if header != nil {
			EncodeArrayOfObjectsAsTabular(key, objects, header, writer, depth, delimiter, lengthMarker)
		} else {
			EncodeMixedArrayAsListItems(key, arr, writer, depth, delimiter, lengthMarker)
		}
		return
	}

	// Mixed array: fallback to expanded format
	EncodeMixedArrayAsListItems(key, arr, writer, depth, delimiter, lengthMarker)
}

// EncodeInlineArrayLine encodes an inline primitive array
func EncodeInlineArrayLine(arr []interface{}, delimiter byte, key string, lengthMarker string) string {
	header := FormatHeader(len(arr), HeaderOptions{
		Key:          key,
		Delimiter:    delimiter,
		LengthMarker: lengthMarker,
	})
	if len(arr) == 0 {
		return header
	}
	joinedValue := EncodeAndJoinPrimitives(arr, delimiter)
	return fmt.Sprintf("%s %s", header, joinedValue)
}

// EncodeArrayOfArraysAsListItems encodes array of arrays in expanded format
func EncodeArrayOfArraysAsListItems(key string, arr []interface{}, writer *LineWriter, depth int, delimiter byte, lengthMarker string) {
	header := FormatHeader(len(arr), HeaderOptions{
		Key:          key,
		Delimiter:    delimiter,
		LengthMarker: lengthMarker,
	})
	writer.Push(depth, header)

	for _, item := range arr {
		if itemArr, ok := item.([]interface{}); ok && IsArrayOfPrimitives(itemArr) {
			inline := EncodeInlineArrayLine(itemArr, delimiter, "", lengthMarker)
			writer.PushListItem(depth+1, inline)
		}
	}
}

// ExtractTabularHeader extracts common keys from an array of objects
func ExtractTabularHeader(objects []map[string]interface{}) []string {
	if len(objects) == 0 {
		return nil
	}

	firstObj := objects[0]
	if len(firstObj) == 0 {
		return nil
	}

	// Get keys from first object
	var firstKeys []string
	for key := range firstObj {
		firstKeys = append(firstKeys, key)
	}

	if IsTabularArray(objects, firstKeys) {
		return firstKeys
	}

	return nil
}

// IsTabularArray checks if an array of objects can be represented as a table
func IsTabularArray(objects []map[string]interface{}, header []string) bool {
	for _, obj := range objects {
		if len(obj) != len(header) {
			return false
		}

		for _, key := range header {
			value, exists := obj[key]
			if !exists {
				return false
			}
			if !IsPrimitive(value) {
				return false
			}
		}
	}
	return true
}

// EncodeArrayOfObjectsAsTabular encodes an array of objects in tabular format
func EncodeArrayOfObjectsAsTabular(key string, objects []map[string]interface{}, header []string, writer *LineWriter, depth int, delimiter byte, lengthMarker string) {
	formattedHeader := FormatHeader(len(objects), HeaderOptions{
		Key:          key,
		Fields:       header,
		Delimiter:    delimiter,
		LengthMarker: lengthMarker,
	})
	writer.Push(depth, formattedHeader)

	for _, obj := range objects {
		values := make([]interface{}, len(header))
		for i, key := range header {
			values[i] = obj[key]
		}
		joinedValue := EncodeAndJoinPrimitives(values, delimiter)
		writer.Push(depth+1, joinedValue)
	}
}

// EncodeMixedArrayAsListItems encodes a mixed array in expanded format
func EncodeMixedArrayAsListItems(key string, arr []interface{}, writer *LineWriter, depth int, delimiter byte, lengthMarker string) {
	header := FormatHeader(len(arr), HeaderOptions{
		Key:          key,
		Delimiter:    delimiter,
		LengthMarker: lengthMarker,
	})
	writer.Push(depth, header)

	for _, item := range arr {
		EncodeListItemValue(item, writer, depth+1, delimiter, lengthMarker)
	}
}

// EncodeListItemValue encodes a single list item
func EncodeListItemValue(value interface{}, writer *LineWriter, depth int, delimiter byte, lengthMarker string) {
	if IsPrimitive(value) {
		writer.PushListItem(depth, EncodePrimitive(value, delimiter))
	} else if arr, ok := value.([]interface{}); ok {
		if IsArrayOfPrimitives(arr) {
			inline := EncodeInlineArrayLine(arr, delimiter, "", lengthMarker)
			writer.PushListItem(depth, inline)
		} else {
			header := FormatHeader(len(arr), HeaderOptions{
				Delimiter:    delimiter,
				LengthMarker: lengthMarker,
			})
			writer.PushListItem(depth, header)
			for _, item := range arr {
				EncodeListItemValue(item, writer, depth+1, delimiter, lengthMarker)
			}
		}
	} else if obj, ok := value.(map[string]interface{}); ok {
		EncodeObjectAsListItem(obj, writer, depth, delimiter, lengthMarker)
	}
}

// EncodeObjectAsListItem encodes an object as a list item
func EncodeObjectAsListItem(obj map[string]interface{}, writer *LineWriter, depth int, delimiter byte, lengthMarker string) {
	if len(obj) == 0 {
		writer.Push(depth, "-")
		return
	}

	// Get first key-value
	var firstKey string
	var firstValue interface{}
	for k, v := range obj {
		firstKey = k
		firstValue = v
		break
	}

	encodedKey := EncodeKey(firstKey)

	if IsPrimitive(firstValue) {
		writer.PushListItem(depth, fmt.Sprintf("%s: %s", encodedKey, EncodePrimitive(firstValue, delimiter)))
	} else if arr, ok := firstValue.([]interface{}); ok {
		if IsArrayOfPrimitives(arr) {
			formatted := EncodeInlineArrayLine(arr, delimiter, firstKey, lengthMarker)
			writer.PushListItem(depth, formatted)
		} else if IsArrayOfObjects(arr) {
			objects := make([]map[string]interface{}, len(arr))
			for i, item := range arr {
				if obj, ok := item.(map[string]interface{}); ok {
					objects[i] = obj
				}
			}
			header := ExtractTabularHeader(objects)
			if header != nil {
				formattedHeader := FormatHeader(len(arr), HeaderOptions{
					Key:          firstKey,
					Fields:       header,
					Delimiter:    delimiter,
					LengthMarker: lengthMarker,
				})
				writer.PushListItem(depth, formattedHeader)
				for _, obj := range objects {
					values := make([]interface{}, len(header))
					for i, key := range header {
						values[i] = obj[key]
					}
					joinedValue := EncodeAndJoinPrimitives(values, delimiter)
					writer.Push(depth+1, joinedValue)
				}
			} else {
				writer.PushListItem(depth, fmt.Sprintf("%s[%d]:", encodedKey, len(arr)))
				for _, item := range arr {
					if obj, ok := item.(map[string]interface{}); ok {
						EncodeObjectAsListItem(obj, writer, depth+1, delimiter, lengthMarker)
					}
				}
			}
		} else {
			writer.PushListItem(depth, fmt.Sprintf("%s[%d]:", encodedKey, len(arr)))
			for _, item := range arr {
				EncodeListItemValue(item, writer, depth+1, delimiter, lengthMarker)
			}
		}
	} else if nestedObj, ok := firstValue.(map[string]interface{}); ok {
		if len(nestedObj) == 0 {
			writer.PushListItem(depth, encodedKey+":")
		} else {
			writer.PushListItem(depth, encodedKey+":")
			EncodeObject(nestedObj, writer, depth+2, delimiter, lengthMarker)
		}
	}

	// Encode remaining keys
	remaining := make(map[string]interface{})
	for k, v := range obj {
		if k != firstKey {
			remaining[k] = v
		}
	}
	for k, v := range remaining {
		EncodeKeyValuePair(k, v, writer, depth+1, delimiter, lengthMarker)
	}
}
