package signedinspec

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// the wait after the page's text appears is the spec's own, and 3000 ms where it names none
func TestWaitMsIsTheSpecsWaitOr3000(t *testing.T) {
	cases := []struct {
		name string
		wait int
		want int
	}{
		{name: "no wait named", wait: 0, want: 3000},
		{name: "a wait named", wait: 5000, want: 5000},
	}
	for _, tc := range cases {
		if got := (Spec{Wait: tc.wait}).WaitMs(); got != tc.want {
			t.Errorf("Spec{Wait: %d}.WaitMs() = %d, want %d", tc.wait, got, tc.want)
		}
	}
}

// a spec that reads both probes and tokens is refused by name, in order, and one that reads
// probes alone, tokens alone, or neither is not
func TestRefusedNamesEachSpecThatReadsProbesAndTokens(t *testing.T) {
	probes := []Probe{{Name: "title", Select: "h1"}}
	tokens := &Tokens{Prefixes: []string{"--tb-"}}
	specs := map[string]Spec{
		"z-both":  {Probes: probes, Tokens: tokens},
		"a-both":  {Probes: probes, Tokens: tokens},
		"tokens":  {Tokens: tokens},
		"probes":  {Probes: probes},
		"neither": {},
	}
	err := Refused(specs)
	if err == nil {
		t.Fatal("Refused(specs with two reading both) = nil, want an error")
	}
	want := "a-both: a spec reads probes or tokens, not both\nz-both: a spec reads probes or tokens, not both"
	if got := err.Error(); got != want {
		t.Errorf("Refused(specs with two reading both) = %q, want %q", got, want)
	}
	if err := Refused(map[string]Spec{"tokens": specs["tokens"], "probes": specs["probes"], "neither": specs["neither"]}); err != nil {
		t.Errorf("Refused(specs reading one or none) = %v, want nil", err)
	}
	if err := Refused(nil); err != nil {
		t.Errorf("Refused(nil) = %v, want nil", err)
	}
}

// the page's reader takes a probe as JSON: every field under its tag, named as the Go name is in
// lower camel case and written in the field's order
func TestProbesJSONTagsNameEachFieldInOrder(t *testing.T) {
	typ := reflect.TypeOf(Probe{})
	want := []string{"name", "shadow", "select", "text", "nth", "up", "unseen", "pseudo", "props", "box"}
	got := make([]string, typ.NumField())
	for i := range typ.NumField() {
		name, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
		got[i] = name
	}
	if !slices.Equal(got, want) {
		t.Errorf("Probe's JSON names in field order = %q, want %q", got, want)
	}
	tokens := reflect.TypeOf(Tokens{})
	for i, want := range []string{"prefixes", "exclude"} {
		if got, _, _ := strings.Cut(tokens.Field(i).Tag.Get("json"), ","); got != want {
			t.Errorf("Tokens's field %d JSON name = %q, want %q", i, got, want)
		}
	}
}
