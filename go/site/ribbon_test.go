package site_test

import (
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	"github.com/newlix/thtml"
)

func TestRibbonRendersTheExamples(t *testing.T) {
	example.Check(t, site.Ribbon{Children: []thtml.Phrasing{
		thtml.Text("Pre-order Cider Phone Fold now. Already have one saved for pre-order? "),
		site.Link{Element: thtml.A{Href: "#checkout", Children: text("Check out now")}},
	}}, "../../components/site/ribbon/examples/ribbon.html")
}
