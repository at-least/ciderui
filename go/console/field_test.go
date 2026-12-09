package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func input(rest ...g.Node) func(g.Node) g.Node {
	return func(attrs g.Node) g.Node {
		return h.Input(attrs, g.Group(rest))
	}
}

func TestSelectRendersTheExample(t *testing.T) {
	field := console.ConsoleField{ID: "level", Label: "Level", Error: "", Control: func(attrs g.Node) g.Node {
		return console.ConsoleSelect{Children: h.Select(attrs, h.Name("level"),
			h.Option(g.Text("Any Level")),
			h.Option(g.Text("Fatal")),
			h.Option(g.Text("Error")),
		)}
	}}
	example.Check(t, field, "../../components/console/console-field/examples/select.html")
}

func TestFieldRendersTheFieldsExample(t *testing.T) {
	fields := h.Div(h.Class("grid max-w-80 gap-4"),
		console.ConsoleField{ID: "project", Label: "Project Name", Error: "", Control: input(h.Value("Shop"))},
		console.ConsoleField{ID: "search", Label: "Search", Error: "", Control: input(h.Placeholder("is:unresolved level:error"))},
		console.ConsoleField{ID: "url", Label: "Webhook URL", Error: "Enter a URL that starts with https://.", Control: input(h.Value("htp:/example"))},
		console.ConsoleField{ID: "dsn", Label: "DSN", Error: "", Control: input(h.Value("https://key@crashcart.test/1"), h.Disabled())},
		console.ConsoleField{ID: "note", Label: "Note", Error: "", Control: func(attrs g.Node) g.Node {
			return h.Textarea(attrs, h.Rows("3"), h.Placeholder("What did you decide?"))
		}},
	)
	example.Check(t, fields, "../../components/console/console-field/examples/fields.html")
}

func TestFieldPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleField)
		want   string
	}{
		{"no ID", func(f *console.ConsoleField) { f.ID = "" }, "console.ConsoleField needs an ID"},
		{"no Label", func(f *console.ConsoleField) { f.Label = "" }, "console.ConsoleField needs a Label"},
		{"no Control", func(f *console.ConsoleField) { f.Control = nil }, "console.ConsoleField needs a Control"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := console.ConsoleField{ID: "x", Label: "x", Error: "", Control: input()}
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Field with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
