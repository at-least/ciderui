package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func dialogButton(label string, variant console.ConsoleBtnVariant) console.ConsoleBtn[thtml.Button] {
	// a submit closes the form of method="dialog"; a type="button" would not
	return console.ConsoleBtn[thtml.Button]{Element: thtml.Button{Type: thtml.ButtonTypeSubmit}, Label: label, Variant: variant, Size: console.ConsoleBtnSizeMedium, Destructive: false}
}

func ignoreDialog() console.ConsoleDialog {
	return console.ConsoleDialog{
		Element:  thtml.Dialog{ID: "ignore"},
		Title:    "Ignore 3 issues?",
		Children: []thtml.Flow{p("Ignored issues come back when the condition you choose is met.")},
		Actions:  []thtml.Phrasing{dialogButton("Cancel", console.ConsoleBtnVariantGray), dialogButton("Ignore", console.ConsoleBtnVariantFilled)},
	}
}

func TestDialogRendersTheExample(t *testing.T) {
	// command and commandfor: thtml has no field for them, as gomponents had none, so they go through Attrs
	open := console.ConsoleBtn[thtml.Button]{Element: thtml.Button{Attrs: []thtml.Attr{{Name: "commandfor", Value: "ignore"}, {Name: "command", Value: "show-modal"}}}, Label: "Ignore…", Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false}
	example.Check(t, nodes{open, ignoreDialog()}, "../../components/console/console-dialog/examples/dialog.html")
}

func TestDialogPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleDialog)
		want   string
	}{
		{"an Element of no ID", func(d *console.ConsoleDialog) { d.Element.ID = "" }, "console.ConsoleDialog.Element needs an ID"},
		{"no Title", func(d *console.ConsoleDialog) { d.Title = "" }, "console.ConsoleDialog needs a Title"},
		{"no Actions", func(d *console.ConsoleDialog) { d.Actions = nil }, "console.ConsoleDialog needs Actions"},
		{"an Element of ARIA", func(d *console.ConsoleDialog) { d.Element.ARIA.Label = "x" }, "console.ConsoleDialog writes its Element's ARIA itself: leave ARIA out, and set what the part's own fields offer"},
		{"an Element of Children", func(d *console.ConsoleDialog) {
			d.Element = builtApart(thtml.Dialog{ID: d.Element.ID, Children: []thtml.Flow{p("x")}})
		}, "console.ConsoleDialog writes its Element's Children itself: leave Children out, and set what the part's own fields offer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := ignoreDialog()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Dialog with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
