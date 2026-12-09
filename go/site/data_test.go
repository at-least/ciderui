package site_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	"github.com/newlix/thtml"
)

// A value a site reads from its data (a record's text, how many records, a stored choice) renders whatever it is, the
// empty value included: a render-time panic is for a mistake in code, and a blank in a hand-edited store would
// otherwise take the whole page down.
func TestDataValuesRenderEmpty(t *testing.T) {
	storage := func(current string, options ...site.Option) site.OptionGroup {
		return site.OptionGroup{Input: thtml.Input{Name: "storage"}, Value: current, Options: options}
	}
	untitled := page()
	untitled.Title = ""
	for _, tc := range []struct {
		name string
		node thtml.Node
		want string
	}{
		{"a list of no Rows", site.List{Rows: nil}, ``},
		{"a list row of no Title", site.List{Rows: []site.ListRow{{Title: "", Href: "/t/1", Detail: "", Aside: ""}}}, `<ul class="cui-list"><li class="cui-list-row"><div></div></li></ul>`},
		{"a dl of no Items", site.Dl{Element: thtml.Dl{ID: "facts"}, Items: nil}, `<dl class="cui-dl" id="facts"></dl>`},
		{"a dl item of no Term", site.Dl{Element: thtml.Dl{}, Items: []site.DlItem{{Term: "", Details: []thtml.Flow{thtml.Text("v")}}}}, `<dl class="cui-dl"><div><dt></dt><dd>v</dd></div></dl>`},
		{"an accordion of no Items", site.Accordion{Items: nil}, ``},
		{"an accordion item of no Question", site.Accordion{Items: []site.AccordionItem{{Question: "", Children: nil}}}, `<summary class="cui-accordion-question"><svg`},
		{"an option group of no Options", storage(""), ``},
		{"an option of no Value or Title", storage("", site.Option{Value: "", Title: "", Detail: ""}), `<input name="storage" type="radio" value="" class="cui-option-input" id="storage-0"><label for="storage-0" class="cui-option-label"><span class="cui-option-title"></span></label>`},
		{"two options of one Value", storage("", site.Option{Value: "256", Title: "256GB", Detail: ""}, site.Option{Value: "256", Title: "256GB", Detail: ""}), `id="storage-1"`},
		{"a Value no option has", storage("1TB", site.Option{Value: "256", Title: "256GB", Detail: ""}), `<input name="storage" type="radio" value="256"`},
		{"a page of no Title", untitled, `<title></title>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if message := panicOf(tc.node); message != "" {
				t.Fatalf("%s: Render panicked with %q, want it rendered", tc.name, message)
			}
			got := example.Render(tc.node)
			if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
				t.Errorf("%s rendered\n got: %s\nwant: %s", tc.name, got, tc.want)
			}
		})
	}
}
