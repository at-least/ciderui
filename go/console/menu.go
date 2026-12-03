package console

import (
	"io"
	"slices"
	"strconv"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

// ConsoleSubtitlesMenuID is the [ConsoleChoiceMenu]'s id, for a page's
// popovertarget and script.
//
// @invariant: a page has one subtitles menu, its player's, so its id is the
// kit's, not the page's
const ConsoleSubtitlesMenuID = "cui-console-subtitles"

// ConsoleChoiceMenu is a popover of options in columns side by side, each its
// title over its options, written at rest: the option Checked names checked in
// each column that holds it, any column without it checking its first, or,
// Checked empty, each column's first option. The page's script hears an
// option's click (its value, and its column's data-column), moves aria-checked
// to it and moves the focus among the options by the arrow keys; the click
// closes the popover itself (popovertargetaction="hide"). A [ConsolePlayer]'s
// voices and subtitles.
type ConsoleChoiceMenu struct {
	// AriaLabel names the button that opens the menu, the player's subtitles
	// button.
	AriaLabel string
	Columns   []ConsoleChoiceColumn
	// Checked: the checked option's Value in each column that holds it, any
	// column without it checking its first; "" for the first option of each
	// column.
	Checked string
}

type ConsoleChoiceColumn struct {
	// Column is the column's data-column, what the script reads.
	Column  string
	Title   string
	Options []ConsoleChoiceOption
}

type ConsoleChoiceOption struct {
	Label string
	// Value is the <button>'s value, what the script reads.
	Value string
	// Lang is the label's language, a BCP 47 tag; "" for the page's.
	Lang string
}

func (m ConsoleChoiceMenu) Render(w io.Writer) error {
	return m.node().Render(w)
}

func (m ConsoleChoiceMenu) node() g.Node {
	need.Some("console.ConsoleChoiceMenu", "Columns", m.Columns)
	seenColumns := unique{owner: "console.ConsoleChoiceMenu", items: "columns", eachNeeds: "a Column", matchField: "", values: nil}
	allOptions := unique{owner: "", items: "", eachNeeds: "", matchField: "option's Value", values: nil}
	var columns g.Group
	for i, col := range m.Columns {
		path := need.At("console.ConsoleChoiceMenu.Columns", i)
		need.Field(path, "a Column", col.Column)
		need.Field(path, "a Title", col.Title)
		seenColumns.add(col.Column)
		need.Some(path, "Options", col.Options)
		columnHasChecked := m.Checked != "" && slices.ContainsFunc(col.Options, func(option ConsoleChoiceOption) bool {
			return option.Value == m.Checked
		})
		seenOptions := unique{owner: path, items: "options", eachNeeds: "a Value", matchField: "", values: nil}
		var options g.Group
		for j, option := range col.Options {
			need.Field(need.At(path+".Options", j), "a Label", option.Label)
			need.Field(need.At(path+".Options", j), "a Value", option.Value)
			seenOptions.add(option.Value)
			checked := option.Value == m.Checked || (!columnHasChecked && j == 0)
			options = append(options, h.Button(h.Class("cui-console-menu-item"), h.Type("button"), h.Role("menuitemradio"), h.Aria("checked", strconv.FormatBool(checked)), h.Value(option.Value),
				h.PopoverTarget(ConsoleSubtitlesMenuID), h.PopoverTargetAction("hide"),
				lucide.Check.Class("cui-console-menu-icon"),
				h.Span(h.Class("cui-console-menu-label"), attr.Optional("lang", option.Lang), g.Text(option.Label)),
			))
		}
		allOptions.values = append(allOptions.values, seenOptions.values...)
		titleID := ConsoleSubtitlesMenuID + "-" + col.Column + "-title"
		columns = append(columns, h.Div(h.Class("cui-console-menu"), h.Data("column", col.Column),
			h.P(h.Class("cui-console-menu-title"), h.ID(titleID), g.Text(col.Title)),
			h.Div(h.Role("menu"), h.Aria("labelledby", titleID), options),
		))
	}
	allOptions.needCurrent("console.ConsoleChoiceMenu.Checked", m.Checked)
	return h.Div(h.Class("cui-console-popover"), h.ID(ConsoleSubtitlesMenuID), h.Popover(),
		h.Div(h.Class("cui-console-menu-columns"), columns),
	)
}
