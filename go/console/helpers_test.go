package console_test

import (
	"fmt"
	"os"
	"path/filepath"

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
