package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/signedinspec"
)

var analyticsPage = func() signedinspec.Spec {
	item := []string{"height", "background-color", "border-top-left-radius", "padding-left", "padding-right", "column-gap", "color", "opacity", "cursor"}
	label := "> div > div"
	return signedinspec.Spec{
		Path:  "/apps/<app>/analytics/overview",
		Width: 1920,
		Probes: []signedinspec.Probe{
			{Name: "card", Select: `a:has(p[class*="rt-Text--textStyle--$bodyEmph"])`, Props: slices.Concat(signedinspec.Box, []string{"overflow"}), Box: true},
			{Name: "section.heading", Select: `p[class*="rt-Text--textStyle--$h4Emph"]`, Props: slices.Concat(signedinspec.Type, []string{"margin-top", "margin-bottom"}), Box: true},
			{Name: "section.link", Select: `a[class*="rt-Link--variant--inline"]`, Props: slices.Concat(signedinspec.Type, signedinspec.Link, []string{"cursor"}), Box: true},
			{Name: "menu", Select: `nav[class*="rt-DisplayList--variant--menu"]`, Props: slices.Concat(signedinspec.Box, []string{"row-gap", "display"}), Box: true},
			{Name: "group.button", Select: `button[class*="rt-Item"]`, Props: item, Box: true},
			{Name: "group.button.label", Select: `button[class*="rt-Item"] ` + label, Props: signedinspec.Type, Box: true},
			{Name: "group.chevron", Select: `button[class*="rt-Item"] svg`, Props: []string{"width", "height", "color", "fill", "transform"}, Box: true},
			{Name: "group.item", Select: `[class*="rt-DisclosureGroup--state--open"] > a[class*="rt-Item--effect--default"]`, Props: item, Box: true},
			{Name: "group.item.label", Select: `[class*="rt-DisclosureGroup--state--open"] > a[class*="rt-Item--effect--default"] ` + label, Props: slices.Concat(signedinspec.Type, []string{"margin-left", "padding-left"}), Box: true},
			{Name: "item.disabled", Select: `a[class*="rt-Item--effect--disabled"]`, Props: item, Box: true},
			{Name: "item.disabled.label", Select: `a[class*="rt-Item--effect--disabled"] ` + label, Props: signedinspec.Type, Box: true},
		},
	}
}()
