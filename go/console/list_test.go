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

func TestListItemRendersTheExamples(t *testing.T) {
	list := h.Div(h.Class("max-w-md"), console.ConsoleList{Rows: []console.ConsoleListRow{
		{Label: "Shop App", Detail: "8 open issues · crash-free 99.2%", Children: nil},
		{Label: "Orders API", Detail: "2 open issues", Children: nil},
		{Label: "nightly-backup", Detail: "Last run 4 hours ago", Children: nil},
	}})
	example.Check(t, list, "console/console-list/examples/list.html", "")
	content := h.Div(h.Class("max-w-md"), console.ConsoleList{Rows: []console.ConsoleListRow{
		{
			Label: "nightly-backup", Detail: "Last run 4 hours ago",
			Children: h.P(h.Class("mt-2"), h.Button(h.Class("cui-console-btn"), h.Type("button"), g.Text("Pause"))),
		},
	}})
	example.Check(t, content, "console/console-list/examples/content.html", "")
}

func TestListItemARowOfItsOwnContentNeedsNoLabel(t *testing.T) {
	got := example.Render(console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "", Detail: "", Children: h.P(g.Text("Shop App"))}}})
	if want := `<div class="cui-console-list"><div class="cui-console-list-row"><p>Shop App</p></div></div>`; got != want {
		t.Errorf("a row of its own content wrote more than that content:\n got: %s\nwant: %s", got, want)
	}
}

func TestListRowRendersItsChildrenOnce(t *testing.T) {
	renders := 0
	children := g.NodeFunc(func(w io.Writer) error {
		renders++
		_, err := io.WriteString(w, "<p>Shop App</p>")
		return err
	})
	example.Render(console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "", Detail: "", Children: children}}})
	if renders != 1 {
		t.Errorf("a row rendered its Children %d times, want once", renders)
	}
}

func TestListPanics(t *testing.T) {
	example.Panics(t, func() console.ConsoleList {
		return console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "x", Detail: "", Children: nil}, {Label: "y", Detail: "", Children: nil}}}
	}, []example.Break[console.ConsoleList]{
		{Want: "console.ConsoleList needs Rows: a page with none shows a ConsoleEmpty", Change: func(p *console.ConsoleList) { p.Rows = nil }},
		{Want: "console.ConsoleList.Rows[1] needs a Label or Children", Change: func(p *console.ConsoleList) { p.Rows[1].Label = "" }},
		{Want: "console.ConsoleList.Rows[1] needs a Label or Children", Change: func(p *console.ConsoleList) { p.Rows[1].Label, p.Rows[1].Children = "", g.Group{} }},
	})
}

func TestListWritesNothingWhenRowIsInvalid(t *testing.T) {
	t.Run("empty row", func(t *testing.T) {
		list := console.ConsoleList{Rows: []console.ConsoleListRow{
			{Label: "first", Detail: "", Children: nil},
			{Label: "", Detail: "", Children: nil},
		}}
		var buf bytes.Buffer
		var recovered any
		func() {
			defer func() { recovered = recover() }()
			if err := list.Render(&buf); err != nil {
				t.Errorf("Render error = %v, want panic", err)
			}
		}()
		if got, want := recovered, "console.ConsoleList.Rows[1] needs a Label or Children"; got != want {
			t.Errorf("panic = %v, want %q", got, want)
		}
		if got := buf.String(); got != "" {
			t.Errorf("wrote %q before panicking, want empty", got)
		}
	})

	t.Run("child render error", func(t *testing.T) {
		failure := errors.New("boom")
		list := console.ConsoleList{Rows: []console.ConsoleListRow{
			{Label: "first", Detail: "", Children: nil},
			{Label: "second", Detail: "", Children: g.NodeFunc(func(io.Writer) error { return failure })},
		}}
		var buf bytes.Buffer
		err := list.Render(&buf)
		if !errors.Is(err, failure) {
			t.Errorf("Render error = %v, want %v", err, failure)
		}
		if got := buf.String(); got != "" {
			t.Errorf("wrote %q before returning error, want empty", got)
		}
	})
}
