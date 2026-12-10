package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
)

func TestTabsRendersTheExamples(t *testing.T) {
	underlined := []console.ConsoleTab{
		{Label: "Overview", Href: "#overview"},
		{Label: "Issues", Href: "#issues"},
		{Label: "Releases", Href: "#releases"},
	}
	example.Check(t, console.ConsoleTabs{AriaLabel: "Project", Tabs: underlined, Current: "#overview"}, "../../components/console/console-tabs/examples/tabs.html")
}
