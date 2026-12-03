package pagespec

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestPageReadWidths(t *testing.T) {
	t.Run("default when empty", func(t *testing.T) {
		var page Page
		got := page.ReadWidths()
		want := []int{1600, 1200, 900, 390}
		if !slices.Equal(got, want) {
			t.Errorf("ReadWidths() = %v, want %v", got, want)
		}

		got[0] = 9999
		again := page.ReadWidths()
		if !slices.Equal(again, want) {
			t.Errorf("ReadWidths() after caller mutation = %v, want %v", again, want)
		}
	})

	t.Run("explicit widths preserved", func(t *testing.T) {
		page := Page{Widths: []int{834, 390}}
		got := page.ReadWidths()
		want := []int{834, 390}
		if !slices.Equal(got, want) {
			t.Errorf("ReadWidths() = %v, want %v", got, want)
		}
	})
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
