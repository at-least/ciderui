package pagespec

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// @invariant: Resolved writes each empty field's default: the widths, the browser, the settle, and each probe's
// hovered and typed waits
func TestResolvedWritesEachDefault(t *testing.T) {
	page := Page{Probes: []Probe{
		{Name: "hovered", Hover: ".a", Hovered: 900},
		{Name: "typed", Type: []string{"a"}},
		{Name: "read"},
	}}
	got := page.Resolved()
	if want := []int{1600, 1200, 900, 390}; !slices.Equal(got.Widths, want) {
		t.Errorf("Page{}.Resolved().Widths = %v, want %v", got.Widths, want)
	}
	if got.Browser != "chromium" {
		t.Errorf("Page{}.Resolved().Browser = %q, want %q", got.Browser, "chromium")
	}
	if got.Settle != 800 {
		t.Errorf("Page{}.Resolved().Settle = %d, want %d", got.Settle, 800)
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
			t.Fatalf("Page{}.Resolved(): no probe %q", want.name)
		}
		if got.Probes[i].Hovered != want.hovered || got.Probes[i].Typed != want.typed {
			t.Errorf("Page{}.Resolved(): probe %q Hovered, Typed = %d, %d, want %d, %d", want.name, got.Probes[i].Hovered, got.Probes[i].Typed, want.hovered, want.typed)
		}
	}
}

// @invariant: what the page sets stays as it set it
func TestResolvedKeepsWhatThePageSets(t *testing.T) {
	page := Page{Widths: []int{834, 390}, Browser: "safari", Settle: 3500, Probes: []Probe{{Name: "p", Hovered: 100, Typed: 200}}}
	got := page.Resolved()
	if !slices.Equal(got.Widths, []int{834, 390}) || got.Browser != "safari" || got.Settle != 3500 {
		t.Errorf("Page{Widths: [834 390], Browser: safari, Settle: 3500}.Resolved() = %v, %q, %d, want the same", got.Widths, got.Browser, got.Settle)
	}
	if len(got.Probes) != 1 || got.Probes[0].Hovered != 100 || got.Probes[0].Typed != 200 {
		t.Errorf("the page's probe's waits = %+v, want Hovered 100 and Typed 200", got.Probes)
	}
}

// @invariant: Resolved writes none of the page's slices: the page's probes are as they were
func TestResolvedWritesNoneOfThePagesProbes(t *testing.T) {
	probes := []Probe{{Name: "read"}, {Name: "typed", Hovered: 10}}
	Page{Probes: probes}.Resolved()
	if probes[0].Hovered != 0 || probes[0].Typed != 0 || probes[1].Hovered != 10 || probes[1].Typed != 0 {
		t.Errorf("after Resolved the page's probes are %+v, want their waits still 0, 0, 10, 0", probes)
	}
}

// @invariant: the default widths are the page's own: writing into one page's does not reach the next
func TestResolvedGivesEachPageItsOwnDefaultWidths(t *testing.T) {
	first := (Page{}).Resolved()
	first.Widths[0] = 1
	second := (Page{}).Resolved()
	if want := []int{1600, 1200, 900, 390}; !slices.Equal(second.Widths, want) {
		t.Errorf("a second Page{}.Resolved().Widths = %v after the first was written, want %v", second.Widths, want)
	}
}

// @invariant: a Set of no kind is refused: the page would not know what to set
func TestSetWithNoKindIsRefused(t *testing.T) {
	if _, err := json.Marshal(Set{}); err == nil || !strings.Contains(err.Error(), `pagespec: unknown Set kind ""`) {
		t.Errorf("json.Marshal(Set{}) error = %v, want one naming the kind \"\"", err)
	}
}

// @invariant: the JSON the page reads names each field by its Go name in lower case, and leaves an empty one
// out but the page's URL and its probes; a Point stays in Go
func TestSpecJSONNamesEachFieldByItsGoName(t *testing.T) {
	for _, typ := range []reflect.Type{reflect.TypeOf(Page{}), reflect.TypeOf(Probe{})} {
		for i := range typ.NumField() {
			field := typ.Field(i)
			name, omitempty, _ := strings.Cut(field.Tag.Get("json"), ",")
			if name == "-" {
				continue
			}
			want := strings.ToLower(field.Name[:1]) + field.Name[1:]
			if field.Name == "URL" {
				want = "url"
			}
			if name != want {
				t.Errorf("%s.%s's JSON name = %q, want %q", typ.Name(), field.Name, name, want)
			}
			wantOmitted := "omitempty"
			if typ.Name() == "Page" && (field.Name == "URL" || field.Name == "Probes") || typ.Name() == "Probe" && field.Name == "Name" {
				wantOmitted = ""
			}
			if omitempty != wantOmitted {
				t.Errorf("%s.%s's JSON omitempty = %q, want %q", typ.Name(), field.Name, omitempty, wantOmitted)
			}
		}
	}
}

// @invariant: At is the same point at every width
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
}
