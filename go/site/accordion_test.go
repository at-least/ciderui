package site_test

import (
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func TestAccordionRendersTheExamples(t *testing.T) {
	example.Check(t, site.Accordion{Items: []site.AccordionItem{
		{Question: "How long does delivery take?", Children: h.P(g.Text("Add your address at checkout to see a delivery date."))},
		{Question: "Can I collect my order in person?", Children: h.P(g.Text("Yes. Pick a store when you check out."))},
	}}, "site/accordion/examples/accordion.html", "")
}

func TestAccordionPanics(t *testing.T) {
	example.Panics(t, func() site.Accordion {
		return site.Accordion{Items: []site.AccordionItem{{Question: "x", Children: g.Text("x")}, {Question: "y", Children: g.Text("y")}}}
	}, []example.Break[site.Accordion]{
		{Want: "site.Accordion needs Items", Change: func(accordion *site.Accordion) { accordion.Items = nil }},
		{Want: "site.Accordion.Items[1] needs a Question", Change: func(accordion *site.Accordion) { accordion.Items[1].Question = "" }},
	})
}
