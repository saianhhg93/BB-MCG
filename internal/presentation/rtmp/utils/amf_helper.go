// Open-sourced by BaoLT

// AMFArrayValues returns the elements of an AS3 Array in index order. Flash encodes such an array as an ECMA array, a map
// with the indexes as string keys, and H5 as a strict array.

package utils

import (
	"sort"
	"strconv"

	amf0 "github.com/yutopp/go-amf0"
)

func NormalizeAMFMap(raw interface{}) map[string]interface{} {
	switch typed := raw.(type) {
	case map[string]interface{}:
		return typed
	case amf0.ECMAArray:
		return map[string]interface{}(typed)
	default:
		return nil
	}
}

func AMFArrayValues(raw interface{}) []interface{} {
	if items, ok := raw.([]interface{}); ok {
		return items
	}
	entries := NormalizeAMFMap(raw)
	indexes := make([]int, 0, len(entries))
	for key := range entries {
		if index, err := strconv.Atoi(key); err == nil && index >= 0 && strconv.Itoa(index) == key {
			indexes = append(indexes, index)
		}
	}
	sort.Ints(indexes)
	values := make([]interface{}, 0, len(indexes))
	for _, index := range indexes {
		values = append(values, entries[strconv.Itoa(index)])
	}
	return values
}

func ParseStatString(value interface{}) int {
	if value == nil {
		return 0
	}
	switch typed := value.(type) {
	case string:
		if typed == "" {
			return 0
		}
		parsed, err := strconv.Atoi(typed)
		if err != nil || parsed < 0 {
			return 0
		}
		return parsed
	case float64:
		if typed < 0 {
			return 0
		}
		return int(typed)
	default:
		return 0
	}
}
