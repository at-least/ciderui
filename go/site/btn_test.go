package site_test

import (
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/at-least/ciderui/go/site"
	"github.com/newlix/thtml"
)

func btn(label string) site.Btn[thtml.Button] {
	return site.Btn[thtml.Button]{Element: thtml.Button{}, Label: label, Icon: nil, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium, FullWidth: false}
}

func buyLink(variant site.BtnVariant, size site.BtnSize) site.Btn[thtml.A] {
	return site.Btn[thtml.A]{Element: thtml.A{Href: "#buy"}, Label: "Buy", Icon: nil, Variant: variant, Size: size, FullWidth: false}
}

func TestBtnRendersTheExamples(t *testing.T) {
	primary, secondary := site.BtnVariantPrimary, site.BtnVariantSecondary
	medium, large := site.BtnSizeMedium, site.BtnSizeLarge
	fullWidth := buyLink(primary, medium)
	fullWidth.FullWidth = true
	fullWidthButton := btn("Buy")
	fullWidthButton.FullWidth = true
	icon := btn("Added")
	icon.Icon = lucide.Check
	disabled := func(variant site.BtnVariant) site.Btn[thtml.Button] {
		button := btn("Buy")
		button.Variant = variant
		button.Element.Disabled = true
		return button
	}
	learn := buyLink(primary, large)
	learn.Element.Href, learn.Label = "#learn", "Learn more"
	for _, tc := range []struct {
		path string
		node thtml.Node
	}{
		{"default", buyLink(primary, medium)},
		{"full-width", fullWidth},
		{"full-width-button", fullWidthButton},
		{"icon", icon},
		{"sizes", flows{buyLink(primary, medium), buyLink(primary, large)}},
		{"variants", flows{buyLink(primary, medium), buyLink(secondary, medium), buyLink(site.BtnVariantSecondaryNeutral, medium)}},
		{"disabled", flows{disabled(primary), disabled(secondary)}},
		{"dark", thtml.Section{Class: []thtml.Class{"cui-dark"}, Children: []thtml.Flow{learn, thtml.Text(" "), buyLink(secondary, large)}}},
	} {
		example.Check(t, tc.node, "../../components/site/btn/examples/"+tc.path+".html")
	}
}
