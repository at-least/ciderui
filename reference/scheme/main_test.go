package main

import (
	"errors"
	"slices"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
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

func TestClaimsOfHoldsEachSectionToItsSchemesColors(t *testing.T) {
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

func TestClaimsOfFailsASectionWhoseColorsAreNotItsSchemes(t *testing.T) {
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

	wantPairs := [][]string{
		{"rgb(29, 29, 31)", "rgb(255, 255, 255)"},
		{"rgb(245, 245, 247)", "rgb(0, 0, 0)"},
		{"rgb(245, 245, 247)", "rgb(0, 0, 0)"},
		{"rgb(29, 29, 31)", "rgb(255, 255, 255)"},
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
				if !slices.Equal(got[i].want, wantPairs[i]) {
					t.Errorf("claims[%d] (%s).want = %q, want %q", i, got[i].id, got[i].want, wantPairs[i])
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

func TestClaimLineShowsWhatASectionHasAndWhatAFailedOneWanted(t *testing.T) {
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

// closingPage is a page of which only Close is called; it counts the calls.
type closingPage struct {
	probe.Page

	closed   int
	closeErr error
}

func (p *closingPage) Close() error {
	p.closed++
	return p.closeErr
}

func TestCloseAfterClosesThePageAndKeepsTheFirstError(t *testing.T) {
	errRun := errors.New("run failed")
	errClose := errors.New("close failed")
	cases := []struct {
		name     string
		runErr   error
		closeErr error
		want     error
	}{
		{name: "neither fails", runErr: nil, closeErr: nil, want: nil},
		{name: "the close fails", runErr: nil, closeErr: errClose, want: errClose},
		{name: "the run fails", runErr: errRun, closeErr: nil, want: errRun},
		{name: "both fail", runErr: errRun, closeErr: errClose, want: errRun},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page := &closingPage{Page: nil, closed: 0, closeErr: tc.closeErr}
			if got := closeAfter(page, tc.runErr); !errors.Is(got, tc.want) {
				t.Errorf("closeAfter(page, %v) = %v, want %v", tc.runErr, got, tc.want)
			}
			if page.closed != 1 {
				t.Errorf("closeAfter(page, %v) closed the page %d times, want 1", tc.runErr, page.closed)
			}
		})
	}
}

func TestRunRefusesToStartWithNoBrowserNamed(t *testing.T) {
	t.Setenv("BROWSER", "")
	held, err := run()
	if !errors.Is(err, probe.ErrNoBrowser) {
		t.Errorf("run() with BROWSER empty: error %v, want probe.ErrNoBrowser", err)
	}
	if held {
		t.Errorf("run() with BROWSER empty = true, want false")
	}
}
