package console_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func dialogButton(label string, variant console.ConsoleBtnVariant) console.ConsoleBtn[thtml.Button] {
	// a submit closes the form of method="dialog"; a type="button" would not
	return console.ConsoleBtn[thtml.Button]{Element: thtml.Button{Type: thtml.ButtonTypeSubmit}, Label: label, Icon: nil, Variant: variant, Size: console.ConsoleBtnSizeMedium, Destructive: false}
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
	open := console.ConsoleBtn[thtml.Button]{Element: thtml.Button{Attrs: []thtml.Attr{{Name: "commandfor", Value: "ignore"}, {Name: "command", Value: "show-modal"}}}, Label: "Ignore…", Icon: nil, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false}
	example.Check(t, nodes{open, ignoreDialog()}, "../../components/console/console-dialog/examples/dialog.html")
}

func TestDialogPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleDialog)
		want   string
	}{
		{"an Element of no ID", func(d *console.ConsoleDialog) { d.Element.ID = "" }, "console.ConsoleDialog.Element needs an ID"},
		{"no Actions", func(d *console.ConsoleDialog) { d.Actions = nil }, "console.ConsoleDialog needs Actions"},
		{"an Element of aria-labelledby", func(d *console.ConsoleDialog) {
			d.Element = builtApart(thtml.Dialog{ID: d.Element.ID, ARIA: thtml.ARIA{Labelledby: []thtml.ID{"x"}}})
		}, "console.ConsoleDialog writes its Element's ARIA.Labelledby itself: leave ARIA.Labelledby out, and set what the part's own fields offer"},
		{"an Element of aria-describedby", func(d *console.ConsoleDialog) {
			d.Element = builtApart(thtml.Dialog{ID: d.Element.ID, ARIA: thtml.ARIA{Describedby: []thtml.ID{"x"}}})
		}, "console.ConsoleDialog writes its Element's ARIA.Describedby itself: leave ARIA.Describedby out, and set what the part's own fields offer"},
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

func TestDialogOfNoTitleWritesAnEmptyHeadingForThePagesScript(t *testing.T) {
	// a confirm dialog whose words a script writes before it opens: the page invents none
	dialog := console.ConsoleDialog{Element: thtml.Dialog{ID: "confirm"}, Title: "", Children: nil, Actions: []thtml.Phrasing{dialogButton("OK", console.ConsoleBtnVariantFilled)}}
	want := `<dialog class="cui-console-dialog" id="confirm" aria-labelledby="confirm-title"><h2 class="cui-console-dialog-title" id="confirm-title"></h2><form method="dialog" class="cui-console-dialog-actions"><button type="submit" class="cui-console-btn" data-variant="filled">OK</button></form></dialog>`
	if got := example.Render(dialog); got != want {
		t.Errorf("a dialog of no Title or Children wrote\n got: %s\nwant: %s", got, want)
	}
}

func TestDialogKeepsThePagesOtherARIA(t *testing.T) {
	dialog := ignoreDialog()
	dialog.Element.ARIA.Roledescription = "confirmation"
	want := `aria-describedby="ignore-body" aria-labelledby="ignore-title" aria-roledescription="confirmation"`
	if got := example.Render(dialog); !strings.Contains(got, want) {
		t.Errorf("a dialog whose element carries the page's aria-roledescription wrote\n got: %s\nwant it holding: %s", got, want)
	}
}
