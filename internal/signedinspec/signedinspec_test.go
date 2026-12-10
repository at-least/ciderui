package signedinspec

import (
	"encoding/json"
	"testing"
)

func TestRefusedNamesEachSpecThatReadsBothProbesAndTokensOrNeither(t *testing.T) {
	probes := []Probe{{Name: "title", Select: "h1"}}
	tokens := &Tokens{Prefixes: []string{"--tb-"}}
	specs := map[string]Spec{
		"z-both":        {Width: 1920, Probes: probes, Tokens: tokens},
		"a-both":        {Width: 1920, Probes: probes, Tokens: tokens},
		"tokens":        {Width: 1920, Tokens: tokens},
		"probes":        {Width: 1920, Probes: probes},
		"neither":       {Width: 1920},
		"no-probe-read": {Width: 1920, Probes: []Probe{}},
	}
	err := Refused(specs)
	if err == nil {
		t.Fatal("Refused(specs with two reading both and two neither) = nil, want an error")
	}
	want := "a-both: a spec reads probes or tokens, not both\n" +
		"neither: a spec reads probes or tokens, not neither\n" +
		"no-probe-read: a spec reads probes or tokens, not neither\n" +
		"z-both: a spec reads probes or tokens, not both"
	if got := err.Error(); got != want {
		t.Errorf("Refused(specs with two reading both and two neither) = %q, want %q", got, want)
	}
	if err := Refused(map[string]Spec{"tokens": specs["tokens"], "probes": specs["probes"]}); err != nil {
		t.Errorf("Refused(specs reading one each) = %v, want nil", err)
	}
	if err := Refused(nil); err != nil {
		t.Errorf("Refused(nil) = %v, want nil", err)
	}
}

func TestProbeWritesEachFieldUnderItsJSONNameAndTheUnsetOnesNot(t *testing.T) {
	got, err := json.Marshal(Probe{Name: "title", Shadow: "mdc", Select: "h1", Text: "Hi", Nth: 2, Up: 1, Unseen: true, Pseudo: "::before", Props: []string{"color"}, Box: true})
	if err != nil {
		t.Fatalf("json.Marshal(Probe with every field set) = %v, want no error", err)
	}
	want := `{"name":"title","shadow":"mdc","select":"h1","text":"Hi","nth":2,"up":1,"unseen":true,"pseudo":"::before","props":["color"],"box":true}`
	if string(got) != want {
		t.Errorf("json.Marshal(Probe with every field set) = %s, want %s", got, want)
	}
	got, err = json.Marshal(Probe{Name: "title", Select: "h1", Props: []string{}})
	if err != nil {
		t.Fatalf("json.Marshal(Probe with name, select and props) = %v, want no error", err)
	}
	want = `{"name":"title","select":"h1","props":[]}`
	if string(got) != want {
		t.Errorf("json.Marshal(Probe with name, select and props) = %s, want %s", got, want)
	}
}

func TestTokensWritesItsPrefixesAndExcludeUnderTheirJSONNames(t *testing.T) {
	got, err := json.Marshal(Tokens{Prefixes: []string{"--tb-"}, Exclude: []string{"^--x"}})
	if err != nil {
		t.Fatalf("json.Marshal(Tokens) = %v, want no error", err)
	}
	want := `{"prefixes":["--tb-"],"exclude":["^--x"]}`
	if string(got) != want {
		t.Errorf("json.Marshal(Tokens) = %s, want %s", got, want)
	}
}

func TestRefusedNamesEachSpecThatNamesNoWidth(t *testing.T) {
	probes := []Probe{{Name: "title", Select: "h1"}}
	err := Refused(map[string]Spec{"wide": {Width: 1920, Probes: probes}, "unsized": {Probes: probes}})
	want := "unsized: a spec names the width of the window it reads in (Width: 1920 a desktop's)"
	if err == nil || err.Error() != want {
		t.Errorf("Refused(a spec of no width) = %v, want %q", err, want)
	}
}
