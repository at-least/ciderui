package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

// ConsoleTabs is a page's sections, each its own page: App Store Connect's
// app tabs.
type ConsoleTabs struct {
	AriaLabel string
	Tabs      []ConsoleTab
	// Current: the current tab's Href; "" for none.
	Current string
}

type ConsoleTab struct {
	Label string
	Href  string
}

func (t ConsoleTabs) Render(w io.Writer) error {
	need.Field("console.ConsoleTabs", "an AriaLabel", t.AriaLabel)
	need.Some("console.ConsoleTabs", "Tabs", t.Tabs)
	hrefs := distinct{owner: "console.ConsoleTabs", items: "tabs", eachNeeds: "an Href", values: nil}
	var tabs g.Group
	for i, tab := range t.Tabs {
		need.Field(need.At("console.ConsoleTabs.Tabs", i), "a Label", tab.Label)
		need.Field(need.At("console.ConsoleTabs.Tabs", i), "an Href", tab.Href)
		hrefs.add(tab.Href)
		tabs = append(tabs, pageLink("cui-console-tab", tab.Href, tab.Href == t.Current, g.Text(tab.Label)))
	}
	oneOf{matchField: "tab's Href", values: hrefs.values}.needCurrent("console.ConsoleTabs.Current", t.Current)
	return h.Nav(h.Class("cui-console-tabs"), h.Aria("label", t.AriaLabel), tabs).Render(w)
}
