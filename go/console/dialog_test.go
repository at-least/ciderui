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
	open := console.ConsoleBtn[thtml.Button]{Element: thtml.Button{Command: thtml.CommandShowModal, Commandfor: "ignore"}, Label: "Ignore…", Icon: nil, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false}
	example.Check(t, flows{open, ignoreDialog()}, "../../components/console/console-dialog/examples/dialog.html")
}

func TestDialogKeepsThePagesOtherARIA(t *testing.T) {
	dialog := ignoreDialog()
	dialog.Element.ARIA.Roledescription = "confirmation"
	want := `aria-describedby="ignore-body" aria-labelledby="ignore-title" aria-roledescription="confirmation"`
	if got := example.Render(dialog); !strings.Contains(got, want) {
		t.Errorf("a dialog whose element carries the page's aria-roledescription wrote\n got: %s\nwant it holding: %s", got, want)
	}
}
