package attr_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/attr"
)

func TestClassWithNoPageClassWritesTheBlocksClassAlone(t *testing.T) {
	var out strings.Builder
	if err := attr.Class("cui-btn", "").Render(&out); err != nil {
		t.Fatal(err)
	}
	const want = ` class="cui-btn"`
	if got := out.String(); got != want {
		t.Errorf(`Class("cui-btn", "") wrote %q, want %q`, got, want)
	}
}

func TestClassWithAPageClassWritesItAfterTheBlocks(t *testing.T) {
	var out strings.Builder
	if err := attr.Class("cui-btn", "theme-dark").Render(&out); err != nil {
		t.Fatal(err)
	}
	const want = ` class="cui-btn theme-dark"`
	if got := out.String(); got != want {
		t.Errorf(`Class("cui-btn", "theme-dark") wrote %q, want %q`, got, want)
	}
}

func TestOptionalWithAnEmptyValueGivesNoNode(t *testing.T) {
	if got := attr.Optional("value", ""); got != nil {
		t.Errorf(`Optional("value", "") gave %v, want no node`, got)
	}
}

func TestOptionalWithAValueWritesItUnderItsName(t *testing.T) {
	var out strings.Builder
	if err := attr.Optional("autocomplete", "email").Render(&out); err != nil {
		t.Fatal(err)
	}
	const want = ` autocomplete="email"`
	if got := out.String(); got != want {
		t.Errorf(`Optional("autocomplete", "email") wrote %q, want %q`, got, want)
	}
}
