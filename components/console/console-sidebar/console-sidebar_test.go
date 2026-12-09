//go:build browser

package consolesidebar

import (
	"testing"

	h "github.com/at-least/ciderui/internal/harness"
)

const (
	sidebarToken = "component-Sidebar"
	sidebar      = ".cui-console-sidebar"
)

func page(html string) string { return `<div class="cui-console-page">` + html + `</div>` }

func TestCases(t *testing.T) {
	h.Run(t, []h.Case{
		{
			Name:   "sidebar",
			HTML:   page(h.ReadExample("sidebar")),
			Widths: []int{1600, 1200, 1024},
			Checks: []h.Check{
				{Target: sidebar, Props: []string{"bottom"}, Golden: "in the page from 1024px, not the sheet's full height"},
				{Target: sidebar, Props: []string{"box-width"}, TB: []string{"size-sidebar-width"}},
				{Target: sidebar, Props: []string{"color"}, TB: []string{"color-role-neutral-label-primary"}},
				{Target: sidebar, Props: []string{"flex-direction"}, Golden: "a column: its header, list and footer one under another"},
				{Target: sidebar, Props: []string{"display", "position", "background-color", "box-shadow"}, Golden: "from 1024px it stands in the page: the toolkit's plain sidebar, no ground, no shadow"},
				{Target: ".cui-console-sidebar-header", Props: []string{"padding-top", "padding-bottom", "padding-left", "padding-right", "column-gap", "min-height"}, TB: []string{sidebarToken + "-anatomy-Header-paddingBlockStart", sidebarToken + "-anatomy-Header-paddingBlockEnd", sidebarToken + "-anatomy-Header-paddingInline", sidebarToken + "-anatomy-Header-paddingInline", sidebarToken + "-anatomy-Header-anatomy-Nav-gap", sidebarToken + "-anatomy-Header-anatomy-Nav-minHeight"}},
				{Target: ".cui-console-sidebar-wordmark", Props: []string{"margin-left"}, TB: []string{sidebarToken + "-anatomy-Header-anatomy-Nav-anatomy-Wordmark-marginInlineStart"}},
				{Target: ".cui-console-sidebar-wordmark", Props: []string{"font-size", "line-height", "font-weight"}, Golden: "the wordmark the product's name, 17px on 22px at 600: the toolkit's is a picture"},
				{Target: ".cui-console-sidebar-close", Props: []string{"display"}, Golden: "from 1024px no close button: it stands in the page"},
				{Target: ".cui-console-sidebar-body", Props: []string{"padding-left", "padding-right"}, TB: []string{sidebarToken + "-anatomy-Body-paddingInline", sidebarToken + "-anatomy-Body-paddingInline"}},
				{Target: ".cui-console-sidebar-footer", Props: []string{"padding-top", "padding-bottom"}, TB: []string{sidebarToken + "-anatomy-UniversalIDFooter-paddingBlockStart", sidebarToken + "-anatomy-UniversalIDFooter-paddingBlockEnd"}},
				{Target: ".cui-console-sidebar-footer .cui-console-btn", Props: h.Outline, State: []string{"focus-visible"}, Golden: "its button focused from the keyboard, base.css's ring (rule 9) inside the button, its own 2px in: the button starts at the sidebar's edge, where the sheet and the window clip a ring outside it"},
			},
		},
		{
			Name:   "sidebar sheet tall",
			HTML:   page(h.ReadExample("open")),
			Widths: []int{390},
			Height: 1400,
			Click:  []string{".cui-console-sidebar-open"},
			Checks: []h.Check{
				{Target: ".cui-console-sidebar-footer", Props: []string{"box-top", "box-height"}, Golden: "the footer at the sheet's foot, 11px above the window's: the body takes the rest of the column"},
			},
		},
		{
			Name:   "sidebar sheet",
			HTML:   page(h.ReadExample("open")),
			Widths: []int{390},
			Click:  []string{".cui-console-sidebar-open"},
			Checks: []h.Check{
				{Target: sidebar, Props: []string{"box-left", "box-top", "border-top-left-radius", "background-color", "box-shadow"}, TB: []string{sidebarToken + "-inset", sidebarToken + "-inset", sidebarToken + "-borderRadius", sidebarToken + "-variant-variant-opaque-backgroundColor", sidebarToken + "-variant-variant-opaque-boxShadow"}},
				{Target: sidebar, Props: []string{"position", "display"}, Golden: "below 1024px, opened, a sheet over the page: a popover, fixed"},
				{Target: ".cui-console-sidebar-close", Props: []string{"display"}, Golden: "its close button shown in the sheet"},
				{Target: ".cui-console-sidebar-close", Props: []string{"box-right"}, Golden: "at the header's end, 6px in"},
			},
		},
		{
			Name:   "sidebar opened focus",
			HTML:   h.Replace(h.ReadExample("sidebar"), `<nav class="cui-console-sidebar"`, `<button id="open" popovertarget="cui-console-sidebar">Open</button><nav class="cui-console-sidebar"`),
			Click:  []string{"#open"},
			Widths: []int{390},
			Checks: []h.Check{
				{Target: ".cui-console-sidebar-close", Props: []string{"focused"}, Golden: "opened, the focus on its close button, as the global menu's (HTML's autofocus in a popover): a screen reader is in the sheet, and Escape or Return closes it"},
			},
		},
		{
			Name:   "sidebar load focus",
			HTML:   h.ReadExample("sidebar"),
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: ".cui-console-sidebar-close", Props: []string{"focused"}, Golden: "from 1024px, the page loaded, the focus left alone: its close button stands in the page, not shown"},
			},
		},
		{
			Name:   "sidebar closed",
			HTML:   page(h.ReadExample("open")),
			Widths: []int{1023, 390},
			Checks: []h.Check{
				{Target: sidebar, Props: []string{"display"}, Golden: "below 1024px, closed, not shown"},
				{Target: ".cui-console-sidebar-open", Props: []string{"display"}, Golden: "below 1024px, the page's button that opens it, shown"},
			},
		},
		{
			Name:   "sidebar open button wide",
			HTML:   page(h.ReadExample("open")),
			Widths: []int{1024},
			Checks: []h.Check{
				{Target: ".cui-console-sidebar-open", Props: []string{"display"}, Golden: "from 1024px no button opens it: it stands in the page"},
			},
		},
		{
			Name:         "sidebar sheet forced colors",
			HTML:         page(h.ReadExample("open")),
			Widths:       []int{390},
			Click:        []string{".cui-console-sidebar-open"},
			ForcedColors: true,
			Checks: []h.Check{
				{Target: sidebar, Props: []string{"border-top-width", "border-top-style", "border-top-color", "box-shadow"}, Golden: "the sheet a 1px CanvasText edge: forced colors drop its shadow, and its ground is the page's"},
			},
		},
		{
			Name:   "wordmark touch",
			HTML:   page(h.ReadExample("sidebar")),
			Touch:  true,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: ".cui-console-sidebar-wordmark", Props: []string{"box-height"}, Golden: "the wordmark unchanged by touch, its 22px line"},
				{Target: ".cui-console-sidebar-wordmark", Pseudo: "::after", Props: []string{"height"}, Golden: "its target a transparent ::after 44px tall at least on a touch screen, the HIG's 44pt (22px is under its 28pt minimum), as the console's link draws one"},
			},
		},
	})
}
