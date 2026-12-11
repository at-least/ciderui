package ciderui

import (
	"slices"
	"strings"
	"testing"
)

func TestReadSelectorNamesTheKitsClassesAlone(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		selector string
		want     []string
	}{
		{".cui-a .cui-b", []string{"cui-a", "cui-b"}},
		{".cuix", nil},
		{".cui-a_b", nil},
		{`.cui-a\:hover`, nil},
	} {
		if got, _, err := readSelector(row.selector); err != nil || !slices.Equal(got, row.want) {
			t.Errorf("readSelector(%s) names %q (%v), want %q: a kit class is cui- and a name of letters, digits and dashes", row.selector, got, err, row.want)
		}
	}
}

func TestClipQuotesUpTo120BytesWhole(t *testing.T) {
	t.Parallel()

	whole := strings.Repeat("x", 120)
	if got := clip(whole); got != whole {
		t.Errorf("clip of 120 bytes = %q, want them whole", got)
	}
	if got, want := clip(whole+"y"), whole+"…"; got != want {
		t.Errorf("clip of 121 bytes = %q, want the first 120 and …", got)
	}
}
