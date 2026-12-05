package site_test

import (
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func company() g.Node { return h.A(h.Href("/company/"), g.Text("Example Inc.")) }

func TestFooterRendersTheExample(t *testing.T) {
	example.Check(t, site.Footer{Copyright: company()}, "site/footer/examples/footer.html", "")
}

func TestFooterPanicsWithoutACopyright(t *testing.T) {
	if got, want := panicOf(site.Footer{Copyright: nil}), "site.Footer needs a Copyright"; got != want {
		t.Errorf("a Footer with no Copyright: Render panicked with %q, want %q", got, want)
	}
}
