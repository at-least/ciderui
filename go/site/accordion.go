package site

import (
	"io"

	"github.com/at-least/ciderui/go/internal/glyph"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// Accordion writes no element of its own: its items are the page's to place.
type Accordion struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Items []AccordionItem
}

type AccordionItem struct {
	Question string
	Children []thtml.Flow
}

func (a Accordion) HTML() []thtml.Flow {
	need.Some("site.Accordion", "Items", a.Items)
	items := make([]thtml.Flow, len(a.Items))
	for i, item := range a.Items {
		need.Field(need.At("site.Accordion.Items", i), "a Question", item.Question)
		items[i] = thtml.Details{Class: []thtml.Class{"cui-accordion-item"}, Children: []thtml.DetailsChild{
			thtml.Summary{Class: []thtml.Class{"cui-accordion-question"}, Children: []thtml.SummaryChild{thtml.Text(item.Question), glyph.Disclosure}},
			thtml.Div{Class: []thtml.Class{"cui-accordion-answer"}, Children: item.Children},
		}}
	}
	return items
}

func (a Accordion) Render(w io.Writer) error { return thtml.RenderAll(w, a.HTML()) }
