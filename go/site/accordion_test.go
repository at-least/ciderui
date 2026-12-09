package site_test

import (
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	"github.com/newlix/thtml"
)

func accordion() site.Accordion {
	return site.Accordion{Items: []site.AccordionItem{
		{Question: "How long does delivery take?", Children: []thtml.Flow{thtml.P{Children: text("Add your address at checkout to see a delivery date.")}}},
		{Question: "Can I collect my order in person?", Children: []thtml.Flow{thtml.P{Children: text("Yes. Pick a store when you check out.")}}},
	}}
}

func TestAccordionRendersTheExamples(t *testing.T) {
	example.Check(t, accordion(), "../../components/site/accordion/examples/accordion.html")
}

func TestAccordionPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*site.Accordion)
		want   string
	}{
		{"no Items", func(a *site.Accordion) { a.Items = nil }, "site.Accordion needs Items"},
		{"Items[1] with no Question", func(a *site.Accordion) { a.Items[1].Question = "" }, "site.Accordion.Items[1] needs a Question"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := accordion()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("an Accordion with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
