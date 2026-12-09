package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func dlItem(term, details string) console.ConsoleDlItem {
	return console.ConsoleDlItem{Term: term, Details: []thtml.Flow{thtml.Text(details)}}
}

func TestDlRendersTheExample(t *testing.T) {
	dl := console.ConsoleDl{Items: []console.ConsoleDlItem{
		dlItem("Release", "2.4.1"),
		dlItem("Environment", "production"),
		dlItem("Device", "iPhone 16 Pro"),
		dlItem("Event ID", "9f3c2a1e6b7d4c8fa0e5d1b2c3a49f87"),
	}}
	example.Check(t, dl, "../../components/console/console-dl/examples/dl.html")
}

func TestDlPanics(t *testing.T) {
	for _, tc := range []struct {
		name string
		dl   console.ConsoleDl
		want string
	}{
		{"no Items", console.ConsoleDl{Items: nil}, "console.ConsoleDl needs Items"},
		{"Items[1] with no Term", console.ConsoleDl{Items: []console.ConsoleDlItem{dlItem("a", "b"), dlItem("", "c")}}, "console.ConsoleDl.Items[1] needs a Term"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := panicOf(tc.dl); got != tc.want {
				t.Errorf("a Dl with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
