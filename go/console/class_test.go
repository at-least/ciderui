package console_test

import (
	"io"
	"slices"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

var pageClass = []thtml.Class{example.PageClass}

// ConsoleChartBar and ConsoleMenuItem are drawn by their chart and their menu, not alone: PagesClass names a row by
// its node's type, so each is the part that draws it, under its own name
type (
	ConsoleChartBar struct{ bar console.ConsoleChartBar }
	ConsoleMenuItem struct{ item console.ConsoleMenuItem }
)

func (b ConsoleChartBar) Render(w io.Writer) error {
	shown := chart()
	shown.Bars = []console.ConsoleChartBar{b.bar}
	return shown.Render(w)
}

func (i ConsoleMenuItem) Render(w io.Writer) error {
	return console.ConsoleMenu{AriaLabel: "x", Sections: []console.ConsoleMenuSection{{Title: "", Items: []console.ConsoleMenuItem{i.item}}}, Current: ""}.Render(w)
}

// a part on the page's own element keeps the page's classes after its own
func TestEachPartWritesThePagesClass(t *testing.T) {
	button := consoleBtn("x")
	button.Element.Class = pageClass
	link := console.ConsoleBtn[thtml.A]{Element: thtml.A{Href: "/x", Class: pageClass}, Label: "x", Icon: nil, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false}
	plotted := chart()
	plotted.Plot.Class = pageClass
	example.PagesClass(t, ".", []example.ClassRow{
		{Root: "cui-console-btn", Node: button},
		{Root: "cui-console-btn", Node: link},
		{Root: "cui-console-chart-svg", Node: plotted},
		{Root: "cui-console-chart-mark", Node: ConsoleChartBar{bar: console.ConsoleChartBar{Title: "x", Mark: thtml.SVGRect{Class: pageClass}}}},
		{Root: "cui-console-checkbox-input", Node: console.ConsoleCheckbox{Label: "x", Input: thtml.Input{Name: "x", Class: pageClass}}},
		{Root: "cui-console-code", Node: console.ConsoleCode{Element: thtml.Code{Class: pageClass}}},
		{Root: "cui-console-dialog", Node: console.ConsoleDialog{Element: thtml.Dialog{ID: "x", Class: pageClass}, Title: "x", Children: nil, Actions: []thtml.Phrasing{thtml.Text("x")}}},
		{Root: "cui-console-field-input", Node: console.ConsoleField[thtml.Input]{Label: "x", Error: "", Control: thtml.Input{ID: "x", Class: pageClass}}},
		{Root: "cui-console-field-input", Node: console.ConsoleField[thtml.Textarea]{Label: "x", Error: "", Control: thtml.Textarea{ID: "x", Class: pageClass}}},
		{Root: "cui-console-field-input", Node: console.ConsoleField[thtml.Select]{Label: "x", Error: "", Control: thtml.Select{ID: "x", Class: pageClass}}},
		{Root: "cui-console-link", Node: console.ConsoleLink{Element: thtml.A{Href: "/x", Class: pageClass}}},
		{Root: "cui-console-menu-icon", Node: ConsoleMenuItem{item: console.ConsoleMenuItem{Href: "/x", Label: "x", Icon: thtml.SVG{Class: pageClass, Children: lucide.Bell.Children}}}},
		{Root: "cui-console-message", Node: console.ConsoleMessage[thtml.P]{Element: thtml.P{Class: pageClass}, Error: false}},
		{Root: "cui-console-field-input", Node: console.ConsoleSelect{Select: thtml.Select{Class: pageClass}}},
		{Root: "", Node: tableOfBodyClass()},
	})
}

// the table writes no class of its own on its body, which keeps the page's alone
func tableOfBodyClass() console.ConsoleTable {
	table := jobsTable()
	table.Body.Class = pageClass
	return table
}

// the parts that take the page's own element are these, each with a row above: another that grows one fails here
// and there
func TestThePartsOnThePagesElementAreThese(t *testing.T) {
	got := example.Decorators(".")
	slices.Sort(got)
	want := []string{"ConsoleBtn", "ConsoleChart", "ConsoleChartBar", "ConsoleCheckbox", "ConsoleCode", "ConsoleDialog", "ConsoleField", "ConsoleLink", "ConsoleMenuItem", "ConsoleMessage", "ConsoleSelect", "ConsoleTable"}
	if !slices.Equal(got, want) {
		t.Errorf("types holding the page's element: %v, want %v", got, want)
	}
}
