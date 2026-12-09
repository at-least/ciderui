package console_test

import (
	"bytes"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func contentNodes() g.Node {
	sidebar := console.ConsoleSidebar{AriaLabel: "CrashCart", Home: "#home", Wordmark: "CrashCart", SkipLabel: "Skip to Content", OpenAriaLabel: "Menu", CloseAriaLabel: "Close", Footer: nil, Current: "#projects", Sections: []console.ConsoleMenuSection{{Title: "", Items: []console.ConsoleMenuItem{
		{Href: "#projects", Label: "All Projects", Icon: lucide.Icon{}},
		{Href: "#issues", Label: "All Issues", Icon: lucide.Icon{}},
	}}}}
	return h.Div(h.Class("cui-console-page"), console.ConsoleContent{Sidebar: &sidebar, Back: nil, Title: "All Projects", Detail: "Every project you can see, the ones that need you first.", Children: nil})
}

func rhythmNodes() g.Node {
	return h.Div(h.Class("cui-console-page"), console.ConsoleContent{Sidebar: nil, Back: nil, Title: "Findings", Detail: "", Children: g.Group{
		console.ConsoleSection{Title: "Needs You", Detail: "", Children: g.Group{h.P(g.Text("A section’s first block.")), h.P(g.Text("Its second."))}},
		console.ConsoleSection{Title: "Closed", Detail: "", Children: h.P(g.Text("The next section’s block."))},
	}})
}

func TestContentRendersTheExamples(t *testing.T) {
	example.Check(t, contentNodes(), "../../components/console/console-content/examples/content.html")
	example.Check(t, rhythmNodes(), "../../components/console/console-content/examples/rhythm.html")
}

func TestContentPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleContent)
		want   string
	}{
		{"no Title", func(c *console.ConsoleContent) { c.Title = "" }, "console.ConsoleContent needs a Title"},
		{"a Back with no Href", func(c *console.ConsoleContent) { c.Back = &console.ConsoleContentBack{Href: "", Label: "Home"} }, "console.ConsoleContent.Back needs an Href"},
		{"a Back with no Label", func(c *console.ConsoleContent) { c.Back = &console.ConsoleContentBack{Href: "/", Label: ""} }, "console.ConsoleContent.Back needs a Label"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := console.ConsoleContent{Sidebar: nil, Back: nil, Title: "x", Detail: "", Children: nil}
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Content with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestContentWritesNothingWhenSidebarIsInvalid(t *testing.T) {
	content := console.ConsoleContent{
		Sidebar: &console.ConsoleSidebar{
			AriaLabel:      "",
			Home:           "",
			Wordmark:       "",
			SkipLabel:      "",
			OpenAriaLabel:  "",
			CloseAriaLabel: "",
			Footer:         nil,
			Sections:       nil,
			Current:        "",
		},
		Back:     nil,
		Title:    "All Projects",
		Detail:   "",
		Children: nil,
	}
	var buf bytes.Buffer
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		if err := content.Render(&buf); err != nil {
			t.Errorf("Render of a content whose sidebar has no AriaLabel returned %v, want a panic", err)
		}
	}()
	if got, want := recovered, "console.ConsoleSidebar needs an AriaLabel"; got != want {
		t.Errorf("a content whose sidebar has no AriaLabel panicked with %v, want %q", got, want)
	}
	if got := buf.String(); got != "" {
		t.Errorf("a content whose sidebar has no AriaLabel wrote %q before panicking, want nothing", got)
	}
}
