package site_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	h "maragu.dev/gomponents/html"
)

func option(name, value, title string) site.Option {
	return site.Option{Name: name, Value: value, Title: title, Detail: "", Checked: false, Attrs: nil}
}

func TestOptionRendersTheExamples(t *testing.T) {
	example.Check(t, option("storage", "256", "256GB"), "site/option/examples/option.html", "")

	checked := option("model", "pro", "Cider Phone 3")
	checked.Detail, checked.Checked = "6.3-inch display", true
	example.Check(t, checked, "site/option/examples/checked.html", "")
}

func TestOptionAttrsGoOnItsInput(t *testing.T) {
	shown := option("x", "v", "x")
	shown.Attrs = h.Disabled()
	want := `<input class="cui-option-input" type="radio" id="x-v" name="x" value="v" disabled>`
	if got := example.Render(shown); !strings.Contains(got, want) {
		t.Errorf("the radio input lost its Attrs\n got: %s\nwant: …%s…", got, want)
	}
}

func TestOptionPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*site.Option)
		want   string
	}{
		{"no Name", func(shown *site.Option) { shown.Name = "" }, "site.Option needs a Name"},
		{"no Value", func(shown *site.Option) { shown.Value = "" }, "site.Option needs a Value"},
		{"no Title", func(shown *site.Option) { shown.Title = "" }, "site.Option needs a Title"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := option("x", "x", "x")
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("an Option with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
