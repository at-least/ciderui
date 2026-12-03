package main

import (
	"slices"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
)

func passingSchemeResult() ojson.Object {
	light := ojson.Array{ojson.String("rgb(29, 29, 31)"), ojson.String("rgb(255, 255, 255)")}
	dark := ojson.Array{ojson.String("rgb(245, 245, 247)"), ojson.String("rgb(0, 0, 0)")}
	return ojson.Object{
		{
			Key: "got",
			Value: ojson.Object{
				{Key: "page", Value: light},
				{Key: "dark", Value: dark},
				{Key: "in-dark", Value: dark},
				{Key: "back", Value: light},
			},
		},
	}
}

func TestClaimsOfPass(t *testing.T) {
	got := claimsOf(passingSchemeResult())
	light := []string{"rgb(29, 29, 31)", "rgb(255, 255, 255)"}
	dark := []string{"rgb(245, 245, 247)", "rgb(0, 0, 0)"}
	want := []claim{
		{id: "page", have: light, want: light, ok: true},
		{id: "dark", have: dark, want: dark, ok: true},
		{id: "in-dark", have: dark, want: dark, ok: true},
		{id: "back", have: light, want: light, ok: true},
	}
	if len(got) != len(want) {
		t.Fatalf("len(claimsOf(pass)) = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].id != want[i].id || got[i].ok != want[i].ok || !slices.Equal(got[i].have, want[i].have) || !slices.Equal(got[i].want, want[i].want) {
			t.Errorf("claimsOf(pass)[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestClaimsOfFailures(t *testing.T) {
	light := ojson.Array{ojson.String("rgb(29, 29, 31)"), ojson.String("rgb(255, 255, 255)")}
	dark := ojson.Array{ojson.String("rgb(245, 245, 247)"), ojson.String("rgb(0, 0, 0)")}
	cases := []struct {
		name     string
		result   ojson.Object
		wantOK   []bool
		wantHave map[int][]string
	}{
		{
			name:     "missing got object fails all claims",
			result:   ojson.Object{},
			wantOK:   []bool{false, false, false, false},
			wantHave: nil,
		},
		{
			name:     "non-object got fails all claims",
			result:   ojson.Object{{Key: "got", Value: ojson.String("bad")}},
			wantOK:   []bool{false, false, false, false},
			wantHave: nil,
		},
		{
			name: "dark section stuck on light fails dark only",
			result: ojson.Object{{
				Key: "got",
				Value: ojson.Object{
					{Key: "page", Value: light},
					{Key: "dark", Value: light},
					{Key: "in-dark", Value: dark},
					{Key: "back", Value: light},
				},
			}},
			wantOK: []bool{true, false, true, true},
			wantHave: map[int][]string{
				1: {"rgb(29, 29, 31)", "rgb(255, 255, 255)"},
			},
		},
		{
			name: "nested back section stuck on dark fails back only",
			result: ojson.Object{{
				Key: "got",
				Value: ojson.Object{
					{Key: "page", Value: light},
					{Key: "dark", Value: dark},
					{Key: "in-dark", Value: dark},
					{Key: "back", Value: dark},
				},
			}},
			wantOK:   []bool{true, true, true, false},
			wantHave: nil,
		},
		{
			name: "non-string array item fails that claim with empty string",
			result: ojson.Object{{
				Key: "got",
				Value: ojson.Object{
					{Key: "page", Value: ojson.Array{ojson.String("rgb(29, 29, 31)"), ojson.Null{}}},
					{Key: "dark", Value: dark},
					{Key: "in-dark", Value: dark},
					{Key: "back", Value: light},
				},
			}},
			wantOK: []bool{false, true, true, true},
			wantHave: map[int][]string{
				0: {"rgb(29, 29, 31)", ""},
			},
		},
		{
			name: "non-array entry fails that claim with nil have",
			result: ojson.Object{{
				Key: "got",
				Value: ojson.Object{
					{Key: "page", Value: light},
					{Key: "dark", Value: dark},
					{Key: "in-dark", Value: ojson.String("rgb(0, 0, 0)")},
					{Key: "back", Value: light},
				},
			}},
			wantOK: []bool{true, true, false, true},
			wantHave: map[int][]string{
				2: nil,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := claimsOf(tc.result)
			if len(got) != len(tc.wantOK) {
				t.Fatalf("len(claimsOf) = %d, want %d", len(got), len(tc.wantOK))
			}
			for i, wantOK := range tc.wantOK {
				if got[i].ok != wantOK {
					t.Errorf("claims[%d] (%s).ok = %v, want %v", i, got[i].id, got[i].ok, wantOK)
				}
			}
			for idx, wantHave := range tc.wantHave {
				if !slices.Equal(got[idx].have, wantHave) {
					t.Errorf("claims[%d] (%s).have = %q, want %q", idx, got[idx].id, got[idx].have, wantHave)
				}
			}
		})
	}
}

func TestClaimLine(t *testing.T) {
	cases := []struct {
		name  string
		entry claim
		want  string
	}{
		{
			name: "passing claim",
			entry: claim{
				id:   "page",
				have: []string{"rgb(29, 29, 31)", "rgb(255, 255, 255)"},
				want: []string{"rgb(29, 29, 31)", "rgb(255, 255, 255)"},
				ok:   true,
			},
			want: "ok   page: rgb(29, 29, 31) on rgb(255, 255, 255)",
		},
		{
			name: "failing claim",
			entry: claim{
				id:   "dark",
				have: []string{"rgb(29, 29, 31)", "rgb(255, 255, 255)"},
				want: []string{"rgb(245, 245, 247)", "rgb(0, 0, 0)"},
				ok:   false,
			},
			want: "FAIL dark: rgb(29, 29, 31) on rgb(255, 255, 255) (want rgb(245, 245, 247) on rgb(0, 0, 0))",
		},
		{
			name: "missing claim value",
			entry: claim{
				id:   "back",
				have: nil,
				want: []string{"rgb(29, 29, 31)", "rgb(255, 255, 255)"},
				ok:   false,
			},
			want: "FAIL back:  (want rgb(29, 29, 31) on rgb(255, 255, 255))",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.entry.line(); got != tc.want {
				t.Errorf("claim.line() = %q, want %q", got, tc.want)
			}
		})
	}
}
