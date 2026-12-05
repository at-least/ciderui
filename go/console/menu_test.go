package console_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func TestChoiceMenuRendersTheExamples(t *testing.T) {
	choices := h.Div(h.Class("flex justify-center"),
		h.Button(h.Type("button"), h.Class("cui-console-btn"), h.PopoverTarget(console.ConsoleSubtitlesMenuID), g.Text("Subtitles")),
		choiceMenu(),
	)
	example.Check(t, choices, "console/console-menu/examples/choices.html", "")
	columns := h.Div(h.Class("flex justify-center"),
		h.Button(h.Type("button"), h.Class("cui-console-btn"), h.PopoverTarget(console.ConsoleSubtitlesMenuID), g.Text("Audio and Subtitles")),
		columnsMenu(),
	)
	example.Check(t, columns, "console/console-menu/examples/columns.html", "")
	chosen := h.Div(h.Class("flex justify-center"),
		h.Button(h.Type("button"), h.Class("cui-console-btn"), h.PopoverTarget(console.ConsoleSubtitlesMenuID), g.Text("Subtitles")),
		chosenMenu(),
	)
	example.Check(t, chosen, "console/console-menu/examples/chosen.html", "")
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

func TestChoiceMenuChecksFirstOptionOfColumnWithoutChecked(t *testing.T) {
	menu := columnsMenu()
	menu.Columns[1].Options = append(menu.Columns[1].Options, console.ConsoleChoiceOption{Label: "中文", Value: "zh-Hant", Lang: "zh-Hant"})
	menu.Checked = "zh-Hant"
	voices, subtitles, _ := strings.Cut(example.Render(menu), `data-column="subtitles"`)
	if !strings.Contains(voices, `aria-checked="true" value="en"`) || strings.Count(voices, `aria-checked="true"`) != 1 {
		t.Errorf("voices column did not check its first option alone: %s", voices)
	}
	if !strings.Contains(subtitles, `aria-checked="true" value="zh-Hant"`) || strings.Count(subtitles, `aria-checked="true"`) != 1 {
		t.Errorf("subtitles column did not check its Checked option alone: %s", subtitles)
	}
}

func TestChoiceMenuAcceptsCheckedFromAnEarlierColumn(t *testing.T) {
	menu := columnsMenu()
	menu.Columns[0].Options = append(menu.Columns[0].Options, console.ConsoleChoiceOption{Label: "Français", Value: "fr", Lang: "fr"})
	menu.Checked = "fr"
	voices, subtitles, _ := strings.Cut(example.Render(menu), `data-column="subtitles"`)
	if !strings.Contains(voices, `aria-checked="true" value="fr"`) || strings.Count(voices, `aria-checked="true"`) != 1 {
		t.Errorf("voices column did not check its Checked option alone: %s", voices)
	}
	if !strings.Contains(subtitles, `aria-checked="true" value="off"`) || strings.Count(subtitles, `aria-checked="true"`) != 1 {
		t.Errorf("subtitles column did not check its first option alone: %s", subtitles)
	}
}

func TestChoiceMenuPanics(t *testing.T) {
	example.Panics(t, columnsMenu, []example.Break[console.ConsoleChoiceMenu]{
		{Want: "console.ConsoleChoiceMenu needs Columns", Change: func(p *console.ConsoleChoiceMenu) { p.Columns = nil }},
		{Want: "console.ConsoleChoiceMenu.Columns[1] needs a Column", Change: func(p *console.ConsoleChoiceMenu) { p.Columns[1].Column = "" }},
		{Want: "console.ConsoleChoiceMenu.Columns[1] needs a Title", Change: func(p *console.ConsoleChoiceMenu) { p.Columns[1].Title = "" }},
		{Want: `console.ConsoleChoiceMenu has two columns "voices": each needs a Column of its own`, Change: func(p *console.ConsoleChoiceMenu) { p.Columns[1].Column = "voices" }},
		{Want: "console.ConsoleChoiceMenu.Columns[1] needs Options", Change: func(p *console.ConsoleChoiceMenu) { p.Columns[1].Options = nil }},
		{Want: "console.ConsoleChoiceMenu.Columns[1].Options[2] needs a Label", Change: func(p *console.ConsoleChoiceMenu) { p.Columns[1].Options[2].Label = "" }},
		{Want: "console.ConsoleChoiceMenu.Columns[1].Options[1] needs a Value", Change: func(p *console.ConsoleChoiceMenu) { p.Columns[1].Options[1].Value = "" }},
		{Want: `console.ConsoleChoiceMenu.Columns[1] has two options "en": each needs a Value of its own`, Change: func(p *console.ConsoleChoiceMenu) { p.Columns[1].Options[2].Value = "en" }},
		{Want: `console.ConsoleChoiceMenu.Checked "ko" matches no option's Value`, Change: func(p *console.ConsoleChoiceMenu) { p.Checked = "ko" }},
	})
}
