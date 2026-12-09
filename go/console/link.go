package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/newlix/thtml"
)

// ConsoleLink is a console link, the page's own <a>, Element, kept as written, the link's class first.
type ConsoleLink struct {
	thtml.PhrasingPart `exhaustruct:"optional"`

	Element thtml.A
}

func (l ConsoleLink) HTML() []thtml.Phrasing {
	link := l.Element
	link.Class = attr.Classes(link.Class, "cui-console-link")
	return []thtml.Phrasing{link}
}

func (l ConsoleLink) Render(w io.Writer) error { return thtml.RenderAll(w, l.HTML()) }
