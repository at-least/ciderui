package console_test

import (
	"regexp"
	"slices"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func TestChoiceMenuRendersTheExamples(t *testing.T) {
	opener := h.Button(h.Type("button"), h.Class("cui-console-btn"), h.PopoverTarget(console.ConsoleSubtitlesMenuID), g.Text("Subtitles"))
	example.Check(t, h.Div(h.Class("flex justify-center"), opener, choiceMenu()), "console/console-menu/examples/choices.html", "")
	columns := h.Button(h.Type("button"), h.Class("cui-console-btn"), h.PopoverTarget(console.ConsoleSubtitlesMenuID), g.Text("Audio and Subtitles"))
	example.Check(t, h.Div(h.Class("flex justify-center"), columns, columnsMenu()), "console/console-menu/examples/columns.html", "")
	example.Check(t, h.Div(h.Class("flex justify-center"), opener, chosenMenu()), "console/console-menu/examples/chosen.html", "")
}

func choiceMenu() console.ConsoleChoiceMenu {
	return console.ConsoleChoiceMenu{AriaLabel: "Subtitles", Columns: []console.ConsoleChoiceColumn{
		{Column: "subtitles", Title: "Subtitles", Options: []console.ConsoleChoiceOption{
			{Label: "Off", Value: "off", Lang: ""},
			{Label: "English", Value: "en", Lang: "en"},
			{Label: "日本語", Value: "ja", Lang: "ja"},
		}},
	}, Checked: ""}
}

func chosenMenu() console.ConsoleChoiceMenu {
	menu := choiceMenu()
	menu.Checked = "en"
	return menu
}

func columnsMenu() console.ConsoleChoiceMenu {
	menu := choiceMenu()
	menu.Columns = append([]console.ConsoleChoiceColumn{{Column: "voices", Title: "Voices", Options: []console.ConsoleChoiceOption{
		{Label: "English", Value: "en", Lang: "en"},
		{Label: "日本語", Value: "ja", Lang: "ja"},
	}}}, menu.Columns...)
	return menu
}

var columnStartOrCheckedOption = regexp.MustCompile(`data-column="([^"]+)"|aria-checked="true" value="([^"]+)"`)

func TestChoiceMenuChecksTheCheckedOptionWhereAColumnHoldsItAndTheFirstWhereNoneDoes(t *testing.T) {
	for _, tc := range []struct {
		name    string
		checked string
		want    []string
	}{
		{"Checked in a later column", "zh-Hant", []string{"voices: en", "subtitles: zh-Hant"}},
		{"Checked in an earlier column", "fr", []string{"voices: fr", "subtitles: off"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			menu := columnsMenu()
			menu.Columns[0].Options = append(menu.Columns[0].Options, console.ConsoleChoiceOption{Label: "Français", Value: "fr", Lang: "fr"})
			menu.Columns[1].Options = append(menu.Columns[1].Options, console.ConsoleChoiceOption{Label: "中文", Value: "zh-Hant", Lang: "zh-Hant"})
			menu.Checked = tc.checked
			var got []string
			column := ""
			for _, m := range columnStartOrCheckedOption.FindAllStringSubmatch(example.Render(menu), -1) {
				if m[1] != "" {
					column = m[1]
					continue
				}
				got = append(got, column+": "+m[2])
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("a menu with its Checked option %s checks %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestChoiceMenuPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleChoiceMenu)
		want   string
	}{
		{"no Columns", func(m *console.ConsoleChoiceMenu) { m.Columns = nil }, "console.ConsoleChoiceMenu needs Columns"},
		{"Columns[1] with no Column", func(m *console.ConsoleChoiceMenu) { m.Columns[1].Column = "" }, "console.ConsoleChoiceMenu.Columns[1] needs a Column"},
		{"Columns[1] with no Title", func(m *console.ConsoleChoiceMenu) { m.Columns[1].Title = "" }, "console.ConsoleChoiceMenu.Columns[1] needs a Title"},
		{"two columns of one Column", func(m *console.ConsoleChoiceMenu) { m.Columns[1].Column = "voices" }, `console.ConsoleChoiceMenu has two columns "voices": each needs a Column of its own`},
		{"Columns[1] with no Options", func(m *console.ConsoleChoiceMenu) { m.Columns[1].Options = nil }, "console.ConsoleChoiceMenu.Columns[1] needs Options"},
		{"Columns[1].Options[2] with no Label", func(m *console.ConsoleChoiceMenu) { m.Columns[1].Options[2].Label = "" }, "console.ConsoleChoiceMenu.Columns[1].Options[2] needs a Label"},
		{"Columns[1].Options[1] with no Value", func(m *console.ConsoleChoiceMenu) { m.Columns[1].Options[1].Value = "" }, "console.ConsoleChoiceMenu.Columns[1].Options[1] needs a Value"},
		{"two options of one Value", func(m *console.ConsoleChoiceMenu) { m.Columns[1].Options[2].Value = "en" }, `console.ConsoleChoiceMenu.Columns[1] has two options "en": each needs a Value of its own`},
		{"a Checked naming no option", func(m *console.ConsoleChoiceMenu) { m.Checked = "ko" }, `console.ConsoleChoiceMenu.Checked "ko" matches no option's Value`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := columnsMenu()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a ChoiceMenu with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
