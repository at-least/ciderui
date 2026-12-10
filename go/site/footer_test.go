package site_test

import (
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
)

func TestFooterRendersTheExample(t *testing.T) {
	example.Check(t, site.Footer{Copyright: "Example Inc.", Href: "/company/"}, "../../components/site/footer/examples/footer.html")
}
