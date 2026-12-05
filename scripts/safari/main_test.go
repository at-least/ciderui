package main

import (
	"slices"
	"testing"
)

// @invariant: the round's command names the packages given, or every part with none, each run once with the
// browser tag, one package at a time and -v (a passed package's printed counts are dropped without it)
func TestRoundCommand(t *testing.T) {
	cases := []struct {
		name     string
		packages []string
		want     []string
	}{
		{name: "every part by default", packages: nil, want: []string{"go", "test", "-count=1", "-tags", "browser", "-p", "1", "-v", "./components/..."}},
		{name: "one part", packages: []string{"./components/site/btn"}, want: []string{"go", "test", "-count=1", "-tags", "browser", "-p", "1", "-v", "./components/site/btn"}},
		{name: "two parts", packages: []string{"./components/site/btn", "./components/console/console-switch"}, want: []string{"go", "test", "-count=1", "-tags", "browser", "-p", "1", "-v", "./components/site/btn", "./components/console/console-switch"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := round(tc.packages); !slices.Equal(got, tc.want) {
				t.Errorf("round(%q) = %q, want %q", tc.packages, got, tc.want)
			}
		})
	}
}
