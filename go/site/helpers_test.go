package site_test

import (
	"fmt"

	"github.com/at-least/ciderui/go/internal/example"
	g "maragu.dev/gomponents"
)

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
