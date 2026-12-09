package site_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	"github.com/newlix/thtml"
)

func optionGroup() site.OptionGroup {
	return site.OptionGroup{
		Input: thtml.Input{Name: "model"},
		Value: "pro",
		Options: []site.Option{
			{Value: "pro", Title: "Cider Phone 3", Detail: "6.3-inch display"},
			{Value: "max", Title: "Cider Phone 3 Max", Detail: ""},
		},
	}
}

func TestOptionGroupRendersTheExamples(t *testing.T) {
	unchecked := site.OptionGroup{Input: thtml.Input{Name: "storage"}, Value: "", Options: []site.Option{{Value: "256", Title: "256GB", Detail: ""}}}
	example.Check(t, unchecked, "../../components/site/option/examples/option.html")
	checked := optionGroup()
	checked.Options = checked.Options[:1]
	example.Check(t, checked, "../../components/site/option/examples/checked.html")
}

func TestOptionGroupChecksTheOptionItsValueNames(t *testing.T) {
	const pro = `<input checked name="model" type="radio" value="pro" `
	const proUnchecked = `<input name="model" type="radio" value="pro" `
	const maxOption = `<input checked name="model" type="radio" value="max" `
	const maxUnchecked = `<input name="model" type="radio" value="max" `
	for _, row := range []struct {
		value string
		want  []string
	}{
		{"pro", []string{pro, maxUnchecked}},
		{"max", []string{proUnchecked, maxOption}},
		{"", []string{proUnchecked, maxUnchecked}},
	} {
		shown := optionGroup()
		shown.Value = row.value
		got := example.Render(shown)
		for _, want := range row.want {
			if !strings.Contains(got, want) {
				t.Errorf("an OptionGroup of Value %q wrote\n%s\nwant …%s…", row.value, got, want)
			}
		}
	}
}

func TestOptionGroupInputGoesOnEachRadio(t *testing.T) {
	shown := optionGroup()
	shown.Input.Disabled = true
	if got := example.Render(shown); strings.Count(got, " disabled name=\"model\"") != 2 {
		t.Errorf("a radio input lost the group's Input\n got: %s", got)
	}
}

func TestOptionGroupPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*site.OptionGroup)
		want   string
	}{
		{"no Name", func(shown *site.OptionGroup) { shown.Input.Name = "" }, "site.OptionGroup.Input needs a Name"},
		{"no Options", func(shown *site.OptionGroup) { shown.Options = nil }, "site.OptionGroup needs Options"},
		{"Options[1] with no Value", func(shown *site.OptionGroup) { shown.Options[1].Value = "" }, "site.OptionGroup.Options[1] needs a Value"},
		{"Options[1] with no Title", func(shown *site.OptionGroup) { shown.Options[1].Title = "" }, "site.OptionGroup.Options[1] needs a Title"},
		{"two options of one Value", func(shown *site.OptionGroup) { shown.Options[1].Value = "pro" }, `site.OptionGroup has two options "pro": each needs a Value of its own`},
		{"a Value no option has", func(shown *site.OptionGroup) { shown.Value = "mini" }, `site.OptionGroup.Value "mini" matches no option's Value`},
		{"the input's Type", func(shown *site.OptionGroup) { shown.Input = thtml.Input{Name: "model", Type: thtml.InputTypeCheckbox} }, "site.OptionGroup writes its Input's Type itself: leave Type out, and set what the part's own fields offer"},
		{"the input's ID", func(shown *site.OptionGroup) { shown.Input = thtml.Input{Name: "model", ID: "x"} }, "site.OptionGroup writes its Input's ID itself: leave ID out, and set what the part's own fields offer"},
		{"the input's Value", func(shown *site.OptionGroup) { shown.Input = thtml.Input{Name: "model", Value: "x"} }, "site.OptionGroup writes its Input's Value itself: leave Value out, and set what the part's own fields offer"},
		{"the input's Checked", func(shown *site.OptionGroup) { shown.Input = thtml.Input{Name: "model", Checked: true} }, "site.OptionGroup writes its Input's Checked itself: leave Checked out, and set what the part's own fields offer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := optionGroup()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("an OptionGroup with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
