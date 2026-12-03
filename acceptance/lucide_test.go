package acceptance

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
)

func renderHTML(node g.Node) (string, error) {
	var b strings.Builder
	err := node.Render(&b)
	return b.String(), err
}

func renderPanic(node g.Node) (message string, panicked bool, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if text, ok := recovered.(string); ok {
				message = text
				panicked = true
			} else {
				panic(recovered)
			}
		}
	}()
	_, err = renderHTML(node)
	return "", false, err
}

func TestLucideIconRendersInlineSVGAndEscapesClass(t *testing.T) {
	plain, err := renderHTML(lucide.Check)
	if err != nil {
		t.Fatalf("lucide.Check.Render: %v", err)
	}
	wantPrefix := `<svg aria-hidden="true" width="1em" height="1em" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path `
	if !strings.HasPrefix(plain, wantPrefix) || !strings.HasSuffix(plain, "</svg>") {
		t.Errorf("lucide.Check = %q, want prefix %q and suffix </svg>", plain, wantPrefix)
	}

	classed, err := renderHTML(lucide.Check.Class(`inline "a&b"`))
	if err != nil {
		t.Fatalf("lucide.Check.Class.Render: %v", err)
	}
	wantClassPrefix := `<svg class="inline &#34;a&amp;b&#34;" aria-hidden="true" width="1em" height="1em"`
	if !strings.HasPrefix(classed, wantClassPrefix) {
		t.Errorf("lucide.Check.Class = %q, want prefix %q", classed, wantClassPrefix)
	}

	emptyIcon, err := renderHTML(lucide.Icon{})
	if err != nil {
		t.Fatalf("lucide.Icon{}.Render: %v", err)
	}
	if emptyIcon != "" {
		t.Errorf("lucide.Icon{} = %q, want empty string", emptyIcon)
	}

	emptyClassed, err := renderHTML((lucide.Icon{}).Class("cui-console-menu-icon"))
	if err != nil {
		t.Fatalf("lucide.Icon{}.Class.Render: %v", err)
	}
	if emptyClassed != "" {
		t.Errorf("lucide.Icon{}.Class = %q, want empty string", emptyClassed)
	}
}
