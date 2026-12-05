package pagespec

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestPageResolved(t *testing.T) {
	probes := []Probe{
		{Name: "hovered", Hover: ".a", Hovered: 900},
		{Name: "typed", Type: []string{"a"}},
		{Name: "read"},
	}
	page := Page{Probes: probes}
	before := slices.Clone(probes)

	got := page.Resolved()

	if want := []int{1600, 1200, 900, 390}; !slices.Equal(got.Widths, want) {
		t.Errorf("Resolved().Widths = %v, want %v", got.Widths, want)
	}
	if got.Browser != "chromium" {
		t.Errorf("Resolved().Browser = %q, want %q", got.Browser, "chromium")
	}
	if got.Settle != 800 {
		t.Errorf("Resolved().Settle = %d, want %d", got.Settle, 800)
	}
	for _, want := range []struct {
		name           string
		hovered, typed int
	}{
		{name: "hovered", hovered: 900, typed: 2500},
		{name: "typed", hovered: 1500, typed: 2500},
		{name: "read", hovered: 1500, typed: 2500},
	} {
		i := slices.IndexFunc(got.Probes, func(p Probe) bool { return p.Name == want.name })
		if i < 0 {
			t.Fatalf("Resolved(): no probe %q", want.name)
		}
		if got.Probes[i].Hovered != want.hovered || got.Probes[i].Typed != want.typed {
			t.Errorf("Resolved(): probe %q Hovered, Typed = %d, %d, want %d, %d", want.name, got.Probes[i].Hovered, got.Probes[i].Typed, want.hovered, want.typed)
		}
	}
	for i, probe := range probes {
		if probe.Hovered != before[i].Hovered || probe.Typed != before[i].Typed {
			t.Errorf("Resolved() wrote the page's probe %q: Hovered, Typed = %d, %d, want %d, %d", probe.Name, probe.Hovered, probe.Typed, before[i].Hovered, before[i].Typed)
		}
	}

	set := Page{Widths: []int{834, 390}, Browser: "safari", Settle: 3500, Probes: []Probe{{Name: "p"}}}
	got = set.Resolved()
	if !slices.Equal(got.Widths, []int{834, 390}) || got.Browser != "safari" || got.Settle != 3500 {
		t.Errorf("Page{Widths: [834 390], Browser: safari, Settle: 3500}.Resolved() = %v, %q, %d, want the same", got.Widths, got.Browser, got.Settle)
	}
}

func TestAt(t *testing.T) {
	point := At(120.5, 44)
	want := [2]float64{120.5, 44}
	for _, width := range []int{390, 900, 1600} {
		got := point(width)
		if got != want {
			t.Errorf("At(120.5, 44)(%d) = %v, want %v", width, got, want)
		}
	}
}

func TestSetMarshalJSON(t *testing.T) {
	cases := []struct {
		name string
		set  Set
		want string
	}{
		{
			name: "attr",
			set:  Attr(".btn", "tabindex", "0"),
			want: `{"kind":"attr","selector":".btn","name":"tabindex","value":"0"}`,
		},
		{
			name: "attr with empty value",
			set:  Attr(".box", "hidden", ""),
			want: `{"kind":"attr","selector":".box","name":"hidden","value":""}`,
		},
		{
			name: "attr named value stays attr",
			set:  Attr("input", "value", "literal"),
			want: `{"kind":"attr","selector":"input","name":"value","value":"literal"}`,
		},
		{
			name: "noAttr",
			set:  NoAttr(".btn", "disabled"),
			want: `{"kind":"noAttr","selector":".btn","name":"disabled"}`,
		},
		{
			name: "setValue",
			set:  SetValue("input", "iPhone"),
			want: `{"kind":"value","selector":"input","value":"iPhone"}`,
		},
		{
			name: "setValue empty",
			set:  SetValue("input", ""),
			want: `{"kind":"value","selector":"input","value":""}`,
		},
		{
			name: "addClass",
			set:  AddClass(".icon", "active"),
			want: `{"kind":"addClass","selector":".icon","value":"active"}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.set)
			if err != nil {
				t.Fatalf("json.Marshal(%+v) error = %v", tc.set, err)
			}
			got := string(raw)
			if got != tc.want {
				t.Errorf("json.Marshal(%+v) = %s, want %s", tc.set, got, tc.want)
			}
		})
	}

	t.Run("zero value fails closed", func(t *testing.T) {
		var zero Set
		if _, err := json.Marshal(zero); err == nil {
			t.Errorf("json.Marshal(Set{}) error = nil, want non-nil")
		}
	})
}
