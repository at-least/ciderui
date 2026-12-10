package attr_test

import (
	"fmt"
	"maps"
	"testing"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/newlix/thtml"
)

func TestDatasetLeavesThePagesMapAsItWas(t *testing.T) {
	page := thtml.Dataset{"job": "7"}
	attr.Dataset("site.Btn", page, "variant", "secondary")
	if want := (thtml.Dataset{"job": "7"}); !maps.Equal(page, want) {
		t.Errorf("the page's data-* after Dataset added the kit's variant = %v, want %v", page, want)
	}
}

func TestDatasetPanicsOnAnyPageNameTheKitWrites(t *testing.T) {
	for _, c := range []struct {
		page thtml.Dataset
		name string
	}{
		{thtml.Dataset{"variant": "x"}, "variant"},
		{thtml.Dataset{"size": ""}, "size"},
		{thtml.Dataset{"size": "", "variant": "x"}, "variant"},
	} {
		var got any
		func() {
			defer func() { got = recover() }()
			attr.Dataset("site.Btn", c.page, "variant", "", "size", "lg")
		}()
		if want := "site.Btn writes data-" + c.name + " itself: leave it out of Dataset"; fmt.Sprint(got) != want {
			t.Errorf("Dataset of the kit's variant and size over the page's %v panicked with %v, want %q", c.page, got, want)
		}
	}
}
