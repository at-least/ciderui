package console

import (
	"io"

	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/go/internal/document"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// ConsoleScheme is the page's colors: the zero value follows the system's
// appearance (decision 35); ConsoleSchemeLight holds the page light, its
// <html>'s class.
type ConsoleScheme struct{ value thtml.Class }

var (
	ConsoleSchemeSystem = ConsoleScheme{value: ""}
	ConsoleSchemeLight  = ConsoleScheme{value: "cui-light"}
)

// ConsolePage is a whole document, its <body> cui-console-page, linking the set's
// stylesheet: mount [ciderui.Assets] for it. Its <title> is its Content's
// Title, then, with a sidebar whose Wordmark is another word, that Wordmark
// ("Jobs - Acme", as apple.com writes "iPhone - Apple"), so a tab names the
// page its header names and the site it belongs to (decision 57).
type ConsolePage struct {
	Lang string
	// Head: what the page's head adds after the kit's stylesheet (a site's own
	// utilities' stylesheet, a script).
	Head    []thtml.Metadata
	Scheme  ConsoleScheme
	Content ConsoleContent
	// Overlays: what the page shows over its Content, written after it in
	// <body>, outside the <main> a page's script may swap: its <dialog>s.
	Overlays []thtml.Flow
}

func (p ConsolePage) Render(w io.Writer) error {
	var scheme []thtml.Class
	if p.Scheme.value != "" {
		scheme = class(p.Scheme.value)
	}
	return document.Page{Owner: "console.ConsolePage", Lang: p.Lang, Title: p.Content.pageTitle(), Stylesheet: ciderui.ConsoleStylesheet(), Head: p.Head, Class: scheme, BodyClass: class("cui-console-page"), Children: append([]thtml.Flow{p.Content}, p.Overlays...)}.Render(w)
}

func (c ConsoleContent) pageTitle() string {
	need.Field("console.ConsolePage.Content", "a Title", c.Title)
	if c.Sidebar != nil && c.Sidebar.Wordmark != c.Title {
		return c.Title + " - " + c.Sidebar.Wordmark
	}
	return c.Title
}
