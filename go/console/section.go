package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

// ConsoleSection is one of a page's sections: its header, then its blocks,
// which it spaces (rule 6).
type ConsoleSection struct {
	Title string
	// Detail: the line under the title, what the section is for.
	Detail string
	// Attrs: the root's other attributes, for the page's script (data-*, an
	// htmx attribute).
	Attrs g.Node
	// The section's blocks.
	Children g.Node
}

func (s ConsoleSection) Render(w io.Writer) error {
	need.Field("console.ConsoleSection", "a Title", s.Title)
	return h.Section(h.Class("cui-console-section"), s.Attrs,
		header(h.H2(h.Class("cui-console-h4-emph"), g.Text(s.Title)), s.Detail, nil),
		s.Children,
	).Render(w)
}
