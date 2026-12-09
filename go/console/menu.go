package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// ConsoleMenu is a navigation's list of pages, its sections as the sidebar's (decision 27): a page's own menu
// outside the sidebar.
type ConsoleMenu struct {
	thtml.FlowPart `exhaustruct:"optional"`

	AriaLabel string
	Sections  []ConsoleMenuSection
	// Current: the Href of the item for the page shown; "" for none.
	Current thtml.URL
}

func (m ConsoleMenu) HTML() []thtml.Flow {
	need.Field("console.ConsoleMenu", "an AriaLabel", m.AriaLabel)
	need.Some("console.ConsoleMenu", "Sections", m.Sections)
	return []thtml.Flow{thtml.Nav{Class: class("cui-console-menu"), ARIA: thtml.ARIA{Label: m.AriaLabel}, Children: menu("console.ConsoleMenu", m.Sections, m.Current)}}
}

func (m ConsoleMenu) Render(w io.Writer) error { return thtml.RenderAll(w, m.HTML()) }
