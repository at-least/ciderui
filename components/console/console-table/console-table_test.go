//go:build browser

package consoletable

import (
	"testing"

	h "github.com/at-least/ciderui/internal/harness"
	asc "github.com/at-least/ciderui/reference/asc/results"
)

const (
	tableToken = "component-Table"
	fitted     = "the secondary label fitted to 0.76 (tokens.css, decision 21): the toolkit's 0.60 is 3.4:1 on white"
)

var desktop = []int{1600, 1200, 640}

func TestCases(t *testing.T) {
	h.Run(t, []h.Case{
		{
			Name:   "table",
			HTML:   h.ReadExample("table"),
			Widths: desktop,
			Checks: []h.Check{
				{Target: "thead th", Props: []string{"box-height", "padding-top", "padding-bottom", "padding-right", "font-size", "line-height", "font-weight"}, TB: []string{tableToken + "-anatomy-TH-height", tableToken + "-anatomy-TH-paddingY", tableToken + "-anatomy-TH-paddingY", tableToken + "-anatomy-TH-paddingX", tableToken + "-anatomy-TH-variant-pageScale-desktop-textStyle-fontSize", tableToken + "-anatomy-TH-variant-pageScale-desktop-textStyle-lineHeight", tableToken + "-anatomy-TH-variant-pageScale-desktop-textStyle-fontWeight"}},
				{Target: "thead th", Props: []string{"color"}, Golden: fitted},
				{Target: "thead th.cui-console-table-figure", Props: []string{"font-weight", "text-align"}, Golden: "a figure's header at the header's weight, at its end"},
				{Target: "thead th", Props: []string{"border-bottom-width"}, Golden: "no rule under the header: the toolkit's tokens name none for its header row"},
				{Target: "tbody td:nth-child(2)", Props: []string{"padding-top", "padding-bottom", "padding-left", "padding-right"}, TB: []string{tableToken + "-anatomy-TD-variant-size-md-paddingTop", tableToken + "-anatomy-TD-variant-size-md-paddingBottom", tableToken + "-anatomy-TD-paddingX", tableToken + "-anatomy-TD-paddingX"}},
				{Target: ".cui-console-table", Props: []string{"color", "font-size", "line-height", "font-weight"}, TB: []string{tableToken + "-color", tableToken + "-variant-pageScale-desktop-textStyle-fontSize", tableToken + "-variant-pageScale-desktop-textStyle-lineHeight", tableToken + "-variant-pageScale-desktop-textStyle-fontWeight"}},
				{Target: "tbody tr:first-child td:last-child", Props: []string{"padding-right"}, Golden: "the last cell flush at its end, as the analytics table's first is at its start"},
				{Target: "tbody tr:first-child", Props: []string{"background-color"}, State: []string{"hover"}, ASC: &h.ASC{Page: asc.HoverRow, Probe: "table.row"}},
				{Target: ".cui-console-table-figure:not(th)", Props: []string{"font-size", "line-height", "font-weight", "letter-spacing", "color", "text-align", "font-variant-numeric"}, ASC: &h.ASC{Page: asc.Analytics, Probe: "table.figure"}},
				{Target: "tbody td:nth-child(2)", Props: []string{"vertical-align", "border-bottom-width", "border-bottom-style", "border-bottom-color"}, ASC: &h.ASC{Page: asc.Analytics, Probe: "table.cell"}},
				{Target: "tbody td:nth-child(2)", Props: []string{"font-size", "line-height", "font-weight", "letter-spacing", "color", "text-align"}, ASC: &h.ASC{Page: asc.Analytics, Probe: "table.text"}},
				{Target: ".cui-console-table-detail", Props: []string{"font-size", "line-height", "font-weight", "color", "display"}, Golden: "a line under a cell's text, 12px on 16px, the secondary label: the toolkit's display list's subtitle at the table's small size"},
				{Target: "tbody tr:first-child", Props: []string{"cursor"}, Golden: "a row that is a link, all of it"},
				{Target: ".cui-console-table", Props: []string{"box-width"}, Golden: "the full width of its place"},
				{Target: "tbody tr:first-child td:first-child", Props: []string{"hit"}, Golden: "the pointer finds the row's link anywhere in its first cell"},
			},
		},
		{
			Name:   "table phone",
			HTML:   h.ReadExample("table"),
			Widths: []int{639, 390},
			Checks: []h.Check{
				{Target: "thead th", Props: []string{"font-size", "line-height", "font-weight"}, TB: []string{tableToken + "-anatomy-TH-variant-pageScale-mobile-textStyle-fontSize", tableToken + "-anatomy-TH-variant-pageScale-mobile-textStyle-lineHeight", tableToken + "-anatomy-TH-variant-pageScale-mobile-textStyle-fontWeight"}},
				{Target: ".cui-console-table", Props: []string{"font-size", "line-height", "font-weight"}, TB: []string{tableToken + "-variant-pageScale-mobile-textStyle-fontSize", tableToken + "-variant-pageScale-mobile-textStyle-lineHeight", tableToken + "-variant-pageScale-mobile-textStyle-fontWeight"}},
			},
		},
		{
			Name:   "table selected",
			HTML:   h.ReadExample("selected"),
			Widths: []int{1200, 390},
			Checks: []h.Check{
				{Target: "tbody tr:first-child", Props: []string{"background-color"}, Golden: "a row whose checkbox is checked is selected: the brand's fill at 0.08, the toolkit's selected row's (--tb-component-Table-anatomy-TR-…-selected-fill), square: its 12px corners set out 12px are no table row's"},
				{Target: "tbody tr:first-child > :first-child", Props: []string{"border-left-width", "padding-left"}, Golden: "a selected row no bar, its first cell flush as another's: its checkbox's check, a shape, says it is selected beside the fill (the HIG's Color: not by color alone), the toolkit's selected row a fill alone"},
				{Target: "tbody tr:first-child .cui-console-checkbox-input", Props: []string{"hit"}, Golden: "the pointer finds a linked row's checkbox, not the row's link: the link's ::after covers the row and comes later in it, and took the checkbox's click"},
				{Target: "tbody tr:first-child td:nth-child(3)", Props: []string{"hit"}, Golden: "elsewhere in the row the pointer still finds its link"},
			},
		},
		{
			Name: "table checkbox in a cell's dialog",
			HTML: `<div class="cui-console-page"><table class="cui-console-table"><thead><tr><th scope="col">Project</th><th scope="col"><span class="sr-only">Actions</span></th></tr></thead><tbody>
      <tr id="routed"><td>Shop App</td><td><form><button type="button" class="cui-console-btn" data-variant="plain">Edit…</button><dialog class="cui-console-dialog"><label class="cui-console-checkbox"><input class="cui-console-checkbox-input" type="checkbox" checked><span class="cui-console-checkbox-box" aria-hidden="true"></span>ops</label></dialog></form></td></tr>
      <tr id="own"><td><span class="cui-console-checkbox"><input class="cui-console-checkbox-input" type="checkbox" checked aria-label="Select"><span class="cui-console-checkbox-box" aria-hidden="true"></span></span></td><td>Orders API</td></tr>
    </tbody></table></div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: "#routed", Props: []string{"background-color"}, Golden: "a checkbox inside a cell's form or dialog is that control's, not the row's: no fill"},
				{Target: "#own", Props: []string{"background-color"}, Golden: "a checkbox that is the cell's own control selects its row: the brand's fill at 0.08"},
			},
		},
		{
			Name:   "table row controls",
			HTML:   `<table class="cui-console-table"><tbody><tr><td><a class="cui-console-table-link" href="#shop">Shop App</a></td><td><button type="button" class="cui-console-btn" data-variant="plain">Edit…</button></td><td><a href="#docs">Docs</a></td></tr></tbody></table>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: "button", Props: []string{"hit"}, Golden: "the pointer finds a linked row's button, not the row's link"},
				{Target: `a[href="#docs"]`, Props: []string{"hit"}, Golden: "and another link in the row"},
			},
		},
		{
			Name:   "table checkbox touch",
			HTML:   h.ReadExample("selected"),
			Widths: []int{390},
			Touch:  true,
			Checks: []h.Check{
				{Target: "tbody tr:first-child .cui-console-checkbox", Props: []string{"hit"}, Golden: "on a touch screen too a tap on a linked row's checkbox finds the checkbox, not the row's link"},
				{Target: "tbody tr:first-child > td:first-child", Props: []string{"padding-left", "padding-right"}, Golden: "a cell with a checkbox 14.5px in each way on a touch screen, room for its input's 44px"},
			},
		},
		{
			Name:   "table stacked",
			HTML:   h.ReadExample("stack"),
			Widths: []int{639, 390},
			Checks: []h.Check{
				{Target: "tbody tr:first-child", Props: []string{"padding-top", "padding-bottom", "border-top-width", "border-top-style", "border-bottom-width", "border-bottom-style"}, ASC: &h.ASC{Page: asc.TestflightNarrow, Probe: "row"}},
				{Target: "tbody tr:first-child", Props: []string{"display", "grid-template-columns"}, Golden: "below 640px a row is a block of two columns, the labels' as wide as the widest of them (App Store Connect's builds at 390px: no table, each build a list of its columns' labels and values beside them)"},
				{Target: "tbody tr:first-child", Props: []string{"column-gap", "row-gap"}, ASC: &h.ASC{Page: asc.TestflightNarrow, Probe: "list"}},
				{Target: "tbody tr:first-child", Props: []string{"border-bottom-color"}, TB: []string{"color-role-neutral-fill-quaternary"}},
				{Target: "tbody tr:last-child", Props: []string{"border-top-width"}, Golden: "one band between two rows, the one under the first: a row's top band is the first row's alone, as App Store Connect's"},
				{Target: "thead", Props: []string{"display"}, Golden: "the header hidden: each value says its own label"},
				{Target: ".cui-console-table", Props: []string{"display"}, Golden: "the table a block, its rows the grids"},
				{Target: "tbody", Props: []string{"display"}, Golden: "its body a block, its rows the grids"},
				{Target: "tbody tr:first-child td:nth-child(2)", Props: []string{"display", "grid-template-columns", "align-items"}, Golden: "a labeled cell a line of the row's two columns, its label in the first, its value in the second, on one baseline"},
				{Target: "tbody tr:first-child td:nth-child(2)", Props: []string{"padding-top", "padding-bottom", "border-bottom-width"}, Golden: "a cell no padding or hairline of its own: the row's gaps and bands part the lines"},
				{Target: "tbody tr:first-child td:nth-child(2)", Props: []string{"text-align"}, ASC: &h.ASC{Page: asc.TestflightNarrow, Probe: "value"}},
				{Target: "tbody tr:first-child td:nth-child(2)", Pseudo: "::before", Props: []string{"content", "color"}, Golden: "its label the cell's data-label in the header's color"},
				{Target: "tbody tr:first-child td:nth-child(2)", Pseudo: "::before", Props: []string{"font-size", "line-height", "font-weight"}, TB: []string{tableToken + "-anatomy-TH-variant-pageScale-mobile-textStyle-fontSize", tableToken + "-anatomy-TH-variant-pageScale-mobile-textStyle-lineHeight", tableToken + "-anatomy-TH-variant-pageScale-mobile-textStyle-fontWeight"}},
				{Target: "tbody tr:first-child td:nth-child(2)", Pseudo: "::before", Props: []string{"text-transform"}, ASC: &h.ASC{Page: asc.TestflightNarrow, Probe: "label"}},
				{Target: "tbody tr:first-child td.cui-console-table-figure", Props: []string{"text-align"}, ASC: &h.ASC{Page: asc.TestflightNarrow, Probe: "value"}},
				{Target: "tbody tr:first-child td.cui-console-table-figure", Props: []string{"font-weight"}, ASC: &h.ASC{Page: asc.TestflightNarrow, Probe: "value.text"}},
				{Target: "tbody tr:first-child td:first-child", Pseudo: "::before", Props: []string{"content"}, Golden: "a cell with no data-label, its value alone"},
				{Target: "tbody tr:first-child td:first-child", Props: []string{"font-weight"}, ASC: &h.ASC{Page: asc.TestflightNarrow, Probe: "title"}},
				{Target: "tbody tr:first-child td:first-child", Props: []string{"display", "padding-bottom", "border-bottom-width", "border-bottom-style", "margin-bottom"}, Golden: "a cell with no label is the row's title, a block over a 1px rule, 19px under it and 20px over the list (the row's 15px gap and 5px), App Store Connect's title.rule and title's margin"},
				{Target: "tbody tr:first-child td:first-child", Props: []string{"border-bottom-color"}, TB: []string{"color-role-neutral-border-tertiary"}},
				{Target: "tbody tr:first-child td:last-child", Props: []string{"display"}, Golden: "a cell of nothing keeps its line, its label and its dash, as App Store Connect lists every column"},
			},
		},
		{
			Name:   "table stacked details",
			HTML:   h.ReadExample("selected"),
			Widths: []int{390},
			Checks: []h.Check{
				{Target: "tbody tr:first-child", Props: []string{"background-clip"}, Golden: "a selected or hovered row's fill inside its bands, which stay the page's"},
				{Target: "tbody tr:first-child td:first-child", Props: []string{"display", "border-bottom-width"}, Golden: "a selection column's cell, the first and of no label, is the row's title as any first cell is: its box over the rule, the row's name a labeled line under it"},
				{Target: "tbody tr:first-child td:nth-child(2) .cui-console-table-detail", Props: []string{"display", "grid-column-start", "text-align"}, Golden: "a labeled cell's detail a line of its own under its value, in the value's column, at its start: App Store Connect writes a build's detail as a labeled line of its own, which a detail of no label cannot be"},
			},
		},
		{
			Name:   "table stacked title",
			HTML:   h.ReadExample("table"),
			Widths: []int{390},
			Checks: []h.Check{
				{Target: "tbody tr:first-child td:first-child", Props: []string{"display"}, Golden: "a cell with no label is the row's title, a block: its detail under it, as on a desktop"},
				{Target: "tbody tr:first-child td:first-child .cui-console-table-detail", Props: []string{"text-align"}, Golden: "the title's detail at its start, as on a desktop"},
			},
		},
		{
			Name:         "table stacked forced colors",
			HTML:         h.ReadExample("stack"),
			Widths:       []int{390},
			ForcedColors: true,
			Checks: []h.Check{
				{Target: "tbody tr:first-child", Props: []string{"border-bottom-color", "border-top-color"}, Golden: "forced colors draw no band, which would be a 20px bar in the text's color: the room alone parts the rows, each title over its rule"},
			},
		},
		{
			Name:   "table stacked desktop",
			HTML:   h.ReadExample("stack"),
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: "tbody tr:first-child td:nth-child(2)", Props: []string{"display"}, Golden: "from 640px a stacking table is a table"},
			},
		},
		{
			Name:         "table forced colors",
			HTML:         h.ReadExample("selected"),
			Widths:       []int{1200},
			ForcedColors: true,
			Checks: []h.Check{
				{Target: "tbody tr:first-child > :first-child", Props: []string{"border-left-width", "border-left-style", "border-left-color", "padding-left"}, Golden: "a selected row its leading edge, 3px of the theme's Highlight on its first cell, its text 8px in as a cell's: forced colors drop the fill, and the row read as the others"},
				{Target: "tbody tr:last-child > :first-child", Props: []string{"border-left-width"}, Golden: "another row no edge"},
			},
		},
		{
			Name:   "table dark",
			HTML:   `<div class="cui-dark">` + h.ReadExample("selected") + `</div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: "tbody td:nth-child(2)", Props: []string{"border-bottom-color", "color"}, Golden: "the dark side derived (tokens.css, decision 18)"},
				{Target: "tbody tr:first-child", Props: []string{"background-color"}, Golden: "the dark side derived: the brand blue, no step of the palette, takes the blue ramp's step nearest its lightness (tokens.css, decision 18)"},
			},
		},
	})
}
