package acceptance

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

func renderHTML(node thtml.Node) (string, error) {
	var b strings.Builder
	err := node.Render(&b)
	return b.String(), err
}

func renderPanic(node thtml.Node) (message string, panicked bool, err error) {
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
	wantPlain := `<svg viewBox="0 0 24 24" width="1em" height="1em" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5"></path></svg>`
	if plain != wantPlain {
		t.Errorf("lucide.Check = %q, want %q", plain, wantPlain)
	}

	icon := lucide.Check
	icon.Class = []thtml.Class{"inline", `"a&b"`}
	classed, err := renderHTML(icon)
	if err != nil {
		t.Fatalf("lucide.Check with a Class: %v", err)
	}
	wantClass := ` class="inline &#34;a&amp;b&#34;" `
	if !strings.Contains(classed, wantClass) {
		t.Errorf("lucide.Check with a Class = %q, want it to hold %q", classed, wantClass)
	}
	if lucide.Check.Class != nil {
		t.Errorf("setting a copy's Class changed lucide.Check's to %q", lucide.Check.Class)
	}
}
