package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

func sidebarNodes() console.ConsoleSidebar {
	signOut := []thtml.Flow{thtml.Form{Action: "#sign-out", Method: thtml.MethodPost, Children: []thtml.Flow{
		console.ConsoleBtn[thtml.Button]{Element: thtml.Button{Type: thtml.ButtonTypeSubmit}, Label: "Sign Out", Icon: nil, Variant: console.ConsoleBtnVariantPlain, Size: console.ConsoleBtnSizeMedium, Destructive: false},
	}}}
	return console.ConsoleSidebar{AriaLabel: "CrashCart", Home: "#home", Wordmark: "CrashCart", SkipLabel: "Skip to Content", OpenAriaLabel: "Menu", CloseAriaLabel: "Close", Footer: signOut, Current: "#issues", Sections: []console.ConsoleMenuSection{
		{Title: "", Items: []console.ConsoleMenuItem{
			{Href: "#projects", Label: "All Projects", Icon: lucide.LayoutGrid},
			{Href: "#issues", Label: "All Issues", Icon: lucide.Bug},
		}},
		{Title: "Projects", Items: []console.ConsoleMenuItem{
			{Href: "#shop", Label: "Shop", Icon: thtml.SVG{}},
			{Href: "#demo", Label: "Demo Shop", Icon: thtml.SVG{}},
		}},
		{Title: "", Items: []console.ConsoleMenuItem{
			{Href: "#alerts", Label: "Alerts", Icon: lucide.Bell},
		}},
	}}
}

func TestSidebarRendersTheExample(t *testing.T) {
	example.Check(t, div("cui-console-page", sidebarNodes()), "../../components/console/console-sidebar/examples/sidebar.html")
}
