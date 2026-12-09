package console_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func option(words string) thtml.Option {
	return thtml.Option{Children: []thtml.Phrasing{thtml.Text(words)}}
}

func TestSelectRendersTheExample(t *testing.T) {
	field := console.ConsoleField[thtml.Select]{Label: "Level", Error: "", Control: thtml.Select{ID: "level", Name: "level", Children: []thtml.SelectChild{
		option("Any Level"), option("Fatal"), option("Error"),
	}}}
	example.Check(t, field, "../../components/console/console-field/examples/select.html")
}

func textField(id thtml.ID, label, err string, input thtml.Input) console.ConsoleField[thtml.Input] {
	input.ID = id
	return console.ConsoleField[thtml.Input]{Label: label, Error: err, Control: input}
}

func TestFieldRendersTheFieldsExample(t *testing.T) {
	fields := div("grid max-w-80 gap-4",
		textField("project", "Project Name", "", thtml.Input{Value: new("Shop")}),
		textField("search", "Search", "", thtml.Input{Placeholder: "is:unresolved level:error"}),
		textField("url", "Webhook URL", "Enter a URL that starts with https://.", thtml.Input{Value: new("htp:/example")}),
		textField("dsn", "DSN", "", thtml.Input{Value: new("https://key@crashcart.test/1"), Disabled: true}),
		console.ConsoleField[thtml.Textarea]{Label: "Note", Error: "", Control: thtml.Textarea{ID: "note", Rows: new(3), Placeholder: "What did you decide?"}},
	)
	example.Check(t, fields, "../../components/console/console-field/examples/fields.html")
}

func TestFieldOfASelectWithAnErrorWiresItToTheSelect(t *testing.T) {
	field := console.ConsoleField[thtml.Select]{Label: "Level", Error: "Pick one.", Control: thtml.Select{ID: "level"}}
	want := `<span class="cui-console-select"><select class="cui-console-field-input" id="level" aria-describedby="level-error" aria-invalid="true">`
	if got := example.Render(field); !strings.Contains(got, want) {
		t.Errorf("a select field with an Error did not wire it to its select:\n got: %s\nwant: …%s…", got, want)
	}
}

func TestFieldKeepsThePagesOtherARIA(t *testing.T) {
	field := textField("invoice", "Invoice", "Too short.", thtml.Input{ARIA: thtml.ARIA{Autocomplete: thtml.AriaAutocompleteNone}})
	want := `<input class="cui-console-field-input" id="invoice" aria-autocomplete="none" aria-describedby="invoice-error" aria-invalid="true">`
	if got := example.Render(field); !strings.Contains(got, want) {
		t.Errorf("a field whose input carries the page's aria-autocomplete wrote\n got: %s\nwant it holding: %s", got, want)
	}
}

func TestFieldPanics(t *testing.T) {
	for _, tc := range []struct {
		name string
		node thtml.Node
		want string
	}{
		{"no Label", textField("x", "", "", thtml.Input{}), "console.ConsoleField needs a Label"},
		{"an input of no ID", console.ConsoleField[thtml.Input]{Label: "x", Error: "", Control: thtml.Input{}}, "console.ConsoleField.Control needs an ID"},
		{"a textarea of no ID", console.ConsoleField[thtml.Textarea]{Label: "x", Error: "", Control: thtml.Textarea{}}, "console.ConsoleField.Control needs an ID"},
		{"a select of no ID", console.ConsoleField[thtml.Select]{Label: "x", Error: "", Control: thtml.Select{}}, "console.ConsoleField.Control needs an ID"},
		{"a Control of aria-describedby", textField("x", "x", "", builtApart(thtml.Input{ARIA: thtml.ARIA{Describedby: []thtml.ID{"x"}}})), "console.ConsoleField writes its Control's ARIA.Describedby itself: leave ARIA.Describedby out, and set what the part's own fields offer"},
		{"a Control of aria-invalid", textField("x", "x", "", builtApart(thtml.Input{ARIA: thtml.ARIA{Invalid: thtml.True}})), "console.ConsoleField writes its Control's ARIA.Invalid itself: leave ARIA.Invalid out, and set what the part's own fields offer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := panicOf(tc.node); got != tc.want {
				t.Errorf("a Field with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
