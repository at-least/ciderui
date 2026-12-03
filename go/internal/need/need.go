// Package need panics when a part lacks a field it needs, naming the field
// Go-path style: "<pkg>.<Type>.<Field>[i] needs a/an X".
package need

import "strconv"

// Field panics when value is ""; what carries its own article because a vowel rule would write "an URL".
func Field(path, what, value string) {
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
