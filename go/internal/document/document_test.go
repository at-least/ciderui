package document_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/document"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

var errDiskFull = errors.New("disk full")

func basePage(title string, children g.Node) document.Page {
	return document.Page{
		Owner:      "Page",
		Lang:       "en",
		Title:      title,
		Stylesheet: "/ciderui.css",
		Head:       nil,
		Class:      "",
		BodyClass:  "",
		Children:   children,
	}
}

func catchPanic(run func()) (recovered any) {
	defer func() {
		recovered = recover()
	}()
	run()
	return nil
}

type failingNode struct{}

func (failingNode) Render(io.Writer) error { return errDiskFull }

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errDiskFull }

func TestPageRenderWritesDoctypeAndLang(t *testing.T) {
	page := basePage("Home", nil)
	page.Lang = "fr"
	var out strings.Builder
	if err := page.Render(&out); err != nil {
		t.Fatalf("Page.Render() unexpected error: %v", err)
	}
	got := out.String()
	wantPrefix := `<!doctype html><html lang="fr">`
	if !strings.HasPrefix(got, wantPrefix) {
		t.Errorf("Page.Render() = %q, want prefix %q", got, wantPrefix)
	}
}

func TestPageRenderWritesCharsetAndViewportMeta(t *testing.T) {
	var out strings.Builder
	if err := basePage("Home", nil).Render(&out); err != nil {
		t.Fatalf("Page.Render() unexpected error: %v", err)
	}
	got := out.String()
	for _, want := range []string{
		`<meta charset="utf-8">`,
		`<meta name="viewport" content="width=device-width, initial-scale=1">`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Page.Render() = %q, want substring %q", got, want)
		}
	}
}

func TestPageRenderEscapesTitleText(t *testing.T) {
	var out strings.Builder
	if err := basePage("Tom & Jerry <3", nil).Render(&out); err != nil {
		t.Fatalf("Page.Render() unexpected error: %v", err)
	}
	got := out.String()
	want := "<title>Tom &amp; Jerry &lt;3</title>"
	if !strings.Contains(got, want) {
		t.Errorf("Page.Render() = %q, want escaped title %q", got, want)
	}
}

func TestPageRenderPlacesStylesheetBeforeHead(t *testing.T) {
	page := basePage("Home", nil)
	page.Head = h.Link(h.Rel("stylesheet"), h.Href("/site.css"))
	var out strings.Builder
	if err := page.Render(&out); err != nil {
		t.Fatalf("Page.Render() unexpected error: %v", err)
	}
	got := out.String()
	sheetLink := `<link rel="stylesheet" href="/ciderui.css">`
	headLink := `<link rel="stylesheet" href="/site.css">`
	sheetPos := strings.Index(got, sheetLink)
	headPos := strings.Index(got, headLink)
	if sheetPos < 0 {
		t.Errorf("Page.Render() = %q, want stylesheet link %q", got, sheetLink)
	}
	if headPos < 0 {
		t.Errorf("Page.Render() = %q, want head node %q", got, headLink)
	}
	if sheetPos >= 0 && headPos >= 0 && sheetPos >= headPos {
		t.Errorf("Page.Render() placed stylesheet at %d after head at %d, want stylesheet before head", sheetPos, headPos)
	}
}

func TestPageRenderAppliesOptionalClasses(t *testing.T) {
	styled := basePage("Home", nil)
	styled.Class = "theme-dark"
	styled.BodyClass = "app-shell"
	var styledOut strings.Builder
	if err := styled.Render(&styledOut); err != nil {
		t.Fatalf("Page.Render() with classes unexpected error: %v", err)
	}
	gotStyled := styledOut.String()
	for _, want := range []string{`<html lang="en" class="theme-dark">`, `<body class="app-shell">`} {
		if !strings.Contains(gotStyled, want) {
			t.Errorf("Page.Render() with classes = %q, want substring %q", gotStyled, want)
		}
	}

	var plainOut strings.Builder
	if err := basePage("Home", nil).Render(&plainOut); err != nil {
		t.Fatalf("Page.Render() without classes unexpected error: %v", err)
	}
	gotPlain := plainOut.String()
	for _, want := range []string{`<html lang="en">`, `<body>`} {
		if !strings.Contains(gotPlain, want) {
			t.Errorf("Page.Render() without classes = %q, want substring %q", gotPlain, want)
		}
	}
}

func TestPageRenderWritesBodyChildren(t *testing.T) {
	var out strings.Builder
	if err := basePage("Home", h.Main(g.Text("Hello"))).Render(&out); err != nil {
		t.Fatalf("Page.Render() unexpected error: %v", err)
	}
	got := out.String()
	want := "<body><main>Hello</main></body>"
	if !strings.Contains(got, want) {
		t.Errorf("Page.Render() = %q, want body %q", got, want)
	}
}

func TestPageRenderPanicsOnAnEmptyField(t *testing.T) {
	for _, row := range []struct {
		name   string
		blank  func(*document.Page)
		panics string
	}{
		{"Lang", func(page *document.Page) { page.Lang = "" }, "site.Page needs a Lang"},
		{"Title", func(page *document.Page) { page.Title = "" }, "site.Page needs a Title"},
		{"Stylesheet", func(page *document.Page) { page.Stylesheet = "" }, "site.Page needs a Stylesheet"},
	} {
		page := basePage("Home", nil)
		page.Owner = "site.Page"
		row.blank(&page)
		got := catchPanic(func() {
			if err := page.Render(io.Discard); err != nil {
				t.Errorf("Page.Render() with empty %s returned error %v, want panic", row.name, err)
			}
		})
		if got != row.panics {
			t.Errorf("Page.Render() with empty %s panicked with %v, want %q", row.name, got, row.panics)
		}
	}
}

func TestPageRenderPanicsOnRefusedMarkup(t *testing.T) {
	page := basePage("Home", g.Group{
		h.Div(h.Class("cui-unknown-a")),
		h.Div(h.Class("cui-unknown-b")),
	})
	page.Owner = "site.Page"
	got := catchPanic(func() {
		if err := page.Render(io.Discard); err != nil {
			t.Errorf("Page.Render() with refused markup returned error %v, want panic", err)
		}
	})
	gotMsg, ok := got.(string)
	wantPrefix := "site.Page, refused by ciderui.CheckMarkup under go test: "
	if !ok || !strings.HasPrefix(gotMsg, wantPrefix) {
		t.Errorf("Page.Render() with refused markup panicked with %v, want prefix %q", got, wantPrefix)
	}
}

func TestPageRenderReturnsChildRenderError(t *testing.T) {
	err := basePage("Saved", failingNode{}).Render(io.Discard)
	if !errors.Is(err, errDiskFull) {
		t.Errorf("Page.Render() with failing child = %v, want %v", err, errDiskFull)
	}
}

func TestPageRenderWritesNothingWhenAChildFails(t *testing.T) {
	var out strings.Builder
	err := basePage("Saved", g.Group{h.Main(g.Text("Saved")), failingNode{}}).Render(&out)
	if !errors.Is(err, errDiskFull) {
		t.Errorf("Page.Render() with a failing child = %v, want %v", err, errDiskFull)
	}
	if out.Len() != 0 {
		t.Errorf("Page.Render() with a failing child wrote %q, want nothing", out.String())
	}
}

func TestPageRenderReturnsWriterError(t *testing.T) {
	err := basePage("Saved", nil).Render(failingWriter{})
	if !errors.Is(err, errDiskFull) {
		t.Errorf("Page.Render() to failing writer = %v, want %v", err, errDiskFull)
	}
}

func TestCheckPanicsOnRefusedMarkup(t *testing.T) {
	got := catchPanic(func() {
		document.Check("Example", `<div class="cui-unknown"></div>`)
	})
	gotMsg, ok := got.(string)
	wantPrefix := "Example, refused by ciderui.CheckMarkup under go test: "
	if !ok || !strings.HasPrefix(gotMsg, wantPrefix) || !strings.Contains(gotMsg, "cui-unknown") {
		t.Errorf("Check() on refused markup panicked with %v, want prefix %q mentioning %q", got, wantPrefix, "cui-unknown")
	}
}
