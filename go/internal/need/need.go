// Package need panics when a part lacks a field it needs, naming the field
// Go-path style: "<pkg>.<Type>.<Field>[i] needs a/an X", or when the caller set a
// field the part writes itself.
package need

import (
	"reflect"
	"strconv"
)

// Field panics when value is ""; what carries its own article because a vowel rule would write "an URL".
func Field[S ~string](path, what string, value S) {
	if value == "" {
		panic(path + " needs " + what)
	}
}

func Some[T any](path, what string, values []T) {
	if len(values) == 0 {
		panic(path + " needs " + what)
	}
}

func At(path string, i int) string {
	return path + "[" + strconv.Itoa(i) + "]"
}

// Unset panics when the caller set a field of its element that the part writes itself, value being that field, in the
// words thtml's analyzer says it in where it sees the literal: here for the element built apart, which the analyzer
// cannot follow.
func Unset[T any](part, element, field string, value T) {
	if !reflect.ValueOf(&value).Elem().IsZero() {
		panic(part + " writes its " + element + "'s " + field + " itself: leave " + field + " out, and set what the part's own fields offer")
	}
}
