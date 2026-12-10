package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
)

func TestEmptyRendersTheExamples(t *testing.T) {
	example.Check(t, console.ConsoleEmpty{Size: console.ConsoleEmptySizeSmall, Title: "No Data", Detail: "Nothing was reported in this period."}, "../../components/console/console-empty/examples/small.html")
	// large.html is not checked: the Swift kit, which writes it, keeps Lucide's <polyline>, which go/lucide draws as a
	// path (decision 88), and the Go kit goes before it learns the polyline
}
