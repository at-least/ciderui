package document_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/go/internal/document"
	"github.com/newlix/thtml"
)

var errDiskFull = errors.New("disk full")

var home = document.Page{
	Owner:      "site.Page",
	Lang:       "en",
	Title:      "Home",
	Stylesheet: "/ciderui.css",
	Head:       nil,
	Class:      nil,
	BodyClass:  nil,
	Children:   nil,
}

// panicOf returns what run panicked with, nil when it returned, so the test judges the value
func panicOf(run func()) (recovered any) {
	defer func() { recovered = recover() }()
	run()
	return nil
}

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

	siteSheet := thtml.Link{Rel: []thtml.Rel{thtml.RelStylesheet}, Href: "/site.css"}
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
				Head:       []thtml.Metadata{siteSheet},
				Class:      []thtml.Class{"theme-dark"},
				BodyClass:  []thtml.Class{"app-shell"},
				Children:   []thtml.Flow{thtml.Main{Children: []thtml.Flow{thtml.Text("Hello")}}},
			},
			want: `<!DOCTYPE html><html class="theme-dark" lang="fr"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Tom &amp; Jerry &lt;3</title><link href="/ciderui.css" rel="stylesheet"><link href="/site.css" rel="stylesheet"></head><body class="app-shell"><main>Hello</main></body></html>`,
		},
		{
			name: "no class, head or children writes no attribute or node for them",
			page: home,
			want: `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Home</title><link href="/ciderui.css" rel="stylesheet"></head><body></body></html>`,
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
	page.Children = []thtml.Flow{thtml.Raw(markup)} //thtml:raw markup CheckMarkup refuses, which no typed part writes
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
	page.Children = []thtml.Flow{thtml.Main{Children: []thtml.Flow{thtml.Text("Saved")}}, thtml.Div{Class: []thtml.Class{thtml.Class(builtApart("two words"))}}}
	var out strings.Builder
	if err := page.Render(&out); err == nil {
		t.Error("Page.Render() with a child thtml refuses returned no error, want its refusal")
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

// builtApart is a value built away from the literal that uses it, which thtml's analyzer cannot follow: the case a
// render-time check is for
func builtApart[T any](value T) T { return value }
