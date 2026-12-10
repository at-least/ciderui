package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/signedinspec"
)

var hoverButton = signedinspec.Spec{
	Path:  "/apps/<app>/analytics/acquisition/sources",
	Width: 1920,
	Probes: []signedinspec.Probe{
		{Name: "button", Select: `button[class*="rt-Button--variant--gray"]:hover`, Props: []string{"background-color", "color", "cursor", "opacity"}, Box: true},
	},
}

var hoverDate = signedinspec.Spec{
	Path:  "/apps/<app>/analytics/overview",
	Width: 1920,
	Probes: []signedinspec.Probe{
		{Name: "date.period", Select: `button:hover:has(> span[class*="rt-Text--trim--cap-alphabetic"])`, Props: []string{"background-color", "color", "opacity", "cursor", "filter"}, Box: true},
	},
}

var hoverLink = signedinspec.Spec{
	Path:  "/apps/<app>/analytics/overview",
	Width: 1920,
	Probes: []signedinspec.Probe{
		{Name: "section.link", Select: `a[class*="rt-Link--variant--inline"]:hover`, Props: slices.Concat([]string{"color"}, signedinspec.Link, []string{"opacity", "cursor"}), Box: true},
	},
}

// The analytics menu's item under the pointer (the page marks it
// rt-Item--effect--hover): read with the pointer resting on a menu item that
// is not the current one.
var hoverMenu = func() signedinspec.Spec {
	item := []string{"height", "background-color", "border-top-left-radius", "padding-left", "padding-right", "color", "cursor"}
	return signedinspec.Spec{
		Path:  "/apps/<app>/analytics/overview",
		Width: 1920,
		Probes: []signedinspec.Probe{
			{Name: "menu.item", Select: `nav[class*="rt-DisplayList"] a[class*="rt-Item--effect--hover"]`, Props: item, Box: true},
			{Name: "menu.item.label", Select: `nav[class*="rt-DisplayList"] a[class*="rt-Item--effect--hover"] > div > div`, Props: []string{"color", "font-weight"}, Box: true},
		},
	}
}()

var hoverRow = signedinspec.Spec{
	Path:  "/apps/<app>/analytics/overview",
	Width: 1920,
	Probes: []signedinspec.Probe{
		{Name: "table.row", Select: `table[class*="rt-Table"] tr:hover`, Props: []string{"background-color", "border-bottom-color", "cursor"}, Box: true},
		{Name: "table.cell", Select: `table[class*="rt-Table"] tr:hover td`, Props: []string{"background-color", "color", "border-bottom-color"}, Box: true},
	},
}
