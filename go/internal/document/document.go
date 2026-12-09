// Package document writes the page around a set's parts.
package document

import (
	"io"
	"strings"
	"testing"

	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

type Page struct {
	Owner      string
	Lang       string
	Title      string
	Stylesheet thtml.URL
	// Head comes after Stylesheet: a site's own sheet there wins over a part.
	Head      []thtml.Metadata
	Class     []thtml.Class
	BodyClass []thtml.Class
	Children  []thtml.Flow
}

// under go test, a page ciderui.CheckMarkup refuses panics, so every
// test of a site that renders a page checks it, with no call of the site's own
func (p Page) Render(w io.Writer) error {
	need.Field(p.Owner, "a Lang", p.Lang)
	need.Field(p.Owner, "a Title", p.Title)
	need.Field(p.Owner, "a Stylesheet", p.Stylesheet)
	head := append([]thtml.Metadata{
		thtml.Meta{Charset: thtml.CharsetUTF8},
		thtml.Meta{Name: "viewport", Content: "width=device-width, initial-scale=1"},
		thtml.Title{Text: p.Title},
		thtml.Link{Rel: []thtml.Rel{thtml.RelStylesheet}, Href: p.Stylesheet},
	}, p.Head...)
	page := thtml.HTML{Lang: p.Lang, Class: p.Class, Head: thtml.Head{Children: head}, Body: thtml.Body{Class: p.BodyClass, Children: p.Children}}
	var html strings.Builder
	if err := page.Render(&html); err != nil {
		return err
	}
	if testing.Testing() {
		PanicIfRefused(p.Owner, html.String())
	}
	_, err := io.WriteString(w, html.String())
	return err
}

// PanicIfRefused panics with what ciderui.CheckMarkup refuses so httptest.NewServer logs the reason before EOF.
func PanicIfRefused(owner, html string) {
	if problems := ciderui.CheckMarkup(html); len(problems) > 0 {
		panic(owner + ", refused by ciderui.CheckMarkup under go test: " + strings.Join(problems, "\n"))
	}
}
