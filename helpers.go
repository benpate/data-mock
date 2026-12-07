package mockdb

import (
	"reflect"
	"strings"
)

// findField walks a struct along a dotted bson-tag path and returns the matching field's type, value, and TRUE if found.
func findField(structure reflect.Type, value reflect.Value, bson string) (reflect.Type, reflect.Value, bool) {

	// RULE: Only a struct has fields to search. A path into anything else matches nothing.
	if structure.Kind() != reflect.Struct {
		return structure, value, false
	}

	first, rest := split(bson)

	// Search every field in the structure
	for index := 0; index < structure.NumField(); index = index + 1 {

		field := structure.Field(index)
		name, inline, ok := bsonName(field)

		if !ok {
			continue
		}

		// An inline struct's fields sit in the outer document, so the whole path is searched inside it
		if inline {

			if fieldType, fieldValue, found := findField(field.Type, value.Field(index), bson); found {
				return fieldType, fieldValue, true
			}

			continue
		}

		// Skip fields whose bson name is not the path's next segment
		if first != name {
			continue
		}

		if rest == "" {
			return field.Type, value.Field(index), true
		}

		return findField(field.Type, value.Field(index), rest)
	}

	return structure, value, false
}

// bsonName returns the name a struct field is stored under, whether BSON stores its fields inline
// instead, and TRUE if BSON stores the field at all
func bsonName(field reflect.StructField) (string, bool, bool) {

	// RULE: BSON never stores an unexported field, and reflect cannot read one
	if !field.IsExported() {
		return "", false, false
	}

	// RULE: A field with no bson tag is never matched
	tag, ok := field.Tag.Lookup("bson")

	if !ok {
		return "", false, false
	}

	name, options, _ := strings.Cut(tag, ",")
	return name, isInline(options), true
}

// isInline returns TRUE if a bson tag's options include "inline"
func isInline(options string) bool {

	for option := range strings.SplitSeq(options, ",") {
		if option == "inline" {
			return true
		}
	}

	return false
}

// split divides a dotted path into its first segment and the remainder (empty when there is no dot).
func split(input string) (string, string) {
	index := strings.Index(input, ".")

	if index == -1 {
		return input, ""
	}

	first := input[:index]
	rest := input[index+1:]

	return first, rest
}
