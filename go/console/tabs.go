package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// ConsoleTabs is a page's sections, each its own page: App Store Connect's
// app tabs.
type ConsoleTabs struct {
	thtml.FlowPart `exhaustruct:"optional"`

	AriaLabel string
	Tabs      []ConsoleTab
	// Current: the current tab's Href; "" for none.
	Current thtml.URL
}

type ConsoleTab struct {
	Label string
	Href  thtml.URL
}

func (t ConsoleTabs) HTML() []thtml.Flow {
	need.Field("console.ConsoleTabs", "an AriaLabel", t.AriaLabel)
	need.Some("console.ConsoleTabs", "Tabs", t.Tabs)
	hrefs := distinct{owner: "console.ConsoleTabs", items: "tabs", eachNeeds: "an Href", values: nil}
	tabs := make([]thtml.Flow, len(t.Tabs))
	for i, tab := range t.Tabs {
		need.Field(need.At("console.ConsoleTabs.Tabs", i), "a Label", tab.Label)
		need.Field(need.At("console.ConsoleTabs.Tabs", i), "an Href", tab.Href)
		hrefs.add(string(tab.Href))
		tabs[i] = pageLink("cui-console-tab", tab.Href, tab.Href == t.Current, text(tab.Label))
	}
	oneOf{matchField: "tab's Href", values: hrefs.values}.needCurrent("console.ConsoleTabs.Current", string(t.Current))
	return []thtml.Flow{thtml.Nav{Class: class("cui-console-tabs"), ARIA: thtml.ARIA{Label: t.AriaLabel}, Children: tabs}}
}

func (t ConsoleTabs) Render(w io.Writer) error { return thtml.RenderAll(w, t.HTML()) }
