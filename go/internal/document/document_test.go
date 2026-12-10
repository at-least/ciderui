package document_test

import (
	"errors"
	"io"
	"strings"
	"testing"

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

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errDiskFull }

func TestPagePanicsWithNoStylesheet(t *testing.T) {
	t.Parallel()

	page := home
	page.Stylesheet = ""
	var got any
	func() {
		defer func() { got = recover() }()
		if err := page.Render(io.Discard); err != nil {
			t.Errorf("Page.Render() with no Stylesheet returned %v, want a panic", err)
		}
	}()
	if want := "site.Page needs a Stylesheet"; got != want {
		t.Errorf("Page.Render() with no Stylesheet panicked with %v, want %q", got, want)
	}
}

func TestPageReturnsAChildsErrorAndWritesNothing(t *testing.T) {
	t.Parallel()

	page := home
	page.Children = []thtml.Flow{thtml.Main{Children: []thtml.Flow{thtml.Text("Saved")}}, thtml.Div{Class: []thtml.Class{thtml.Class(builtApart("two words"))}}}
	var out strings.Builder
	if err := page.Render(&out); err == nil {
		t.Error("Page.Render() with a class of two words returned no error, want thtml's refusal")
	}
	if out.Len() != 0 {
		t.Errorf("Page.Render() with a class of two words wrote %q, want nothing", out.String())
	}
}

func TestPageReturnsTheWritersError(t *testing.T) {
	t.Parallel()

	if err := home.Render(failingWriter{}); !errors.Is(err, errDiskFull) {
		t.Errorf("Page.Render() to a full disk = %v, want %v", err, errDiskFull)
	}
}

// builtApart is a value built away from the literal that uses it, which thtml's analyzer cannot follow: the case a
// render-time check is for
func builtApart[T any](value T) T { return value }
