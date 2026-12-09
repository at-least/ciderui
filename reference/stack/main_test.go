package main

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
)

func TestChecksOfSFHoldsTheStackToTheSystemFontWithNoInterFaceLoaded(t *testing.T) {
	passing := checksOf("sf", reading{stackWidth: 512.8125, systemWidth: 512.8125, interWidth: 540.0, fetched: []string{"page.css"}, inter: []string{"unloaded", "unloaded"}})
	if got, want := len(passing), 4; got != want {
		t.Fatalf("len(checksOf(sf, ...)) = %d, want %d", got, want)
	}
	wantNames := []string{"the stack draws the system font", "the system font is not Inter", "no Inter face fetched", "every Inter face unloaded"}
	for i, item := range passing {
		if !item.ok {
			t.Errorf("check[%d] (%s) = false, want true", i, item.name)
		}
		if item.name != wantNames[i] {
			t.Errorf("checksOf(sf, ...)[%d].name = %q, want %q", i, item.name, wantNames[i])
		}
	}

	cases := []struct {
		name        string
		stackWidth  float64
		systemWidth float64
		interWidth  float64
		fetched     []string
		inter       []string
		wantOK      []bool
	}{
		{
			name:        "width difference within 0.01px still matches",
			stackWidth:  512.812,
			systemWidth: 512.820,
			interWidth:  540.0,
			fetched:     nil,
			inter:       []string{"unloaded"},
			wantOK:      []bool{true, true, true, true},
		},
		{
			name:        "stack width differs from system width by 0.01px",
			stackWidth:  512.81,
			systemWidth: 512.82,
			interWidth:  540.0,
			fetched:     nil,
			inter:       []string{"unloaded"},
			wantOK:      []bool{false, true, true, true},
		},
		{
			name:        "system font matches Inter width",
			stackWidth:  540.0,
			systemWidth: 540.0,
			interWidth:  540.005,
			fetched:     nil,
			inter:       []string{"unloaded"},
			wantOK:      []bool{true, false, true, true},
		},
		{
			name:        "Inter face was fetched",
			stackWidth:  512.8,
			systemWidth: 512.8,
			interWidth:  540.0,
			fetched:     []string{"inter-roman-latin.woff2"},
			inter:       []string{"unloaded"},
			wantOK:      []bool{true, true, false, true},
		},
		{
			name:        "Inter face list empty",
			stackWidth:  512.8,
			systemWidth: 512.8,
			interWidth:  540.0,
			fetched:     nil,
			inter:       nil,
			wantOK:      []bool{true, true, true, false},
		},
		{
			name:        "one Inter face loaded",
			stackWidth:  512.8,
			systemWidth: 512.8,
			interWidth:  540.0,
			fetched:     nil,
			inter:       []string{"unloaded", "loaded"},
			wantOK:      []bool{true, true, true, false},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := checksOf("sf", reading{stackWidth: tc.stackWidth, systemWidth: tc.systemWidth, interWidth: tc.interWidth, fetched: tc.fetched, inter: tc.inter})
			if len(got) != len(tc.wantOK) {
				t.Fatalf("len(checksOf) = %d, want %d", len(got), len(tc.wantOK))
			}
			for i, item := range got {
				if item.ok != tc.wantOK[i] {
					t.Errorf("check[%d] (%s) = %v, want %v", i, item.name, item.ok, tc.wantOK[i])
				}
			}
		})
	}
}

func TestChecksOfInterHoldsTheStackToInterWithItsLatinFaceFetched(t *testing.T) {
	passing := checksOf("inter", reading{stackWidth: 540.0, systemWidth: 512.8, interWidth: 540.004, fetched: []string{"page.css", "inter-roman-latin.woff2"}, inter: []string{"loaded"}})
	if got, want := len(passing), 3; got != want {
		t.Fatalf("len(checksOf(inter, ...)) = %d, want %d", got, want)
	}
	wantNames := []string{"the stack draws Inter", "Inter is not the system font here", "Inter's Latin face fetched"}
	for i, item := range passing {
		if !item.ok {
			t.Errorf("check[%d] (%s) = false, want true", i, item.name)
		}
		if item.name != wantNames[i] {
			t.Errorf("checksOf(inter, ...)[%d].name = %q, want %q", i, item.name, wantNames[i])
		}
	}

	cases := []struct {
		name        string
		stackWidth  float64
		systemWidth float64
		interWidth  float64
		fetched     []string
		wantOK      []bool
	}{
		{
			name:        "stack draws system font instead of Inter",
			stackWidth:  512.8,
			systemWidth: 512.8,
			interWidth:  540.0,
			fetched:     []string{"inter-roman-latin.woff2"},
			wantOK:      []bool{false, true, true},
		},
		{
			name:        "system font equals Inter width",
			stackWidth:  540.0,
			systemWidth: 540.0,
			interWidth:  540.0,
			fetched:     []string{"inter-roman-latin.woff2"},
			wantOK:      []bool{true, false, true},
		},
		{
			name:        "only non-Latin Inter face fetched",
			stackWidth:  540.0,
			systemWidth: 512.8,
			interWidth:  540.0,
			fetched:     []string{"inter-roman-cyrillic.woff2"},
			wantOK:      []bool{true, true, false},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := checksOf("inter", reading{stackWidth: tc.stackWidth, systemWidth: tc.systemWidth, interWidth: tc.interWidth, fetched: tc.fetched, inter: nil})
			if len(got) != len(tc.wantOK) {
				t.Fatalf("len(checksOf) = %d, want %d", len(got), len(tc.wantOK))
			}
			for i, item := range got {
				if item.ok != tc.wantOK[i] {
					t.Errorf("check[%d] (%s) = %v, want %v", i, item.name, item.ok, tc.wantOK[i])
				}
			}
		})
	}
}

func TestToFixedRoundsATieAwayFromZeroAsJavaScriptDoes(t *testing.T) {
	cases := []struct {
		name   string
		value  float64
		digits int
		want   string
	}{
		{name: "halfway tie rounds away from zero", value: 512.8125, digits: 3, want: "512.813"},
		{name: "negative halfway tie", value: -512.8125, digits: 3, want: "-512.813"},
		{name: "exact integer", value: 42, digits: 3, want: "42.000"},
		{name: "zero", value: 0, digits: 3, want: "0.000"},
		{name: "zero digits", value: 2.5, digits: 0, want: "3"},
		{name: "NaN", value: math.NaN(), digits: 3, want: "NaN"},
		{name: "positive infinity", value: math.Inf(1), digits: 3, want: "+Inf"},
		{name: "negative infinity", value: math.Inf(-1), digits: 3, want: "-Inf"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := toFixed(tc.value, tc.digits); got != tc.want {
				t.Errorf("toFixed(%v, %d) = %q, want %q", tc.value, tc.digits, got, tc.want)
			}
		})
	}
}

func TestNumberIsNaNForWhatIsNoNumber(t *testing.T) {
	if got, want := number(ojson.Number("512.8125")), 512.8125; got != want {
		t.Errorf("number(512.8125) = %v, want %v", got, want)
	}
	if got := number(ojson.String("512.8125")); !math.IsNaN(got) {
		t.Errorf("number(string) = %v, want NaN", got)
	}
	if got := number(ojson.Number("not-a-number")); !math.IsNaN(got) {
		t.Errorf("number(invalid) = %v, want NaN", got)
	}
	if got := number(nil); !math.IsNaN(got) {
		t.Errorf("number(nil) = %v, want NaN", got)
	}
}

func TestStringsOfGivesAnEmptyStringForAnItemThatIsNoString(t *testing.T) {
	got := stringsOf(ojson.Array{ojson.String("inter-roman-latin.woff2"), ojson.Number("1"), ojson.String("page.css")})
	want := []string{"inter-roman-latin.woff2", "", "page.css"}
	if !slices.Equal(got, want) {
		t.Errorf("stringsOf(mixed array) = %v, want %v", got, want)
	}
	if got := stringsOf(ojson.String("not-an-array")); got != nil {
		t.Errorf("stringsOf(string) = %v, want nil", got)
	}
	if got := stringsOf(nil); got != nil {
		t.Errorf("stringsOf(nil) = %v, want nil", got)
	}
}

func TestPlainWritesAStringBareAndAnythingElseAsJSON(t *testing.T) {
	if got, want := plain(ojson.String("Mozilla/5.0")), "Mozilla/5.0"; got != want {
		t.Errorf("plain(string) = %q, want %q", got, want)
	}
	if got, want := plain(ojson.Array{ojson.String("a"), ojson.Number("2")}), `["a",2]`; got != want {
		t.Errorf("plain(array) = %q, want %q", got, want)
	}
	if got, want := plain(nil), "null"; got != want {
		t.Errorf("plain(nil) = %q, want %q", got, want)
	}
}

func TestRunRefusesAnEXPECTThatIsNeitherSfNorInter(t *testing.T) {
	t.Setenv("EXPECT", "arial")
	t.Setenv("BROWSER", "")
	passed, err := run()
	if err == nil || err.Error() != "EXPECT must be sf or inter, not arial" {
		t.Errorf("run() with EXPECT=arial: error %v, want EXPECT must be sf or inter, not arial", err)
	}
	if passed {
		t.Errorf("run() with EXPECT=arial = true, want false")
	}
}

func TestRunRefusesToStartWithNoBrowserNamed(t *testing.T) {
	for _, expect := range []string{"sf", "inter"} {
		t.Run(expect, func(t *testing.T) {
			t.Setenv("EXPECT", expect)
			t.Setenv("BROWSER", "")
			passed, err := run()
			if !errors.Is(err, probe.ErrNoBrowser) {
				t.Errorf("run() with EXPECT=%s and BROWSER empty: error %v, want probe.ErrNoBrowser", expect, err)
			}
			if passed {
				t.Errorf("run() with EXPECT=%s and BROWSER empty = true, want false", expect)
			}
		})
	}
}
