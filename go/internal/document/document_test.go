package document_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/go/internal/document"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

var errDiskFull = errors.New("disk full")

var home = document.Page{
	Owner:      "site.Page",
	Lang:       "en",
	Title:      "Home",
	Stylesheet: "/ciderui.css",
	Head:       nil,
	Class:      "",
	BodyClass:  "",
	Children:   nil,
}

// @invariant: panicOf returns what run panicked with, nil when it returned, so the test judges the value
func panicOf(run func()) (recovered any) {
	defer func() { recovered = recover() }()
	run()
	return nil
}

type failingNode struct{}

func (failingNode) Render(io.Writer) error { return errDiskFull }

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errDiskFull }

func render(t *testing.T, page document.Page) string {
	t.Helper()
	var out strings.Builder
	if err := page.Render(&out); err != nil {
		t.Fatalf("Page.Render() = %v, want no error", err)
	}
	return out.String()
}

func TestPageRendersTheDocumentAroundItsParts(t *testing.T) {
	t.Parallel()

	siteSheet := h.Link(h.Rel("stylesheet"), h.Href("/site.css"))
	for _, row := range []struct {
		name string
		page document.Page
		want string
	}{
		{
			name: "every field written, the kit's stylesheet before the head's, the title escaped",
			page: document.Page{
				Owner:      "site.Page",
				Lang:       "fr",
				Title:      "Tom & Jerry <3",
				Stylesheet: "/ciderui.css",
				Head:       siteSheet,
				Class:      "theme-dark",
				BodyClass:  "app-shell",
				Children:   h.Main(g.Text("Hello")),
			},
			want: `<!doctype html><html lang="fr" class="theme-dark"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Tom &amp; Jerry &lt;3</title><link rel="stylesheet" href="/ciderui.css"><link rel="stylesheet" href="/site.css"></head><body class="app-shell"><main>Hello</main></body></html>`,
		},
		{
			name: "no class, head or children writes no attribute or node for them",
			page: home,
			want: `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Home</title><link rel="stylesheet" href="/ciderui.css"></head><body></body></html>`,
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := render(t, row.page); got != row.want {
				t.Errorf("Page.Render() =\n%s\nwant\n%s", got, row.want)
			}
		})
	}
}

func TestPagePanicsOnAnEmptyField(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		name   string
		blank  func(*document.Page)
		panics string
	}{
		{"Lang", func(page *document.Page) { page.Lang = "" }, "site.Page needs a Lang"},
		{"Title", func(page *document.Page) { page.Title = "" }, "site.Page needs a Title"},
		{"Stylesheet", func(page *document.Page) { page.Stylesheet = "" }, "site.Page needs a Stylesheet"},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			page := home
			row.blank(&page)
			got := panicOf(func() {
				if err := page.Render(io.Discard); err != nil {
					t.Errorf("Page.Render() with an empty %s returned %v, want a panic", row.name, err)
				}
			})
			if got != row.panics {
				t.Errorf("Page.Render() with an empty %s panicked with %v, want %q", row.name, got, row.panics)
			}
		})
	}
}

func TestPagePanicsWhenCheckMarkupRefusesItsMarkup(t *testing.T) {
	t.Parallel()

	const markup = `<div class="cui-no-such-a"></div><div class="cui-no-such-b"></div>`
	problems := ciderui.CheckMarkup(markup)
	if len(problems) != 2 {
		t.Fatalf("CheckMarkup(%s) found %d problems, want 2: %q", markup, len(problems), problems)
	}
	page := home
	page.Children = g.Raw(markup)
	want := "site.Page, refused by ciderui.CheckMarkup under go test: " + strings.Join(problems, "\n")
	got := panicOf(func() {
		if err := page.Render(io.Discard); err != nil {
			t.Errorf("Page.Render() of refused markup returned %v, want a panic", err)
		}
	})
	if got != want {
		t.Errorf("Page.Render() of refused markup panicked with %v, want %q", got, want)
	}
}

func TestPageReturnsAChildsErrorAndWritesNothing(t *testing.T) {
	t.Parallel()

	page := home
	page.Children = g.Group{h.Main(g.Text("Saved")), failingNode{}}
	var out strings.Builder
	if err := page.Render(&out); !errors.Is(err, errDiskFull) {
		t.Errorf("Page.Render() with a failing child = %v, want %v", err, errDiskFull)
	}
	if out.Len() != 0 {
		t.Errorf("Page.Render() with a failing child wrote %q, want nothing", out.String())
	}
}

func TestPageReturnsTheWritersError(t *testing.T) {
	t.Parallel()

	if err := home.Render(failingWriter{}); !errors.Is(err, errDiskFull) {
		t.Errorf("Page.Render() to a failing writer = %v, want %v", err, errDiskFull)
	}
}

func TestPanicIfRefusedPanicsWithTheOwnerAndTheProblem(t *testing.T) {
	t.Parallel()

	const markup = `<div class="cui-no-such"></div>`
	problems := ciderui.CheckMarkup(markup)
	if len(problems) != 1 {
		t.Fatalf("CheckMarkup(%s) found %d problems, want 1: %q", markup, len(problems), problems)
	}
	want := "Example, refused by ciderui.CheckMarkup under go test: " + problems[0]
	if got := panicOf(func() { document.PanicIfRefused("Example", markup) }); got != want {
		t.Errorf("PanicIfRefused(%q) panicked with %v, want %q", markup, got, want)
	}
	if got := panicOf(func() { document.PanicIfRefused("Example", "<p></p>") }); got != nil {
		t.Errorf("PanicIfRefused of a clean page panicked with %v, want no panic", got)
	}
}
