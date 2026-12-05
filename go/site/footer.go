package site

import (
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

type Footer struct {
	// Copyright: the legal line's words.
	Copyright string
	// Href: where the line links, to the company; "" writes the words alone.
	Href string
}

func (f Footer) Render(w io.Writer) error {
	need.Field("site.Footer", "a Copyright", f.Copyright)
	copyright := g.Text(f.Copyright)
	if f.Href != "" {
		copyright = h.A(h.Href(f.Href), copyright)
	}
	return h.Footer(h.Class("cui-footer"),
		h.Div(h.Class("cui-footer-content"),
			h.Div(h.Class("cui-footer-legal"),
				h.P(h.Class("cui-footer-copyright"), copyright),
			),
		),
	).Render(w)
}
