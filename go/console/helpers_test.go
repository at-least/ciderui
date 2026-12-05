package console_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/at-least/ciderui/go/internal/example"
	g "maragu.dev/gomponents"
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

// @invariant: returns "" when node rendered without a panic, so each Test judges the value
func panicOf(node g.Node) (message string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			message = fmt.Sprint(recovered)
		}
	}()
	example.Render(node)
	return ""
}
