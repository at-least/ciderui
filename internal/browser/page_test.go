//go:build browser

package browser

import (
	"strings"
	"testing"
)

const unservedFont = "browser: font missing.woff2: "

// @external: missingFont is a stylesheet whose one face names a file fonts/ does not hold
const missingFont = `@font-face{font-family:Missing;src:url(fonts/missing.woff2) format("woff2")}`

// @invariant: a page drawn in a fallback face is no page to read: the open that asked for the font fails, with the
// file that was not served and the face that did not load
func TestOpenFailsWhenAFontFileIsMissing(t *testing.T) {
	page, err := Launch(t).Open(missingFont, `<p style="font-family: Missing">text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight})
	if err == nil {
		t.Cleanup(func() {
			if closeErr := page.Close(); closeErr != nil {
				t.Error(closeErr)
			}
		})
		t.Fatalf("Open(a stylesheet whose font file is missing) = nil, want an error naming missing.woff2 and the face Missing")
	}
	for _, want := range []string{unservedFont, "browser: font face Missing "} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Open(a stylesheet whose font file is missing) = %q, want it to hold %q", err, want)
		}
	}
}

// @invariant: a request that goes unanswered after the open is returned by the next call on that page, whichever it
// is and its close included, in the goroutine of the page's user, and by that call alone
func TestTheNextCallOnAPageReturnsARequestItCouldNotServeOnce(t *testing.T) {
	page, err := Launch(t).Open("", `<p>text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight})
	if err != nil {
		t.Fatalf("Open(a page with no font): %v", err)
	}
	for _, call := range []struct {
		name string
		err  func() error
	}{
		{name: "Matches", err: func() error {
			_, err := page.Matches("(hover: hover)")
			return err
		}},
		{name: "Evaluate", err: func() error {
			_, err := page.Evaluate(`() => 1`, nil)
			return err
		}},
		{name: "Click", err: func() error { return page.Click("p") }},
		{name: "Press", err: func() error { return page.Press("Tab") }},
		{name: "Move", err: func() error { return page.Move(0, 0) }},
		{name: "Read", err: func() error {
			_, err := page.Read("p", []string{"color"}, ReadOptions{})
			return err
		}},
		{name: "Settle", err: page.Settle},
		{name: "Resize", err: func() error { return page.Resize(900) }},
	} {
		if _, err := page.Page.Evaluate(`(url) => fetch(url).catch(() => null)`, fontsOrigin+"missing.woff2"); err != nil {
			t.Fatalf("ask for the missing font before %s: %v", call.name, err)
		}
		if err := call.err(); err == nil || !strings.Contains(err.Error(), unservedFont) {
			t.Errorf("%s after a font file went unserved = %v, want an error holding %q", call.name, err, unservedFont)
		}
		if err := call.err(); err != nil {
			t.Errorf("%s again = %v, want nil: the unserved font was returned already", call.name, err)
		}
	}
	if _, err := page.Page.Evaluate(`(url) => fetch(url).catch(() => null)`, fontsOrigin+"missing.woff2"); err != nil {
		t.Fatalf("ask for the missing font before Close: %v", err)
	}
	if err := page.Close(); err == nil || !strings.Contains(err.Error(), unservedFont) {
		t.Errorf("Close after a font file went unserved = %v, want an error holding %q", err, unservedFont)
	}
}

// @invariant: a site's page owns the requests its directory cannot answer, heard when the page is closed
func TestOpenSitesPageReturnsAFileItsDirectoryLacks(t *testing.T) {
	const origin = "https://check.test/"
	page, err := Launch(t).OpenSite(origin, t.TempDir(), DefaultWidth, DefaultHeight)
	if err != nil {
		t.Fatalf("OpenSite(an empty directory): %v", err)
	}
	if _, err := page.Page.Goto(origin); err == nil {
		t.Errorf("Goto(%s) of an empty directory = nil, want the request aborted", origin)
	}
	want := "browser: site index.html: "
	if err := page.Close(); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("Close of a site's page whose index.html is missing = %v, want an error holding %q", err, want)
	}
}
