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
	sidebar := console.ConsoleSidebar{AriaLabel: "CrashCart", Home: "#home", Wordmark: "CrashCart", SkipLabel: "Skip to Content", OpenAriaLabel: "Menu", CloseAriaLabel: "Close", Top: nil, Footer: nil, Current: "#projects", Sections: []console.ConsoleMenuSection{{Title: "", Items: []console.ConsoleMenuItem{
		{Href: "#projects", Label: "All Projects", Icon: lucide.Icon{}, Children: nil},
		{Href: "#issues", Label: "All Issues", Icon: lucide.Icon{}, Children: nil},
	}}}}
	return h.Div(h.Class("cui-console-page"), console.ConsoleContent{Sidebar: &sidebar, Back: nil, Title: "All Projects", Detail: "Every project you can see, the ones that need you first.", Actions: nil, Children: nil})
}

func rhythmNodes() g.Node {
	return h.Div(h.Class("cui-console-page"), console.ConsoleContent{Sidebar: nil, Back: nil, Title: "Findings", Detail: "", Actions: nil, Children: g.Group{
		console.ConsoleSection{Title: "Needs You", Detail: "", Attrs: nil, Children: g.Group{h.P(g.Text("A section’s first block.")), h.P(g.Text("Its second."))}},
		console.ConsoleSection{Title: "Closed", Detail: "", Attrs: nil, Children: h.P(g.Text("The next section’s block."))},
	}})
}

func TestContentRendersTheExamples(t *testing.T) {
	example.Check(t, contentNodes(), "console/console-content/examples/content.html", "")
	example.Check(t, rhythmNodes(), "console/console-content/examples/rhythm.html", "")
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
			shown := console.ConsoleContent{Sidebar: nil, Back: nil, Title: "x", Detail: "", Actions: nil, Children: nil}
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
			Top:            nil,
			Footer:         nil,
			Sections:       nil,
			Current:        "",
		},
		Back:     nil,
		Title:    "All Projects",
		Detail:   "",
		Actions:  nil,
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
