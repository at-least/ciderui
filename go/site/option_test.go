package site_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	h "maragu.dev/gomponents/html"
)

func optionGroup() site.OptionGroup {
	return site.OptionGroup{
		Name:  "model",
		Value: "pro",
		Options: []site.Option{
			{Value: "pro", Title: "Cider Phone 3", Detail: "6.3-inch display"},
			{Value: "max", Title: "Cider Phone 3 Max", Detail: ""},
		},
		Attrs: nil,
	}
}

func TestOptionGroupRendersTheExamples(t *testing.T) {
	unchecked := site.OptionGroup{Name: "storage", Value: "", Options: []site.Option{{Value: "256", Title: "256GB", Detail: ""}}, Attrs: nil}
	example.Check(t, unchecked, "../../components/site/option/examples/option.html")

	checked := optionGroup()
	checked.Options = checked.Options[:1]
	example.Check(t, checked, "../../components/site/option/examples/checked.html")
}

func TestOptionGroupChecksTheOptionItsValueNames(t *testing.T) {
	const pro = `<input class="cui-option-input" type="radio" id="model-pro" name="model" value="pro"`
	const maxOption = `<input class="cui-option-input" type="radio" id="model-max" name="model" value="max"`
	for _, row := range []struct {
		value string
		want  []string
	}{
		{"pro", []string{pro + " checked>", maxOption + ">"}},
		{"max", []string{pro + ">", maxOption + " checked>"}},
		{"", []string{pro + ">", maxOption + ">"}},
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

func TestOptionGroupAttrsGoOnEachInput(t *testing.T) {
	shown := optionGroup()
	shown.Attrs = h.Disabled()
	got := example.Render(shown)
	for _, want := range []string{
		`<input class="cui-option-input" type="radio" id="model-pro" name="model" value="pro" checked disabled>`,
		`<input class="cui-option-input" type="radio" id="model-max" name="model" value="max" disabled>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("a radio input lost the group's Attrs\n got: %s\nwant: …%s…", got, want)
		}
	}
}

func TestOptionGroupPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*site.OptionGroup)
		want   string
	}{
		{"no Name", func(shown *site.OptionGroup) { shown.Name = "" }, "site.OptionGroup needs a Name"},
		{"no Options", func(shown *site.OptionGroup) { shown.Options = nil }, "site.OptionGroup needs Options"},
		{"Options[1] with no Value", func(shown *site.OptionGroup) { shown.Options[1].Value = "" }, "site.OptionGroup.Options[1] needs a Value"},
		{"Options[1] with no Title", func(shown *site.OptionGroup) { shown.Options[1].Title = "" }, "site.OptionGroup.Options[1] needs a Title"},
		{"two options of one Value", func(shown *site.OptionGroup) { shown.Options[1].Value = "pro" }, `site.OptionGroup has two options "pro": each needs a Value of its own`},
		{"a Value no option has", func(shown *site.OptionGroup) { shown.Value = "mini" }, `site.OptionGroup.Value "mini" matches no option's Value`},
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
