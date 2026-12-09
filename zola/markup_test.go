package zola

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/example"
	"github.com/at-least/ciderui/internal/harness"
	"github.com/at-least/ciderui/internal/kit"
)

const (
	nav   = `[{"label": "Store", "href": "/store"}, {"label": "Laptops", "href": "/laptops"}, {"label": "Tablets", "href": "/tablets"}, {"label": "Support", "href": "/support"}]`
	words = `aria_label="Global" skip_label="Skip to Content" open_aria_label="Menu" close_aria_label="Close"`
)

var markupCases = []struct{ example, tera string }{
	{"globalnav/globalnav", `{{ <cui_globalnav wordmark="Cider" home="/" links={` + nav + `} ` + words + ` /> }}`},
	{"footer/footer", `{{ <cui_footer copyright="Example Inc." href="/company/" /> }}`},
	{"footer/directory", `{{ <cui_footer copyright="Example Inc." href="/company/" directory_aria_label="Directory" directory={[{"title": "Products", "links": [{"label": "Store", "href": "/store/"}, {"label": "Laptops", "href": "/laptops/"}, {"label": "Phones", "href": "/phones/"}]}, {"title": "Account", "links": [{"label": "Your Account", "href": "/account/"}, {"label": "Order History", "href": "/orders/"}]}]} /> }}`},
	{"list/list", `{% <cui_list> %}` + strings.Join([]string{
		`{{ <cui_list_row title="Software keyboard fails to appear in a playground app" href="#keyboard" detail="The on-screen keyboard does not appear when editing a text field in an app made and run in Swift Playgrounds. It happens in a new, empty app too, with no code of its own." aside="3 replies · 8m" /> }}`,
		`{{ <cui_list_row title="Enrollment still pending after ten days" href="#enrollment" detail="Payment went through and the ID was sent the same day." aside="12 replies · 2h" /> }}`,
		`{{ <cui_list_row title="Widgets stop refreshing after an update" href="#widgets" /> }}`,
	}, "\n") + `{% </cui_list> %}`},
}

// every case on one page, each between its own begin and end comment:
// one build for all, and a case's markup cut out exactly
func TestComponentsWriteTheExamples(t *testing.T) {
	repo := harness.Repo(t)
	var page strings.Builder
	for _, tc := range markupCases {
		fmt.Fprintf(&page, "<!--begin %s-->\n%s\n<!--end %s-->\n", tc.example, tc.tera, tc.example)
	}
	out := buildSite(t, map[string]string{
		"content/parity/_index.md": "+++\ntitle = \"Parity\"\ntemplate = \"parity.html\"\n+++\n",
		"templates/parity.html":    page.String(),
	})
	built, err := os.ReadFile(filepath.Join(out, "parity/index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range markupCases {
		_, after, ok := strings.Cut(string(built), "<!--begin "+tc.example+"-->")
		if !ok {
			t.Fatalf("%s: no begin comment in the built page", tc.example)
		}
		markup, _, ok := strings.Cut(after, "<!--end "+tc.example+"-->")
		if !ok {
			t.Fatalf("%s: no end comment in the built page", tc.example)
		}
		part, file, _ := strings.Cut(tc.example, "/")
		src, err := repo.ExampleHTML(kit.Part{Set: "site", Name: part, Dir: "components/site/" + part}, file+".html")
		if err != nil {
			t.Fatal(err)
		}
		if got, want := example.Trimmed(markup), example.Trimmed(string(src)); got != want {
			at := 0
			for at < min(len(got), len(want)) && got[at] == want[at] {
				at++
			}
			t.Errorf("%s: first differs at byte %d:\n got: %q\nwant: %q", tc.example, at, got[max(0, at-40):min(len(got), at+60)], want[max(0, at-40):min(len(want), at+60)])
		}
	}
}
