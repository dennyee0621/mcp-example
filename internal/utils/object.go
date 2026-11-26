package utils

import (
	"reflect"
)

func HasEmptyStringField(v any) bool {
	rv := reflect.ValueOf(v)

	// Handle pointer
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return true
		}
		rv = rv.Elem()
	}

	if rv.Kind() != reflect.Struct {
		return false
	}

	for i := 0; i < rv.NumField(); i++ {
		field := rv.Field(i)

		if field.Kind() == reflect.String && field.String() == "" {
			return true
		}
	}

	return false
}
