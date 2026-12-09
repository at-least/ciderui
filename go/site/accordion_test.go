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
