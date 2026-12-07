package main

import (
	"math"
	"slices"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
)

func passingIOSRecord() map[string]any {
	return map[string]any{
		"opened": map[string]any{
			"open":  true,
			"focus": "input",
		},
		"typed": map[string]any{
			"value": "mac",
		},
		"plainMore": map[string]any{
			"open":     false,
			"moreOpen": true,
			"focus":    "BODY",
		},
		"more": map[string]any{
			"open":     false,
			"moreOpen": true,
			"focus":    "BODY",
		},
		"plainExplore": map[string]any{
			"selection": " Explore\n",
		},
		"explore": map[string]any{
			"selection": "",
		},
	}
}

func passingDesktopRecord() map[string]any {
	return map[string]any{
		"rest": map[string]any{
			"userSelect": map[string]any{
				"bar": []any{"none", "none"},
			},
		},
		"plainAll": map[string]any{
			"selection": "Store\nMore\nSelectable",
		},
		"all": map[string]any{
			"selection": "Selectable",
		},
		"plainExplore": map[string]any{
			"selection": " Explore ",
		},
		"more": map[string]any{
			"moreOpen": true,
		},
		"explore": map[string]any{
			"selection": "",
		},
		"opened": map[string]any{
			"open":     true,
			"moreOpen": false,
			"focus":    "input",
		},
		"plainHeading": map[string]any{
			"selection": "\nShortcuts\t",
		},
		"heading": map[string]any{
			"selection": "",
		},
		"focused": map[string]any{
			"focus": "input",
		},
		"typed": map[string]any{
			"value": "mac",
		},
		"selectedAll": map[string]any{
			"fieldSelection": []any{float64(0), float64(3)},
		},
	}
}

func TestClaimsOfIOS(t *testing.T) {
	claims := claimsOf(simulator, passingIOSRecord())
	if got, want := len(claims), 5; got != want {
		t.Fatalf("len(claimsOf(simulator, ...)) = %d, want %d", got, want)
	}
	for i, item := range claims {
		if !item.ok {
			t.Errorf("claim[%d] (%s) = false, want true", i, item.name)
		}
	}

	cases := []struct {
		name      string
		mutate    func(rec map[string]any)
		failIndex int
	}{
		{
			name: "search flyout does not focus input",
			mutate: func(rec map[string]any) {
				rec["opened"] = map[string]any{"open": true, "focus": "BODY"}
			},
			failIndex: 0,
		},
		{
			name: "typed value mismatch",
			mutate: func(rec map[string]any) {
				rec["typed"] = map[string]any{"value": ""}
			},
			failIndex: 1,
		},
		{
			name: "plainMore keeps focus on input",
			mutate: func(rec map[string]any) {
				rec["plainMore"] = map[string]any{"open": false, "moreOpen": true, "focus": "input"}
			},
			failIndex: 2,
		},
		{
			name: "plainExplore did not select Explore",
			mutate: func(rec map[string]any) {
				rec["plainExplore"] = map[string]any{"selection": ""}
			},
			failIndex: 3,
		},
		{
			name: "explore leaked selection",
			mutate: func(rec map[string]any) {
				rec["explore"] = map[string]any{"selection": "Explore"}
			},
			failIndex: 4,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := passingIOSRecord()
			tc.mutate(rec)
			got := claimsOf(simulator, rec)
			for i, item := range got {
				want := i != tc.failIndex
				if item.ok != want {
					t.Errorf("claim[%d] (%s) = %v, want %v", i, item.name, item.ok, want)
				}
			}
		})
	}
}

func TestClaimsOfDesktop(t *testing.T) {
	claims := claimsOf(pointer, passingDesktopRecord())
	if got, want := len(claims), 10; got != want {
		t.Fatalf("len(claimsOf(pointer, ...)) = %d, want %d", got, want)
	}
	for i, item := range claims {
		if !item.ok {
			t.Errorf("claim[%d] (%s) = false, want true", i, item.name)
		}
	}

	t.Run("webkit-user-select fallback when unprefixed is empty", func(t *testing.T) {
		rec := passingDesktopRecord()
		rec["rest"] = map[string]any{
			"userSelect": map[string]any{
				"bar": []any{"", "none"},
			},
		}
		got := claimsOf(pointer, rec)
		if !got[0].ok {
			t.Errorf("claim[0] (%s) = false, want true", got[0].name)
		}
	})

	cases := []struct {
		name      string
		mutate    func(rec map[string]any)
		failIndex int
	}{
		{
			name: "bar user-select is auto",
			mutate: func(rec map[string]any) {
				rec["rest"] = map[string]any{"userSelect": map[string]any{"bar": []any{"auto", "auto"}}}
			},
			failIndex: 0,
		},
		{
			name: "plainAll omits bar text",
			mutate: func(rec map[string]any) {
				rec["plainAll"] = map[string]any{"selection": "Selectable"}
			},
			failIndex: 1,
		},
		{
			name: "all includes bar text",
			mutate: func(rec map[string]any) {
				rec["all"] = map[string]any{"selection": "Store\nSelectable"}
			},
			failIndex: 2,
		},
		{
			name: "plainExplore did not select Explore",
			mutate: func(rec map[string]any) {
				rec["plainExplore"] = map[string]any{"selection": "Other"}
			},
			failIndex: 3,
		},
		{
			name: "explore selected text",
			mutate: func(rec map[string]any) {
				rec["explore"] = map[string]any{"selection": "Explore"}
			},
			failIndex: 4,
		},
		{
			name: "opened left moreOpen true",
			mutate: func(rec map[string]any) {
				rec["opened"] = map[string]any{"open": true, "moreOpen": true, "focus": "input"}
			},
			failIndex: 5,
		},
		{
			name: "plainHeading missing Shortcuts",
			mutate: func(rec map[string]any) {
				rec["plainHeading"] = map[string]any{"selection": nil}
			},
			failIndex: 6,
		},
		{
			name: "heading selected text",
			mutate: func(rec map[string]any) {
				rec["heading"] = map[string]any{"selection": "Shortcuts"}
			},
			failIndex: 7,
		},
		{
			name: "typed value mismatch",
			mutate: func(rec map[string]any) {
				rec["typed"] = map[string]any{"value": "ma"}
			},
			failIndex: 8,
		},
		{
			name: "selectedAll partial field selection",
			mutate: func(rec map[string]any) {
				rec["selectedAll"] = map[string]any{"fieldSelection": []any{float64(0), float64(2)}}
			},
			failIndex: 9,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := passingDesktopRecord()
			tc.mutate(rec)
			got := claimsOf(pointer, rec)
			for i, item := range got {
				want := i != tc.failIndex
				if item.ok != want {
					t.Errorf("claim[%d] (%s) = %v, want %v", i, item.name, item.ok, want)
				}
			}
		})
	}
}

func TestPut(t *testing.T) {
	base := ojson.Object{{Key: "existing", Value: ojson.String("keep")}}
	got, err := put(base, []string{"first", "second"}, ojson.Array{ojson.Number("1"), ojson.Bool(true)})
	if err != nil {
		t.Fatalf("put() error = %v, want nil", err)
	}
	if gotJSON, wantJSON := string(ojson.MarshalCompact(got)), `{"existing":"keep","first":1,"second":true}`; gotJSON != wantJSON {
		t.Errorf("put() = %s, want %s", gotJSON, wantJSON)
	}
	if gotLen, wantLen := len(base), 1; gotLen != wantLen {
		t.Errorf("len(base) after put = %d, want %d", gotLen, wantLen)
	}

	if _, err := put(base, []string{"a", "b"}, ojson.Array{ojson.Number("1")}); err == nil {
		t.Error("put() with fewer values than keys = nil error, want non-nil")
	}
	if _, err := put(base, []string{"a"}, ojson.Array{ojson.Number("1"), ojson.Number("2")}); err == nil {
		t.Error("put() with more values than keys = nil error, want non-nil")
	}
}

func TestValueHelpers(t *testing.T) {
	if got := trim("  Explore \n"); got != "Explore" {
		t.Errorf("trim(string) = %v, want %q", got, "Explore")
	}
	if got := trim(nil); got != nil {
		t.Errorf("trim(nil) = %v, want nil", got)
	}
	if got := number(float64(3)); got != 3 {
		t.Errorf("number(3) = %v, want 3", got)
	}
	if got := number("3"); !math.IsNaN(got) {
		t.Errorf("number(string) = %v, want NaN", got)
	}
	nested := map[string]any{"items": []any{"zero", "one"}}
	if got := at(nested, "items", 1); got != "one" {
		t.Errorf("at(nested, items, 1) = %v, want %q", got, "one")
	}
	if got := at(nested, "items", -1); got != nil {
		t.Errorf("at(nested, items, -1) = %v, want nil", got)
	}
	if got := at(nested, "items", 2); got != nil {
		t.Errorf("at(nested, items, 2) = %v, want nil", got)
	}
	if got := at(nested, "missing"); got != nil {
		t.Errorf("at(nested, missing) = %v, want nil", got)
	}
	decoded, err := js(nil)
	if err != nil {
		t.Fatalf("js(nil) error = %v, want nil", err)
	}
	if decoded != nil {
		t.Errorf("js(nil) = %v, want nil", decoded)
	}
}

// arrived takes each report the page has sent, in the order it came, and waits for none: what has not
// arrived is not taken
func TestArrived(t *testing.T) {
	reports := make(chan ojson.Value, len(simulatorSteps))
	if got := arrived(reports); string(ojson.MarshalCompact(got)) != "[]" {
		t.Errorf("arrived(a channel holding nothing) = %s, want []", ojson.MarshalCompact(got))
	}
	reports <- ojson.String("first")
	reports <- ojson.Number("2")
	reports <- ojson.Bool(true)
	want := ojson.Array{ojson.String("first"), ojson.Number("2"), ojson.Bool(true)}
	if got := arrived(reports); !slices.Equal(got, want) {
		t.Errorf("arrived(a channel holding three reports) = %s, want %s", ojson.MarshalCompact(got), ojson.MarshalCompact(want))
	}
	if got := arrived(reports); string(ojson.MarshalCompact(got)) != "[]" {
		t.Errorf("arrived(a channel already taken from) = %s, want []", ojson.MarshalCompact(got))
	}
}

// the simulator's page is driven by XCUITest's taps, Safari's by its keyboard, the others' by the pointer
func TestDriveOf(t *testing.T) {
	for _, tc := range []struct {
		browser string
		want    drive
	}{{"ios", simulator}, {"safari", keyboard}, {"chrome", pointer}, {"chromium", pointer}, {"firefox", pointer}} {
		if got := driveOf(tc.browser); got != tc.want {
			t.Errorf("driveOf(%q) = %d, want %d", tc.browser, got, tc.want)
		}
	}
}
