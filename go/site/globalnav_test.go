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
	}), "../../components/site/globalnav/examples/globalnav.html")

	example.Check(t, globalNav([]site.GlobalNavLink{
		{Label: "Store", Href: "/store", Post: false},
		{Label: "Laptops", Href: "/laptops", Post: false},
		{Label: "Tablets", Href: "/tablets", Post: false},
		{Label: "Sign Out", Href: "/signout", Post: true},
	}), "../../components/site/globalnav/examples/post.html")
}
