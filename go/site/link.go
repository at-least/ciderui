package site

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/newlix/thtml"
)

// Link is a link in running text, the page's own <a>, Element, kept as written, the link's class first.
type Link struct {
	thtml.PhrasingPart `exhaustruct:"optional"`

	Element thtml.A
}

func (l Link) HTML() []thtml.Phrasing {
	link := l.Element
	link.Class = attr.Classes(link.Class, "cui-link")
	return []thtml.Phrasing{link}
}

func (l Link) Render(w io.Writer) error { return thtml.RenderAll(w, l.HTML()) }
