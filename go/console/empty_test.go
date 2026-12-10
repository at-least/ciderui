package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
)

func TestEmptyRendersTheExamples(t *testing.T) {
	example.Check(t, console.ConsoleEmpty{Size: console.ConsoleEmptySizeSmall, Title: "No Data", Detail: "Nothing was reported in this period."}, "../../components/console/console-empty/examples/small.html")

	example.Check(t, console.ConsoleEmpty{Size: console.ConsoleEmptySizeLarge, Title: "No Projects", Detail: "Create a project to get a DSN for your app."}, "../../components/console/console-empty/examples/large.html")
}
