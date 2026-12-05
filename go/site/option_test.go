package site_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	h "maragu.dev/gomponents/html"
)

func TestOptionRendersTheExamples(t *testing.T) {
	example.Check(t, site.Option{Name: "storage", Value: "256", Title: "256GB", Detail: "", Checked: false, Attrs: nil}, "site/option/examples/option.html", "")
	example.Check(t, site.Option{Name: "model", Value: "pro", Title: "Cider Phone 3", Detail: "6.3-inch display", Checked: true, Attrs: nil}, "site/option/examples/checked.html", "")
}

func TestOptionAttrsGoOnItsInput(t *testing.T) {
	got := example.Render(site.Option{Name: "x", Value: "v", Title: "x", Detail: "", Checked: false, Attrs: h.Disabled()})
	want := `<input class="cui-option-input" type="radio" id="x-v" name="x" value="v" disabled>`
	if !strings.Contains(got, want) {
		t.Errorf("the radio input lost its Attrs\n got: %s\nwant substring: %s", got, want)
	}
}

func TestOptionPanics(t *testing.T) {
	example.Panics(t, func() site.Option {
		return site.Option{Name: "x", Value: "x", Title: "x", Detail: "", Checked: false, Attrs: nil}
	}, []example.Break[site.Option]{
		{Want: "site.Option needs a Name", Change: func(option *site.Option) { option.Name = "" }},
		{Want: "site.Option needs a Value", Change: func(option *site.Option) { option.Value = "" }},
		{Want: "site.Option needs a Title", Change: func(option *site.Option) { option.Title = "" }},
	})
}
