package site_test

import (
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/at-least/ciderui/go/site"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func btn(label string) site.Btn {
	return site.Btn{Href: "", Label: label, Icon: nil, Submit: false, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium, FullWidth: false, Attrs: nil, Class: ""}
}

func buyLink(variant site.BtnVariant, size site.BtnSize) site.Btn {
	link := btn("Buy")
	link.Href = "#buy"
	link.Variant = variant
	link.Size = size
	return link
}

func TestBtnRendersTheExamples(t *testing.T) {
	primary, secondary := site.BtnVariantPrimary, site.BtnVariantSecondary
	medium := site.BtnSizeMedium
	fullWidth := buyLink(primary, medium)
	fullWidth.FullWidth = true
	fullWidthButton := btn("Buy")
	fullWidthButton.FullWidth = true
	icon := btn("Added")
	icon.Icon = lucide.Check
	disabled := func(variant site.BtnVariant) site.Btn {
		button := btn("Buy")
		button.Variant = variant
		button.Attrs = h.Disabled()
		return button
	}
	for _, tc := range []struct {
		path string
		node g.Node
	}{
		{"default", buyLink(primary, medium)},
		{"full-width", fullWidth},
		{"full-width-button", fullWidthButton},
		{"icon", icon},
		{"sizes", g.Group{buyLink(primary, medium), buyLink(primary, site.BtnSizeLarge)}},
		{"variants", g.Group{buyLink(primary, medium), buyLink(secondary, medium), buyLink(site.BtnVariantSecondaryNeutral, medium)}},
		{"disabled", g.Group{disabled(primary), disabled(secondary)}},
	} {
		example.Check(t, tc.node, "../../components/site/btn/examples/"+tc.path+".html")
	}
}

func TestBtnAttrsGoOnItsLink(t *testing.T) {
	link := btn("Buy")
	link.Href = "/buy"
	link.Attrs = h.Aria("current", "page")
	want := `<a class="cui-btn" href="/buy" aria-current="page">Buy</a>`
	if got := example.Render(link); got != want {
		t.Errorf("a Btn link with Attrs rendered\n got: %s\nwant: %s", got, want)
	}
}

func TestBtnSubmitsItsForm(t *testing.T) {
	button := btn("Sign In")
	button.Submit = true
	want := `<button class="cui-btn" type="submit">Sign In</button>`
	if got := example.Render(button); got != want {
		t.Errorf("a Btn that submits its form rendered\n got: %s\nwant: %s", got, want)
	}
}

func TestBtnPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*site.Btn)
		want   string
	}{
		{"no Label", func(button *site.Btn) { button.Label = "" }, "site.Btn needs a Label"},
		{"an Href and Submit", func(button *site.Btn) { button.Submit = true }, "site.Btn has an Href and Submit: a link sends no form"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := buyLink(site.BtnVariantPrimary, site.BtnSizeMedium)
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Btn with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
