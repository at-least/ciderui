//go:build browser

package browser

import (
	"os"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/records"
)

func thisRepo(t *testing.T) kit.Repo {
	t.Helper()
	repo, err := kit.FindRepo(".")
	if err != nil {
		t.Fatalf("kit.FindRepo(.): %v", err)
	}
	return repo
}

// inImage is harness.InImage, which this package's tests cannot import: harness imports browser
func inImage(t *testing.T) bool {
	t.Helper()
	in, err := records.InImage(os.Getenv(records.ContainerEnv))
	if err != nil {
		t.Fatal(err)
	}
	return in
}

const unservedFont = "browser: font missing.woff2: "

const missingFont = `@font-face{font-family:Missing;src:url(fonts/missing.woff2) format("woff2")}`

func TestOpenFailsWhenAFontFileIsMissing(t *testing.T) {
	page, err := Launch(t, thisRepo(t), inImage(t)).Open(missingFont, `<p style="font-family: Missing">text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight})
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

func TestTheNextCallOnAPageReturnsARequestItCouldNotServeOnce(t *testing.T) {
	page, err := Launch(t, thisRepo(t), inImage(t)).Open("", `<p>text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight})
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
		if _, err := page.page.Evaluate(`(url) => fetch(url).catch(() => null)`, fontsOrigin+"missing.woff2"); err != nil {
			t.Fatalf("ask for the missing font before %s: %v", call.name, err)
		}
		if err := call.err(); err == nil || !strings.Contains(err.Error(), unservedFont) {
			t.Errorf("%s after a font file went unserved = %v, want an error holding %q", call.name, err, unservedFont)
		}
		if err := call.err(); err != nil {
			t.Errorf("%s again = %v, want nil: the unserved font was returned already", call.name, err)
		}
	}
	if _, err := page.page.Evaluate(`(url) => fetch(url).catch(() => null)`, fontsOrigin+"missing.woff2"); err != nil {
		t.Fatalf("ask for the missing font before Close: %v", err)
	}
	if err := page.Close(); err == nil || !strings.Contains(err.Error(), unservedFont) {
		t.Errorf("Close after a font file went unserved = %v, want an error holding %q", err, unservedFont)
	}
}

func TestOpenSitesPageReturnsAFileItsDirectoryLacks(t *testing.T) {
	const origin = "https://check.test/"
	page, err := Launch(t, thisRepo(t), inImage(t)).OpenSite(origin, t.TempDir(), DefaultWidth, DefaultHeight)
	if err != nil {
		t.Fatalf("OpenSite(an empty directory): %v", err)
	}
	want := "browser: site index.html: "
	if err := page.Go(origin); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("Go(%s) of an empty directory = %v, want an error holding %q", origin, err, want)
	}
	if err := page.Close(); err != nil {
		t.Errorf("Close after Go gave the missing index.html = %v, want nil", err)
	}
}

func TestOpenServesTheFontsOfTheDirectoryLaunchWasGiven(t *testing.T) {
	const face = `@font-face{font-family:Inter;src:url(fonts/inter-roman-latin.woff2) format("woff2")}`
	launched := Launch(t, thisRepo(t), inImage(t))
	pool := NewPool(t, thisRepo(t), 1, inImage(t))
	for _, tc := range []struct {
		name    string
		open    func() (*Page, error)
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
			other, err := launch(t, t.TempDir(), inImage(t))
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

func TestReadFailsForANameItDoesNotKnow(t *testing.T) {
	page, err := Launch(t, thisRepo(t), inImage(t)).Open("", `<p style="color: rgb(1, 2, 3)">text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight})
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

func TestReadDropsTheStateItForcedWhenTheReadFails(t *testing.T) {
	page, err := Launch(t, thisRepo(t), inImage(t)).Open(`p{color:rgb(1, 2, 3)}p:hover{color:rgb(9, 9, 9)}`, `<p>text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight})
	if err != nil {
		t.Fatalf("Open(a page with a paragraph that changes color under the pointer): %v", err)
	}
	before := styleCount(t, page)
	if _, err = page.Read("p", []string{"colr"}, ReadOptions{State: []string{"hover"}}); err == nil {
		t.Fatalf("Read(p, colr, hover forced) = nil, want the unknown name to fail it")
	}
	values, readErr := page.Read("p", []string{"color"}, ReadOptions{})
	if readErr != nil || values["color"] != "rgb(1, 2, 3)" {
		t.Errorf("Read(p, color) after a failed read that forced hover = (%v, %v), want the color rgb(1, 2, 3) of an element under no pointer", values, readErr)
	}
	if after := styleCount(t, page); after != before {
		t.Errorf("style elements after a failed read that forced a state = %s, want the %s before it", after, before)
	}
	if closeErr := page.Close(); closeErr != nil {
		t.Errorf("Close of the page = %v, want nil", closeErr)
	}
}

func TestAPageOpenedWithTouchMatchesNoHover(t *testing.T) {
	page, err := Launch(t, thisRepo(t), inImage(t)).Open("", `<p>text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight, Touch: true})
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

func TestAPageOpenedForcedColorsMatchesForcedColorsActive(t *testing.T) {
	page, err := Launch(t, thisRepo(t), inImage(t)).Open("", `<p>text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight, ForcedColors: true})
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

// both at once: reduced transparency is set over the page's own CDP session, contrast by Playwright's, and neither may undo the other
func TestAPageOpenedWithIncreasedContrastAndReducedTransparencyMatchesBoth(t *testing.T) {
	page, err := Launch(t, thisRepo(t), inImage(t)).Open("", `<p>text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight, IncreasedContrast: true, ReducedTransparency: true})
	if err != nil {
		t.Fatalf("Open(a page for increased contrast and reduced transparency): %v", err)
	}
	for _, query := range []string{"(prefers-contrast: more)", "(prefers-reduced-transparency: reduce)"} {
		on, matchErr := page.Matches(query)
		if matchErr != nil || !on {
			t.Errorf("Matches(%s) on a page opened with IncreasedContrast and ReducedTransparency = (%v, %v), want (true, nil)", query, on, matchErr)
		}
	}
	if closeErr := page.Close(); closeErr != nil {
		t.Errorf("Close of the page = %v, want nil", closeErr)
	}
}

func TestResizeKeepsTheHeightThePageWasOpenedWith(t *testing.T) {
	page, err := Launch(t, thisRepo(t), inImage(t)).Open("", `<p>text</p>`, Options{Width: DefaultWidth, Height: 640})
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

func TestReadForcesTheStateAskedForAndDropsItAfterTheRead(t *testing.T) {
	page, err := Launch(t, thisRepo(t), inImage(t)).Open(`p{color:rgb(1, 2, 3)}p:hover{color:rgb(9, 9, 9)}`, `<p>text</p>`, Options{Width: DefaultWidth, Height: DefaultHeight})
	if err != nil {
		t.Fatalf("Open(a page with a paragraph that changes color under the pointer): %v", err)
	}
	before := styleCount(t, page)
	hovered, err := page.Read("p", []string{"color"}, ReadOptions{State: []string{"hover"}})
	if err != nil || hovered["color"] != "rgb(9, 9, 9)" {
		t.Errorf("Read(p, color, hover forced) = (%v, %v), want the hover color rgb(9, 9, 9)", hovered, err)
	}
	own, err := page.Read("p", []string{"color"}, ReadOptions{})
	if err != nil || own["color"] != "rgb(1, 2, 3)" {
		t.Errorf("Read(p, color) after a read that forced hover = (%v, %v), want the color rgb(1, 2, 3) of an element under no pointer", own, err)
	}
	if after := styleCount(t, page); after != before {
		t.Errorf("style elements after a read that forced a state = %s, want the %s before it", after, before)
	}
	if _, err := page.Read("#nowhere", []string{"color"}, ReadOptions{State: []string{"hover"}}); err == nil || !strings.Contains(err.Error(), "browser: no element for #nowhere") {
		t.Errorf("Read(#nowhere, color, hover forced) = %v, want an error holding %q", err, "browser: no element for #nowhere")
	}
	if closeErr := page.Close(); closeErr != nil {
		t.Errorf("Close of the page = %v, want nil", closeErr)
	}
}

// styleCount is how many style elements the page holds, as text
func styleCount(t *testing.T, page *Page) string {
	t.Helper()
	count, err := page.Evaluate(`() => String(document.querySelectorAll('style').length)`, nil)
	if err != nil {
		t.Fatalf("the page's style elements: %v", err)
	}
	text, ok := count.(string)
	if !ok {
		t.Fatalf("the page's style elements gave %v", count)
	}
	return text
}
