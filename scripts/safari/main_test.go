package main

import (
	"slices"
	"testing"
)

// @invariant: one package at a time, the packages named or else the whole of components, the browser tag
// (the cases are tagged) and -v (a passed package's printed counts are dropped without it)
func TestRoundCommand(t *testing.T) {
	cases := []struct {
		name     string
		packages []string
		want     []string
	}{
		{name: "everyPartByDefault", packages: nil, want: []string{"./components/..."}},
		{name: "onePart", packages: []string{"./components/site/btn"}, want: []string{"./components/site/btn"}},
		{name: "twoParts", packages: []string{"./components/site/btn", "./components/console/console-switch"}, want: []string{"./components/site/btn", "./components/console/console-switch"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := append(slices.Clone(roundFlags), tc.want...)
			want = append([]string{"go"}, want...)
			if got := round(tc.packages); !slices.Equal(got, want) {
				t.Errorf("round(%q) = %q, want %q", tc.packages, got, want)
			}
		})
	}
}
