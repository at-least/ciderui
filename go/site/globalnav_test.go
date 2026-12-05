package site_test

import (
	"strings"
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

func TestGlobalNavWritesItsWordsInThePagesLanguage(t *testing.T) {
	got := example.Render(site.GlobalNav{Wordmark: "西打", Home: "/zh-tw/", Links: []site.GlobalNavLink{{Label: "商店", Href: "/store", Post: false}}, AriaLabel: "主要選單", SkipLabel: "跳到主要內容", OpenAriaLabel: "選單", CloseAriaLabel: "關閉"})
	for _, want := range []string{
		`<a class="cui-btn cui-skip" href="#main">跳到主要內容</a><nav class="cui-globalnav" aria-label="主要選單">`,
		`<a class="cui-globalnav-wordmark" href="/zh-tw/">西打</a>`,
		`class="cui-globalnav-open" popovertarget="cui-globalnav-menu" aria-label="選單">`,
		`popovertargetaction="hide" aria-label="關閉"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("a word the nav writes is not the caller's\n got: %s\nwant substring: %s", got, want)
		}
	}
}

func TestGlobalNavEachPostLinkSubmitsAFormOfItsOwn(t *testing.T) {
	got := example.Render(globalNav([]site.GlobalNavLink{
		{Label: "Log Out", Href: "/session/end", Post: true},
		{Label: "Store", Href: "/store", Post: false},
		{Label: "Delete Account", Href: "/account/delete", Post: true},
	}))
	for _, want := range []string{
		`<button class="cui-globalnav-link" type="submit" form="cui-globalnav-post-1">Log Out</button>`,
		`<button class="cui-globalnav-link" type="submit" form="cui-globalnav-post-3">Delete Account</button>`,
		`<form id="cui-globalnav-post-1" action="/session/end" method="post" hidden></form><form id="cui-globalnav-post-3" action="/account/delete" method="post" hidden></form>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("a POST link does not submit its own label to its own Href through a form no other link shares\n got: %s\nwant substring: %s", got, want)
		}
	}
}

func TestGlobalNavPanics(t *testing.T) {
	example.Panics(t, func() site.GlobalNav {
		return globalNav([]site.GlobalNavLink{{Label: "Store", Href: "/store", Post: false}, {Label: "Support", Href: "/support", Post: false}})
	}, []example.Break[site.GlobalNav]{
		{Want: "site.GlobalNav needs a Home", Change: func(nav *site.GlobalNav) { nav.Home = "" }},
		{Want: "site.GlobalNav needs a Wordmark", Change: func(nav *site.GlobalNav) { nav.Wordmark = "" }},
		{Want: "site.GlobalNav needs Links", Change: func(nav *site.GlobalNav) { nav.Links = nil }},
		{Want: "site.GlobalNav needs an AriaLabel", Change: func(nav *site.GlobalNav) { nav.AriaLabel = "" }},
		{Want: "site.GlobalNav needs a SkipLabel", Change: func(nav *site.GlobalNav) { nav.SkipLabel = "" }},
		{Want: "site.GlobalNav needs an OpenAriaLabel", Change: func(nav *site.GlobalNav) { nav.OpenAriaLabel = "" }},
		{Want: "site.GlobalNav needs a CloseAriaLabel", Change: func(nav *site.GlobalNav) { nav.CloseAriaLabel = "" }},
		{Want: "site.GlobalNav.Links[1] needs a Label", Change: func(nav *site.GlobalNav) { nav.Links[1].Label = "" }},
		{Want: "site.GlobalNav.Links[1] needs an Href", Change: func(nav *site.GlobalNav) { nav.Links[1].Href = "" }},
	})
}
