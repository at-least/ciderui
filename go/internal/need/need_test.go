package need_test

import (
	"testing"

	"github.com/at-least/ciderui/go/internal/need"
)

func TestFieldPanicsOnAnEmptyValueNamingThePathAndWhatItNeeds(t *testing.T) {
	var got any
	func() {
		defer func() { got = recover() }()
		need.Field("site.GlobalNav", "an AriaLabel", "")
	}()
	const want = "site.GlobalNav needs an AriaLabel"
	if got != want {
		t.Errorf(`Field("site.GlobalNav", "an AriaLabel", "") panicked with %v, want %q`, got, want)
	}
}

func TestFieldWithAValueDoesNotPanic(t *testing.T) {
	var got any
	func() {
		defer func() { got = recover() }()
		need.Field("site.GlobalNav", "an AriaLabel", "Main")
	}()
	if got != nil {
		t.Errorf(`Field("site.GlobalNav", "an AriaLabel", "Main") panicked with %v, want no panic`, got)
	}
}

func TestSomePanicsOnNoValuesNamingThePathAndWhatItNeeds(t *testing.T) {
	var got any
	func() {
		defer func() { got = recover() }()
		need.Some("site.OptionGroup", "Options", []int(nil))
	}()
	const want = "site.OptionGroup needs Options"
	if got != want {
		t.Errorf(`Some("site.OptionGroup", "Options", nil) panicked with %v, want %q`, got, want)
	}
}

func TestSomeWithAValueDoesNotPanic(t *testing.T) {
	var got any
	func() {
		defer func() { got = recover() }()
		need.Some("site.OptionGroup", "Options", []string{"One"})
	}()
	if got != nil {
		t.Errorf(`Some("site.OptionGroup", "Options", one value) panicked with %v, want no panic`, got)
	}
}

func TestAtNumbersTheItemFromZero(t *testing.T) {
	if got, want := need.At("console.ConsoleTable.Rows", 0), "console.ConsoleTable.Rows[0]"; got != want {
		t.Errorf(`At("console.ConsoleTable.Rows", 0) = %q, want %q`, got, want)
	}
	if got, want := need.At("console.ConsoleTable.Rows", 2), "console.ConsoleTable.Rows[2]"; got != want {
		t.Errorf(`At("console.ConsoleTable.Rows", 2) = %q, want %q`, got, want)
	}
}

func TestUnsetPanicsInTheAnalyzersWordsOnAFieldTheCallerSet(t *testing.T) {
	var got any
	func() {
		defer func() { got = recover() }()
		need.Unset("site.Btn", "Element", "Children", []string{"x"})
	}()
	const want = "site.Btn writes its Element's Children itself: leave Children out, and set what the part's own fields offer"
	if got != want {
		t.Errorf("Unset of a set field panicked with %v, want %q", got, want)
	}
}

func TestUnsetOfAZeroValueDoesNotPanic(t *testing.T) {
	var got any
	func() {
		defer func() { got = recover() }()
		need.Unset("site.Btn", "Element", "Children", []string(nil))
		need.Unset("site.Field", "Input", "Type", "")
		need.Unset("site.Field", "Input", "ARIA", struct{ Label string }{Label: ""})
	}()
	if got != nil {
		t.Errorf("Unset of zero values panicked with %v, want no panic", got)
	}
}
