package site

import (
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

type Footer struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Copyright string
	// Href: where the line links, to the company; "" writes the words alone.
	Href thtml.URL
}

func (f Footer) HTML() []thtml.Flow {
	need.Field("site.Footer", "a Copyright", f.Copyright)
	var copyright thtml.Phrasing = thtml.Text(f.Copyright)
	if f.Href != "" {
		copyright = thtml.A{Href: f.Href, Children: []thtml.Phrasing{copyright}}
	}
	return []thtml.Flow{thtml.Footer{Class: []thtml.Class{"cui-footer"}, Children: []thtml.Flow{
		thtml.Div{Class: []thtml.Class{"cui-footer-content"}, Children: []thtml.Flow{
			thtml.Div{Class: []thtml.Class{"cui-footer-legal"}, Children: []thtml.Flow{
				thtml.P{Class: []thtml.Class{"cui-footer-copyright"}, Children: []thtml.Phrasing{copyright}},
			}},
		}},
	}}}
}

func (f Footer) Render(w io.Writer) error { return thtml.RenderAll(w, f.HTML()) }
