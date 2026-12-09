package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/glyph"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

// a page has one sidebar, so its id is the kit's, not the page's
const consoleSidebarID thtml.ID = "cui-console-sidebar"

// ConsoleSidebar is a popover: below 1024px it is a sheet that its open
// button, which [ConsoleContent] writes first in the page's <main>, opens.
type ConsoleSidebar struct {
	thtml.FlowPart `exhaustruct:"optional"`

	AriaLabel string
	// Home is the wordmark's href.
	Home     thtml.URL
	Wordmark string
	// SkipLabel: the words of the skip link written right before the sidebar,
	// the first stop the keyboard reaches; it lands on [ConsoleContent]'s
	// <main id="main">.
	SkipLabel      string
	OpenAriaLabel  string
	CloseAriaLabel string
	// Footer: at the sidebar's foot (a sign-out form).
	Footer []thtml.Flow
	// Sections: each one's Title above its items; a section after the first
	// with no Title is set apart by a rule.
	Sections []ConsoleMenuSection
	// Current: the Href of the item for the page shown; "" for none.
	Current thtml.URL
}

type ConsoleMenuSection struct {
	Title string
	Items []ConsoleMenuItem
}

type ConsoleMenuItem struct {
	Href  thtml.URL
	Label string
	// Icon: the item's icon before its label, a [lucide] icon; its zero value
	// is none.
	Icon thtml.SVG
}

func (s ConsoleSidebar) HTML() []thtml.Flow {
	need.Field("console.ConsoleSidebar", "an AriaLabel", s.AriaLabel)
	need.Field("console.ConsoleSidebar", "a Home", s.Home)
	need.Field("console.ConsoleSidebar", "a Wordmark", s.Wordmark)
	need.Field("console.ConsoleSidebar", "a SkipLabel", s.SkipLabel)
	need.Field("console.ConsoleSidebar", "an OpenAriaLabel", s.OpenAriaLabel)
	need.Field("console.ConsoleSidebar", "a CloseAriaLabel", s.CloseAriaLabel)
	need.Some("console.ConsoleSidebar", "Sections", s.Sections)
	return []thtml.Flow{
		skipLink(s.SkipLabel),
		thtml.Nav{Class: class("cui-console-sidebar"), ID: consoleSidebarID, Popover: thtml.PopoverAuto, ARIA: thtml.ARIA{Label: s.AriaLabel}, Children: []thtml.Flow{
			thtml.Div{Class: class("cui-console-sidebar-header"), Children: []thtml.Flow{
				thtml.A{Class: class("cui-console-sidebar-wordmark"), Href: s.Home, Children: text(s.Wordmark)},
				iconButton(lucide.X, s.CloseAriaLabel, thtml.Button{Popovertarget: consoleSidebarID, Popovertargetaction: thtml.PopovertargetactionHide, Autofocus: true}, "cui-console-sidebar-close"),
			}},
			thtml.Div{Class: []thtml.Class{"cui-console-sidebar-body", "cui-console-menu"}, Dataset: thtml.Dataset{"variant": "sidebar"}, Children: menu("console.ConsoleSidebar", s.Sections, s.Current)},
			thtml.Div{Class: class("cui-console-sidebar-footer"), Children: s.Footer},
		}},
	}
}

func (s ConsoleSidebar) Render(w io.Writer) error { return thtml.RenderAll(w, s.HTML()) }

// menu is a menu's sections, owner the part that writes them.
func menu(owner string, sections []ConsoleMenuSection, current thtml.URL) []thtml.Flow {
	var items []thtml.Flow
	hrefs := distinct{owner: owner, items: "items", eachNeeds: "an Href", values: nil}
	for i, section := range sections {
		path := need.At(owner+".Sections", i)
		need.Some(path, "Items", section.Items)
		switch {
		case section.Title != "":
			items = append(items, thtml.P{Class: class("cui-console-menu-title"), Children: text(section.Title)})
		case i > 0:
			items = append(items, thtml.Hr{Class: class("cui-console-menu-rule")})
		}
		for j, item := range section.Items {
			items = append(items, menuItem(need.At(path+".Items", j), item, item.Href == current))
			hrefs.add(string(item.Href))
		}
	}
	oneOf{matchField: "item's Href", values: hrefs.values}.needCurrent(owner+".Current", string(current))
	return items
}

func menuItem(path string, item ConsoleMenuItem, current bool) thtml.A {
	need.Field(path, "an Href", item.Href)
	need.Field(path, "a Label", item.Label)
	var content []thtml.Phrasing
	if !glyph.None(item.Icon) {
		content = append(content, glyph.Class(item.Icon, "cui-console-menu-icon"))
	}
	content = append(content, thtml.Span{Class: class("cui-console-menu-label"), Children: text(item.Label)})
	return pageLink("cui-console-menu-item", item.Href, current, content)
}

func sidebarOpenButton(ariaLabel string) thtml.Button {
	return iconButton(lucide.Menu, ariaLabel, thtml.Button{Popovertarget: consoleSidebarID}, "cui-console-sidebar-open")
}
