// Command asc reads App Store Connect's pages in a Chrome the owner signed in to (no
// headless browser can sign in): its pages hold the account's data. Its command line
// is internal/signedin's, over pages' specs and results/:
//
//	go run ./reference/asc --login | --run <spec> | <spec> | --save <spec> <file> | --check <spec>
package main

import (
	"fmt"
	"os"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/signedin"
	"github.com/at-least/ciderui/reference/asc/pages"
	"github.com/at-least/ciderui/reference/asc/results"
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
	site := signedin.Site{Name: "asc", Origin: "https://appstoreconnect.apple.com", Specs: pages.Specs, Records: results.Pages}
	os.Exit(signedin.CLI(site, signedin.Process{Args: os.Args[1:], Repo: repo, Home: home, Stdout: os.Stdout, Stderr: os.Stderr}))
}
