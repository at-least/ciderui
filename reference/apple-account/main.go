// Command apple-account reads Apple Account's pages (account.apple.com), read and
// checked by internal/signedin's command line, App Store Connect's (../asc):
//
//	go run ./reference/apple-account --login | --run <spec> | <spec> | --save <spec> <file> | --check <spec>
package main

import (
	"fmt"
	"os"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/signedin"
	"github.com/at-least/ciderui/reference/apple-account/pages"
	"github.com/at-least/ciderui/reference/apple-account/results"
)

func main() {
	repo, err := kit.FindRepo(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	site := signedin.Site{Name: "apple-account", Origin: "https://account.apple.com", Specs: pages.Specs, Records: results.Pages}
	os.Exit(signedin.CLI(site, signedin.Process{Args: os.Args[1:], Repo: repo, Home: home, Stdout: os.Stdout, Stderr: os.Stderr}))
}
