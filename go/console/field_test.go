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

func TestFieldKeepsThePagesOtherARIA(t *testing.T) {
	page := thtml.ARIA{Required: thtml.True}
	for _, tc := range []struct {
		name  string
		field thtml.Node
		want  string
	}{
		{"an input", console.ConsoleField[thtml.Input]{Label: "Invoice", Error: "Too short.", Control: thtml.Input{ID: "invoice", ARIA: page}}, `<input class="cui-console-field-input" id="invoice" aria-describedby="invoice-error" aria-invalid="true" aria-required="true">`},
		{"a textarea", console.ConsoleField[thtml.Textarea]{Label: "Note", Error: "Too short.", Control: thtml.Textarea{ID: "note", ARIA: page}}, `<textarea class="cui-console-field-input" id="note" aria-describedby="note-error" aria-invalid="true" aria-required="true">`},
		{"a select", console.ConsoleField[thtml.Select]{Label: "Level", Error: "Pick one.", Control: thtml.Select{ID: "level", ARIA: page}}, `<select class="cui-console-field-input" id="level" aria-describedby="level-error" aria-invalid="true" aria-required="true">`},
	} {
		if got := example.Render(tc.field); !strings.Contains(got, tc.want) {
			t.Errorf("a field with an Error whose %s carries the page's aria-required wrote\n got: %s\nwant it holding: %s", tc.name, got, tc.want)
		}
	}
}
