// Command build-css writes dist/<set>.css, the stylesheet a site links, and the Zola
// theme's own zola/static/ciderui-zola.css, from the sources.
package main

import (
	"fmt"
	"os"

	"github.com/at-least/ciderui/internal/kit"
)

const usage = "usage: go run ./scripts/build-css"

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := kit.WriteAll(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
