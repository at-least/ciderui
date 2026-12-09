package attr_test

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/newlix/thtml"
)

func TestClassesWithNoPageClassIsTheKitsAlone(t *testing.T) {
	if got, want := attr.Classes(nil, "cui-btn"), []thtml.Class{"cui-btn"}; !slices.Equal(got, want) {
		t.Errorf(`Classes(nil, "cui-btn") = %q, want %q`, got, want)
	}
}

func TestClassesWritesThePagesClassAfterTheKits(t *testing.T) {
	page := []thtml.Class{"theme-dark", "w-full"}
	got := attr.Classes(page, "cui-btn", "cui-btn-full-width")
	if want := []thtml.Class{"cui-btn", "cui-btn-full-width", "theme-dark", "w-full"}; !slices.Equal(got, want) {
		t.Errorf("Classes = %q, want %q", got, want)
	}
	if want := []thtml.Class{"theme-dark", "w-full"}; !slices.Equal(page, want) {
		t.Errorf("Classes changed the page's slice to %q", page)
	}
}

func TestDataLeavesOutAnEmptyValue(t *testing.T) {
	if got := attr.Data("variant", "", "size", ""); got != nil {
		t.Errorf(`Data of two empty values = %v, want nil`, got)
	}
	if got, want := attr.Data("variant", "", "size", "lg"), (thtml.Dataset{"size": "lg"}); !maps.Equal(got, want) {
		t.Errorf(`Data("variant", "", "size", "lg") = %v, want %v`, got, want)
	}
}

func TestDatasetKeepsThePagesNamesBesideTheKitsSetOnes(t *testing.T) {
	page := thtml.Dataset{"job": "7"}
	got := attr.Dataset("site.Btn", page, "variant", "secondary", "size", "")
	if want := (thtml.Dataset{"job": "7", "variant": "secondary"}); !maps.Equal(got, want) {
		t.Errorf("Dataset = %v, want %v", got, want)
	}
	if want := (thtml.Dataset{"job": "7"}); !maps.Equal(page, want) {
		t.Errorf("Dataset changed the page's map to %v", page)
	}
	if got := attr.Dataset("site.Btn", nil, "size", ""); got != nil {
		t.Errorf("Dataset of no page names and no kit value = %v, want nil", got)
	}
}

func TestDatasetPanicsOnAPagesNameTheKitWrites(t *testing.T) {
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
			t.Errorf("Dataset with the page's %v panicked with %v, want %q", c.page, got, want)
		}
	}
}
