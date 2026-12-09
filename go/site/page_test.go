package site_test

import (
	"testing"

	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	"github.com/newlix/thtml"
)

func page() site.Page {
	return site.Page{Lang: "zh-Hant", Title: "課程", Head: nil, Children: []thtml.Flow{thtml.P{Children: text("x")}}}
}

func TestPageWritesTheDocumentItsHeadAfterTheStylesheet(t *testing.T) {
	doc := page()
	doc.Head = []thtml.Metadata{thtml.Link{Rel: []thtml.Rel{thtml.RelStylesheet}, Href: "/own.css"}}
	want := `<!DOCTYPE html><html lang="zh-Hant"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>課程</title><link href="` + string(ciderui.SiteStylesheet()) + `" rel="stylesheet"><link href="/own.css" rel="stylesheet"></head><body><p>x</p></body></html>`
	if got := example.Render(doc); got != want {
		t.Errorf("the page is not the document with its head after the site stylesheet\n got: %s\nwant: %s", got, want)
	}
}

func TestPagePanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*site.Page)
		want   string
	}{
		{"no Lang", func(doc *site.Page) { doc.Lang = "" }, "site.Page needs a Lang"},
		{"no Title", func(doc *site.Page) { doc.Title = "" }, "site.Page needs a Title"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := page()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Page with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
