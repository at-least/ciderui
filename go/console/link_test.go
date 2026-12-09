package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func TestLinkRendersTheExample(t *testing.T) {
	example.Check(t, div("cui-console-page", thtml.P{Children: []thtml.Phrasing{textLink("#all", "See All")}}), "../../components/console/console-link/examples/link.html")
}
