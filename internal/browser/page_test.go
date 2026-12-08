//go:build browser

package browser

import (
	"strings"
	"testing"
)

const unservedFont = "browser: font missing.woff2: "

// missingFont is a stylesheet whose one face names a file fonts/ does not hold
const missingFont = `@font-face{font-family:Missing;src:url(fonts/missing.woff2) format("woff2")}`

// a page drawn in a fallback face is no page to read: the open that asked for the font fails, with the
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

// a request that goes unanswered after the open is returned by the next call on that page, whichever it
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

// a site's page owns the requests its directory cannot answer, heard when the page is closed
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

// Open serves the fonts of the directory Launch gives and no other: a browser launched for the test and
// one a pool lends load a face of a font there, and one launched with a directory that lacks the file
// fails the open naming it (TestOpenFailsWhenAFontFileIsMissing)
func TestOpenServesTheFontsOfTheDirectoryLaunchWasGiven(t *testing.T) {
	const face = `@font-face{font-family:Inter;src:url(fonts/inter-roman-latin.woff2) format("woff2")}`
	launched := Launch(t)
	pool := NewPool(t, 1)
	for _, tc := range []struct {
		name string
		open func() (*Page, error)
		// wantErr is set where the directory Launch gave lacks the file
		wantErr string
	}{
		{name: "a browser launched for the test", open: func() (*Page, error) {
			return launched.Open(face, `<p style="font-family: Inter">text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight})
		}},
		{name: "a browser a pool lends", open: func() (*Page, error) {
			var opened *Page
			err := pool.Use(func(lent *Browser) error {
				page, err := lent.Open(face, `<p style="font-family: Inter">text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight})
				opened = page
				return err
			})
			return opened, err
		}},
		{name: "a browser launched with a directory that lacks the font", wantErr: "browser: font inter-roman-latin.woff2: ", open: func() (*Page, error) {
			other, err := launch(t, t.TempDir())
			if err != nil {
				return nil, err
			}
			return other.Open(face, `<p style="font-family: Inter">text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight})
		}},
	} {
		page, err := tc.open()
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("Open(a page whose font is not in the directory Launch gave) on %s = %v, want an error holding %q", tc.name, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Fatalf("Open(a page whose font is in the fonts directory) on %s = %v, want nil", tc.name, err)
		}
		loaded, err := page.Evaluate(`() => document.fonts.check('16px Inter')`, nil)
		if err != nil {
			t.Fatalf("document.fonts.check(16px Inter) on %s: %v", tc.name, err)
		}
		if loaded != true {
			t.Errorf("document.fonts.check('16px Inter') on %s = %v, want true", tc.name, loaded)
		}
		if err := page.Close(); err != nil {
			t.Errorf("Close of the page on %s = %v, want nil", tc.name, err)
		}
	}
}

// a name that is no property, box, focused or hit fails the read: a misspelt one read "" before,
// and a recording held it
func TestReadFailsForANameItDoesNotKnow(t *testing.T) {
	page, err := Launch(t).Open("", `<p style="color: rgb(1, 2, 3)">text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight})
	if err != nil {
		t.Fatalf("Open(a page with a paragraph): %v", err)
	}
	for _, name := range []string{"colr", "box-bottom", ""} {
		_, err = page.Read("p", []string{"color", name}, ReadOptions{})
		if err == nil || !strings.Contains(err.Error(), "unknown property "+name) {
			t.Errorf("Read(p, [color, %q]) = %v, want an error holding %q", name, err, "unknown property "+name)
		}
	}
	got, err := page.Read("p", []string{"color", "--not-set", "box-width", "focused"}, ReadOptions{})
	if err != nil || got["color"] != "rgb(1, 2, 3)" || got["--not-set"] != "" || got["focused"] != "false" || !strings.HasSuffix(got["box-width"], "px") {
		t.Errorf("Read(p, [color, --not-set, box-width, focused]) = (%v, %v), want color rgb(1, 2, 3), an empty --not-set, focused false and a box-width in px", got, err)
	}
	if closeErr := page.Close(); closeErr != nil {
		t.Errorf("Close of the page = %v, want nil", closeErr)
	}
}

// a read that fails after it forced a state leaves the element as it found it: the state dropped and
// the still tag gone, where one left forced kept its hover style for every read after
func TestReadDropsTheStateItForcedWhenTheReadFails(t *testing.T) {
	page, err := Launch(t).Open(`p{color:rgb(1, 2, 3)}p:hover{color:rgb(9, 9, 9)}`, `<p>text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight})
	if err != nil {
		t.Fatalf("Open(a page with a paragraph that changes color under the pointer): %v", err)
	}
	if _, err = page.Read("p", []string{"colr"}, ReadOptions{State: []string{"hover"}}); err == nil {
		t.Fatalf("Read(p, colr, hover forced) = nil, want the unknown name to fail it")
	}
	values, readErr := page.Read("p", []string{"color"}, ReadOptions{})
	if readErr != nil || values["color"] != "rgb(1, 2, 3)" {
		t.Errorf("Read(p, color) after a failed read that forced hover = (%v, %v), want the color rgb(1, 2, 3) of an element under no pointer", values, readErr)
	}
	still, evalErr := page.Evaluate(`() => document.querySelector('[data-cui-still]') !== null`, nil)
	if evalErr != nil || still != false {
		t.Errorf("the still tag after a failed read that forced a state: there is one = %v (%v), want false", still, evalErr)
	}
	if closeErr := page.Close(); closeErr != nil {
		t.Errorf("Close of the page = %v, want nil", closeErr)
	}
}

// a page opened for touch has no hover: the DevTools protocol's touch emulation is what makes (hover: none)
// match, and Chromium ignores an emulated hover media feature
func TestAPageOpenedWithTouchMatchesNoHover(t *testing.T) {
	page, err := Launch(t).Open("", `<p>text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight, Touch: true})
	if err != nil {
		t.Fatalf("Open(a page for touch): %v", err)
	}
	hover, err := page.Matches("(hover: hover)")
	if err != nil || hover {
		t.Errorf("Matches((hover: hover)) on a page opened with Touch = (%v, %v), want (false, nil)", hover, err)
	}
	if closeErr := page.Close(); closeErr != nil {
		t.Errorf("Close of the page = %v, want nil", closeErr)
	}
}

// a page opened for forced colors has them active
func TestAPageOpenedForcedColorsMatchesForcedColorsActive(t *testing.T) {
	page, err := Launch(t).Open("", `<p>text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight, ForcedColors: true})
	if err != nil {
		t.Fatalf("Open(a page for forced colors): %v", err)
	}
	active, err := page.Matches("(forced-colors: active)")
	if err != nil || !active {
		t.Errorf("Matches((forced-colors: active)) on a page opened with ForcedColors = (%v, %v), want (true, nil)", active, err)
	}
	if closeErr := page.Close(); closeErr != nil {
		t.Errorf("Close of the page = %v, want nil", closeErr)
	}
}

// Resize sets the width and keeps the height the page was opened with
func TestResizeKeepsTheHeightThePageWasOpenedWith(t *testing.T) {
	page, err := Launch(t).Open("", `<p>text</p>`, Options{Width: DefaultWidth, Height: 640})
	if err != nil {
		t.Fatalf("Open(a page 640 high): %v", err)
	}
	if resizeErr := page.Resize(390); resizeErr != nil {
		t.Fatalf("Resize(390): %v", resizeErr)
	}
	size, err := page.Evaluate(`() => innerWidth + "x" + innerHeight`, nil)
	if err != nil {
		t.Fatalf("the page's size after Resize(390): %v", err)
	}
	if got, want := size, "390x640"; got != want {
		t.Errorf("the page's width x height after Resize(390) of a page opened 640 high = %v, want %q", got, want)
	}
	if closeErr := page.Close(); closeErr != nil {
		t.Errorf("Close of the page = %v, want nil", closeErr)
	}
}

// a read forces the state it is asked for on the element it names and drops it once read: the hover color
// is read with hover forced, the element's own after, and no still tag is left in the page
func TestReadForcesTheStateAskedForAndDropsItAfterTheRead(t *testing.T) {
	page, err := Launch(t).Open(`p{color:rgb(1, 2, 3)}p:hover{color:rgb(9, 9, 9)}`, `<p>text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight})
	if err != nil {
		t.Fatalf("Open(a page with a paragraph that changes color under the pointer): %v", err)
	}
	hovered, err := page.Read("p", []string{"color"}, ReadOptions{State: []string{"hover"}})
	if err != nil || hovered["color"] != "rgb(9, 9, 9)" {
		t.Errorf("Read(p, color, hover forced) = (%v, %v), want the hover color rgb(9, 9, 9)", hovered, err)
	}
	own, err := page.Read("p", []string{"color"}, ReadOptions{})
	if err != nil || own["color"] != "rgb(1, 2, 3)" {
		t.Errorf("Read(p, color) after a read that forced hover = (%v, %v), want the color rgb(1, 2, 3) of an element under no pointer", own, err)
	}
	still, err := page.Evaluate(`() => document.querySelector('[data-cui-still]') !== null`, nil)
	if err != nil || still != false {
		t.Errorf("a still tag is left after a read that forced a state: %v (%v), want false", still, err)
	}
	if _, err := page.Read("#nowhere", []string{"color"}, ReadOptions{State: []string{"hover"}}); err == nil || !strings.Contains(err.Error(), "browser: no element for #nowhere") {
		t.Errorf("Read(#nowhere, color, hover forced) = %v, want an error holding %q", err, "browser: no element for #nowhere")
	}
	if closeErr := page.Close(); closeErr != nil {
		t.Errorf("Close of the page = %v, want nil", closeErr)
	}
}
