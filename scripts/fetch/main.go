// Command fetch is run by the test image's build, so a run in the image reaches no network for the pinned tools
// and Playwright's driver.
package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/at-least/ciderui/internal/pinned"
	"github.com/mxschmitt/playwright-go"
)

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/fetch")
		os.Exit(2)
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	pinned.Tools = pinned.New(cacheDir, os.Environ(), http.DefaultClient)
	if err := pinned.Tools.Fetch(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// the browsers are the image's own, Playwright's at the driver's version
	if err := playwright.Install(&playwright.RunOptions{SkipInstallBrowsers: true}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
