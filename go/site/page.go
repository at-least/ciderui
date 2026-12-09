package site

import (
	"io"

	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/go/internal/document"
	"github.com/newlix/thtml"
)

// Page is a whole document, linking the set's stylesheet: mount
// [ciderui.Assets] for it.
type Page struct {
	Lang  string
	Title string
	// Head: what the page's head adds after the kit's stylesheet (a site's own
	// utilities' stylesheet, a script).
	Head     []thtml.Metadata
	Children []thtml.Flow
}

func (p Page) Render(w io.Writer) error {
	return document.Page{Owner: "site.Page", Lang: p.Lang, Title: p.Title, Stylesheet: ciderui.SiteStylesheet(), Head: p.Head, Class: nil, BodyClass: nil, Children: p.Children}.Render(w)
}
