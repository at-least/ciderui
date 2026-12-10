package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
)

func TestConsolePageRefusesNoLang(t *testing.T) {
	page := console.ConsolePage{Lang: "", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: console.ConsoleContent{Sidebar: nil, Back: nil, Title: "Jobs", Detail: "", Children: nil}, Overlays: nil}
	if got, want := panicOf(page), "console.ConsolePage needs a Lang"; got != want {
		t.Errorf("a ConsolePage of no Lang: Render panicked with %q, want %q", got, want)
	}
}
