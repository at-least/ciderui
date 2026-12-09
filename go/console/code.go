package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/newlix/thtml"
)

// ConsoleCode is a token the reader copies (a key, a name to type), the page's own <code>, Element, kept as written,
// its class first.
type ConsoleCode struct {
	thtml.PhrasingPart `exhaustruct:"optional"`

	Element thtml.Code
}

func (c ConsoleCode) HTML() []thtml.Phrasing {
	code := c.Element
	code.Class = attr.Classes(code.Class, "cui-console-code")
	return []thtml.Phrasing{code}
}

func (c ConsoleCode) Render(w io.Writer) error { return thtml.RenderAll(w, c.HTML()) }
