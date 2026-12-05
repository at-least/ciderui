package site_test

import (
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
)

func globalNav(links []site.GlobalNavLink) site.GlobalNav {
	return site.GlobalNav{Wordmark: "Cider", Home: "/", Links: links, AriaLabel: "Global", SkipLabel: "Skip to Content", OpenAriaLabel: "Menu", CloseAriaLabel: "Close"}
}

func TestGlobalNavRendersTheExamples(t *testing.T) {
	example.Check(t, globalNav([]site.GlobalNavLink{
		{Label: "Store", Href: "/store", Post: false},
		{Label: "Laptops", Href: "/laptops", Post: false},
		{Label: "Tablets", Href: "/tablets", Post: false},
		{Label: "Support", Href: "/support", Post: false},
	}), "site/globalnav/examples/globalnav.html", "")

	example.Check(t, globalNav([]site.GlobalNavLink{
		{Label: "Store", Href: "/store", Post: false},
		{Label: "Laptops", Href: "/laptops", Post: false},
		{Label: "Tablets", Href: "/tablets", Post: false},
		{Label: "Sign Out", Href: "/signout", Post: true},
	}), "site/globalnav/examples/post.html", "")
}

func TestGlobalNavPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*site.GlobalNav)
		want   string
	}{
		{"no Home", func(nav *site.GlobalNav) { nav.Home = "" }, "site.GlobalNav needs a Home"},
		{"no Wordmark", func(nav *site.GlobalNav) { nav.Wordmark = "" }, "site.GlobalNav needs a Wordmark"},
		{"no Links", func(nav *site.GlobalNav) { nav.Links = nil }, "site.GlobalNav needs Links"},
		{"no AriaLabel", func(nav *site.GlobalNav) { nav.AriaLabel = "" }, "site.GlobalNav needs an AriaLabel"},
		{"no SkipLabel", func(nav *site.GlobalNav) { nav.SkipLabel = "" }, "site.GlobalNav needs a SkipLabel"},
		{"no OpenAriaLabel", func(nav *site.GlobalNav) { nav.OpenAriaLabel = "" }, "site.GlobalNav needs an OpenAriaLabel"},
		{"no CloseAriaLabel", func(nav *site.GlobalNav) { nav.CloseAriaLabel = "" }, "site.GlobalNav needs a CloseAriaLabel"},
		{"Links[1] with no Label", func(nav *site.GlobalNav) { nav.Links[1].Label = "" }, "site.GlobalNav.Links[1] needs a Label"},
		{"Links[1] with no Href", func(nav *site.GlobalNav) { nav.Links[1].Href = "" }, "site.GlobalNav.Links[1] needs an Href"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := globalNav([]site.GlobalNavLink{{Label: "Store", Href: "/store", Post: false}, {Label: "Support", Href: "/support", Post: false}})
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a GlobalNav with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestGlobalNavPostIDNamesTheFormOfTheLinkAtItsIndexCountingFromOne(t *testing.T) {
	for _, tc := range []struct {
		index int
		want  string
	}{
		{index: 0, want: "cui-globalnav-post-1"},
		{index: 3, want: "cui-globalnav-post-4"},
	} {
		if got := site.GlobalNavPostID(tc.index); got != tc.want {
			t.Errorf("GlobalNavPostID(%d) = %q, want %q", tc.index, got, tc.want)
		}
	}
}
