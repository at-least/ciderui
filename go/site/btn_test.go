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
		{"dark", thtml.Section{Class: []thtml.Class{"cui-dark"}, Children: []thtml.Flow{learn, buyLink(secondary, large)}}},
	} {
		example.Check(t, tc.node, "../../components/site/btn/examples/"+tc.path+".html")
	}
}

func TestBtnKeepsWhatThePageWroteOnItsElement(t *testing.T) {
	link := buyLink(site.BtnVariantSecondary, site.BtnSizeMedium)
	link.Element = thtml.A{Href: "/buy", ARIA: thtml.ARIA{Current: thtml.AriaCurrentPage}, Dataset: thtml.Dataset{"track": "buy"}}
	want := `<a href="/buy" class="cui-btn" aria-current="page" data-track="buy" data-variant="secondary">Buy</a>`
	if got := example.Render(link); got != want {
		t.Errorf("a Btn link with the page's ARIA and data rendered\n got: %s\nwant: %s", got, want)
	}
}

func TestBtnSubmitsItsFormWhereItsElementSaysSo(t *testing.T) {
	button := btn("Sign In")
	button.Element.Type = thtml.ButtonTypeSubmit
	want := `<button type="submit" class="cui-btn">Sign In</button>`
	if got := example.Render(button); got != want {
		t.Errorf("a Btn that submits its form rendered\n got: %s\nwant: %s", got, want)
	}
}

func TestBtnPanics(t *testing.T) {
	for _, tc := range []struct {
		name string
		node thtml.Node
		want string
	}{
		{"no Label", func() thtml.Node { b := buyLink(site.BtnVariantPrimary, site.BtnSizeMedium); b.Label = ""; return b }(), "site.Btn needs a Label"},
		{"a link's Children", func() thtml.Node {
			b := buyLink(site.BtnVariantPrimary, site.BtnSizeMedium)
			b.Element = thtml.A{Href: "#buy", Children: text("x")}
			return b
		}(), "site.Btn writes its Element's Children itself: leave Children out, and set what the part's own fields offer"},
		{"a button's Children", func() thtml.Node {
			b := btn("Buy")
			b.Element = thtml.Button{Children: text("x")}
			return b
		}(), "site.Btn writes its Element's Children itself: leave Children out, and set what the part's own fields offer"},
		{"a link's data-variant", func() thtml.Node {
			b := buyLink(site.BtnVariantPrimary, site.BtnSizeMedium)
			b.Element.Dataset = thtml.Dataset{"variant": "x"}
			return b
		}(), "site.Btn writes data-variant itself: leave it out of Dataset"},
		{"a button's data-size", func() thtml.Node {
			b := btn("Buy")
			b.Element.Dataset = thtml.Dataset{"size": "x"}
			return b
		}(), "site.Btn writes data-size itself: leave it out of Dataset"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := panicOf(tc.node); got != tc.want {
				t.Errorf("a Btn with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
