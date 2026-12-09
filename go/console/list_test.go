package console_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func TestListRendersTheExamples(t *testing.T) {
	list := h.Div(h.Class("max-w-md"), console.ConsoleList{Rows: []console.ConsoleListRow{
		{Label: "Shop App", Detail: "8 open issues · crash-free 99.2%", Children: nil},
		{Label: "Orders API", Detail: "2 open issues", Children: nil},
		{Label: "nightly-backup", Detail: "Last run 4 hours ago", Children: nil},
	}})
	example.Check(t, list, "../../components/console/console-list/examples/list.html")

	content := h.Div(h.Class("max-w-md"), console.ConsoleList{Rows: []console.ConsoleListRow{
		{
			Label: "nightly-backup", Detail: "Last run 4 hours ago",
			Children: h.P(h.Class("mt-2"), h.Button(h.Class("cui-console-btn"), h.Type("button"), g.Text("Pause"))),
		},
	}})
	example.Check(t, content, "../../components/console/console-list/examples/content.html")
}

func TestListRowOfItsOwnContentRendersItOnceWithNoLabel(t *testing.T) {
	renders := 0
	children := g.NodeFunc(func(w io.Writer) error {
		renders++
		_, err := io.WriteString(w, "<p>Shop App</p>")
		return err
	})
	want := `<div class="cui-console-list"><div class="cui-console-list-row"><p>Shop App</p></div></div>`
	if got := example.Render(console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "", Detail: "", Children: children}}}); got != want {
		t.Errorf("a row of its own content wrote more than that content:\n got: %s\nwant: %s", got, want)
	}
	if renders != 1 {
		t.Errorf("a row rendered its Children %d times, want once", renders)
	}
}

func TestListPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleList)
		want   string
	}{
		{"no Rows", func(l *console.ConsoleList) { l.Rows = nil }, "console.ConsoleList needs Rows: a page with none shows a ConsoleEmpty"},
		{"Rows[1] with no Label and no Children", func(l *console.ConsoleList) { l.Rows[1].Label = "" }, "console.ConsoleList.Rows[1] needs a Label or Children"},
		{"Rows[1] with no Label and empty Children", func(l *console.ConsoleList) { l.Rows[1].Label, l.Rows[1].Children = "", g.Group{} }, "console.ConsoleList.Rows[1] needs a Label or Children"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "x", Detail: "", Children: nil}, {Label: "y", Detail: "", Children: nil}}}
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a List with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestListWritesNothingBeforeARowPanics(t *testing.T) {
	list := console.ConsoleList{Rows: []console.ConsoleListRow{
		{Label: "first", Detail: "", Children: nil},
		{Label: "", Detail: "", Children: nil},
	}}
	var buf bytes.Buffer
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		if err := list.Render(&buf); err != nil {
			t.Errorf("Render of a list whose second row is empty returned %v, want a panic", err)
		}
	}()
	if got, want := recovered, "console.ConsoleList.Rows[1] needs a Label or Children"; got != want {
		t.Errorf("a list whose second row is empty panicked with %v, want %q", got, want)
	}
	if got := buf.String(); got != "" {
		t.Errorf("a list whose second row is empty wrote %q before panicking, want nothing", got)
	}
}

func TestListReturnsARowsErrorAndWritesNothing(t *testing.T) {
	failure := errors.New("boom")
	list := console.ConsoleList{Rows: []console.ConsoleListRow{
		{Label: "first", Detail: "", Children: nil},
		{Label: "second", Detail: "", Children: g.NodeFunc(func(io.Writer) error { return failure })},
	}}
	var buf bytes.Buffer
	if err := list.Render(&buf); !errors.Is(err, failure) {
		t.Errorf("Render of a list whose second row cannot render returned %v, want %v", err, failure)
	}
	if got := buf.String(); got != "" {
		t.Errorf("a list whose second row cannot render wrote %q before returning the error, want nothing", got)
	}
}
