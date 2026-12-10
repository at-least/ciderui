package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func contentNodes() thtml.Div {
	sidebar := console.ConsoleSidebar{AriaLabel: "CrashCart", Home: "#home", Wordmark: "CrashCart", SkipLabel: "Skip to Content", OpenAriaLabel: "Menu", CloseAriaLabel: "Close", Footer: nil, Current: "#projects", Sections: []console.ConsoleMenuSection{{Title: "", Items: []console.ConsoleMenuItem{
		{Href: "#projects", Label: "All Projects", Icon: thtml.SVG{}},
		{Href: "#issues", Label: "All Issues", Icon: thtml.SVG{}},
	}}}}
	return div("cui-console-page", console.ConsoleContent{Sidebar: &sidebar, Back: nil, Title: "All Projects", Detail: "Every project you can see, the ones that need you first.", Children: nil})
}

func rhythmNodes() thtml.Div {
	return div("cui-console-page", console.ConsoleContent{Sidebar: nil, Back: nil, Title: "Findings", Detail: "", Children: []thtml.Flow{
		console.ConsoleSection{Title: "Needs You", Detail: "", Children: []thtml.Flow{p("A section’s first block."), p("Its second.")}},
		console.ConsoleSection{Title: "Closed", Detail: "", Children: []thtml.Flow{p("The next section’s block.")}},
	}})
}

func TestContentRendersTheExamples(t *testing.T) {
	example.Check(t, contentNodes(), "../../components/console/console-content/examples/content.html")
	example.Check(t, rhythmNodes(), "../../components/console/console-content/examples/rhythm.html")
}
