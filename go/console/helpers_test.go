package console_test

import (
	"os"
	"path/filepath"
	"strings"
)

// @trap: not the reader example.Check compares with: it trims each line
func readRaw(path string) string {
	raw, err := os.ReadFile(filepath.Join("../../components", path))
	if err != nil {
		panic(err)
	}
	return string(raw)
}

// @invariant: read from the example: a data: URL too long to copy
func exampleSrc(path, alt string) string {
	raw := readRaw(path)
	at := strings.Index(raw, `" alt="`+alt+`"`)
	start := strings.LastIndex(raw[:at], `src="`) + len(`src="`)
	return raw[start:at]
}
