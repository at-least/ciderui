package console_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	g "maragu.dev/gomponents"
)

// not the reader example.Check compares with: it trims each line
func readRaw(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("../../components", path))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// returns "" when node rendered without a panic, so each Test judges the value
func panicOf(node g.Node) (message string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			message = fmt.Sprint(recovered)
		}
	}()
	example.Render(node)
	return ""
}
