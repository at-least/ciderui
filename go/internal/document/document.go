// Package document writes the page around a set's parts.
package document

import (
	"io"
	"strings"
	"testing"

	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

type Page struct {
	Owner      string
	Lang       string
	Title      string
	Stylesheet string
	// Head comes after Stylesheet: a site's own sheet there wins over a part.
	Head      g.Node
	Class     string
	BodyClass string
	Children  g.Node
}

// @invariant: under go test, a page ciderui.CheckMarkup refuses panics, so every
// test of a site that renders a page checks it, with no call of the site's own
func (p Page) Render(w io.Writer) error {
	need.Field(p.Owner, "a Lang", p.Lang)
	need.Field(p.Owner, "a Title", p.Title)
	need.Field(p.Owner, "a Stylesheet", p.Stylesheet)
	page := h.Doctype(h.HTML(h.Lang(p.Lang), attr.Optional("class", p.Class),
		h.Head(
			h.Meta(h.Charset("utf-8")),
			h.Meta(h.Name("viewport"), h.Content("width=device-width, initial-scale=1")),
			h.TitleEl(g.Text(p.Title)),
			h.Link(h.Rel("stylesheet"), h.Href(p.Stylesheet)),
			p.Head,
		),
		h.Body(attr.Optional("class", p.BodyClass), p.Children),
	))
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
