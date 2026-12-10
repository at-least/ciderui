package site_test

import (
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	"github.com/newlix/thtml"
)

func TestEachPartWritesThePagesClass(t *testing.T) {
	page := []thtml.Class{example.PageClass}
	link := buyLink(site.BtnVariantPrimary, site.BtnSizeMedium)
	link.Element.Class = page
	button := btn("Buy")
	button.Element.Class = page
	shown := field(site.FieldTypeText, thtml.Input{Name: "x", Class: page}, "x")
	group := optionGroup()
	group.Input.Class = page
	example.PagesClass(t, ".", []example.ClassRow{
		{Root: "cui-btn", Node: link},
		{Root: "cui-btn", Node: button},
		{Root: "cui-field-input", Node: shown},
		{Root: "cui-option-input", Node: group},
		{Root: "cui-link", Node: site.Link{Element: thtml.A{Href: "/x", Class: page, Children: text("x")}}},
		{Root: "cui-message", Node: site.Message[thtml.P]{Element: thtml.P{Class: page}, Error: false}},
		{Root: "cui-dl", Node: site.Dl{Element: thtml.Dl{Class: page}, Items: []site.DlItem{{Term: "x", Details: nil}}}},
	})
}
