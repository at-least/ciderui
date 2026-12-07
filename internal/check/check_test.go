package check

import (
	"fmt"
	"slices"
	"testing"
)

// testing.TB declares an unexported method so only embedding
// testing.TB satisfies the interface outside the standard library.
type tbRecorder struct {
	testing.TB
	failures []string
}

func (r *tbRecorder) Helper() {}

func (r *tbRecorder) Error(args ...any) {
	r.failures = append(r.failures, fmt.Sprint(args...))
}

// two values are the same as written, or as pixel lengths within maxDiff of each other; nothing else is
func TestSameTakesEqualTextAndPixelLengthsWithinTheMaxDiff(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		got      string
		want     string
		maxDiff  float64
		wantSame bool
	}{
		{got: "rgb(0, 0, 0)", want: "rgb(0, 0, 0)", maxDiff: tolerance, wantSame: true},
		{got: "block", want: "flex", maxDiff: tolerance, wantSame: false},
		{got: "16.03125px", want: "16px", maxDiff: tolerance, wantSame: true},
		{got: "15.96875px", want: "16px", maxDiff: tolerance, wantSame: true},
		{got: "16.04px", want: "16px", maxDiff: tolerance, wantSame: false},
		{got: "15.96px", want: "16px", maxDiff: tolerance, wantSame: false},
		{got: "-0.33px", want: "-0.34px", maxDiff: tolerance, wantSame: true},
		{got: "-1px", want: "-1.5px", maxDiff: tolerance, wantSame: false},
		{got: "-0.01px", want: "0.01px", maxDiff: tolerance, wantSame: true},
		{got: "-16px", want: "16px", maxDiff: tolerance, wantSame: false},
		{got: "16px", want: "1rem", maxDiff: tolerance, wantSame: false},
		{got: "16", want: "16px", maxDiff: tolerance, wantSame: false},
		{got: "8px 16px", want: "8px 16.01px", maxDiff: tolerance, wantSame: false},
		// ParseFloat gives 0 for a number it cannot read: 0px must not then pass
		{got: "1.2.3px", want: "0px", maxDiff: tolerance, wantSame: false},
		{got: "0px", want: "1.2.3px", maxDiff: tolerance, wantSame: false},
	} {
		if got := same(tc.got, tc.want, tc.maxDiff); got != tc.wantSame {
			t.Errorf("same(%q, %q, %v) = %v, want %v", tc.got, tc.want, tc.maxDiff, got, tc.wantSame)
		}
	}
}

// Number writes the fewest fixed-point digits that read back as the value, as a page reports pixels
func TestNumberWritesTheFewestFixedPointDigitsThatReadBack(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		value float64
		want  string
	}{
		{value: 0, want: "0"},
		{value: 16, want: "16"},
		{value: -24, want: "-24"},
		{value: 16.5, want: "16.5"},
		{value: 0.03125, want: "0.03125"},
		{value: -0.375, want: "-0.375"},
		{value: 0.00001, want: "0.00001"},
	} {
		if got := Number(tc.value); got != tc.want {
			t.Errorf("Number(%v) = %q, want %q", tc.value, got, tc.want)
		}
	}
}

func TestHoldPassesAndWritesNothingWhenOk(t *testing.T) {
	t.Parallel()
	recorder := &tbRecorder{}
	ok := Hold(recorder, true, "unused failure")
	if !ok || len(recorder.failures) != 0 {
		t.Errorf("Hold(tb, true, %q) = (%v, %q), want (true, nothing written)", "unused failure", ok, recorder.failures)
	}
}

func TestHoldFailsTheTestWithTheMessageWhenNotOk(t *testing.T) {
	t.Parallel()
	recorder := &tbRecorder{}
	if Hold(recorder, false, "picture changed") {
		t.Errorf("Hold(tb, false, %q) = true, want false", "picture changed")
	}
	if want := []string{"picture changed"}; !slices.Equal(recorder.failures, want) {
		t.Errorf("Hold(tb, false, %q) wrote %q, want %q", "picture changed", recorder.failures, want)
	}
}

func TestWithinPassesALengthWithinItsMaxDiff(t *testing.T) {
	t.Parallel()
	recorder := &tbRecorder{}
	ok := Within(recorder, "letter-spacing", "0.0493px", "0.049px", 0.001)
	if !ok || len(recorder.failures) != 0 {
		t.Errorf(`Within(tb, "letter-spacing", "0.0493px", "0.049px", 0.001) = (%v, %q), want (true, nothing written)`, ok, recorder.failures)
	}
}

func TestWithinFailsANameWithItsGotAndWant(t *testing.T) {
	t.Parallel()
	recorder := &tbRecorder{}
	if Within(recorder, "letter-spacing", "0.055px", "0.049px", 0.001) {
		t.Errorf(`Within(tb, "letter-spacing", "0.055px", "0.049px", 0.001) = true, want false`)
	}
	if want := []string{"letter-spacing: 0.055px (want 0.049px)"}; !slices.Equal(recorder.failures, want) {
		t.Errorf(`Within(tb, "letter-spacing", "0.055px", "0.049px", 0.001) wrote %q, want %q`, recorder.failures, want)
	}
}

// Equal takes a pixel length within 1/32 px of the want
func TestEqualPassesAPixelLengthWithinAThirtySecondOfTheWant(t *testing.T) {
	t.Parallel()
	recorder := &tbRecorder{}
	ok := Equal(recorder, "padding-left", "15.02px", "15px")
	if !ok || len(recorder.failures) != 0 {
		t.Errorf(`Equal(tb, "padding-left", "15.02px", "15px") = (%v, %q), want (true, nothing written)`, ok, recorder.failures)
	}
}

func TestEqualFailsALengthFurtherOffNamingTheCheck(t *testing.T) {
	t.Parallel()
	recorder := &tbRecorder{}
	if Equal(recorder, "padding-left", "16.0625px", "16px") {
		t.Errorf(`Equal(tb, "padding-left", "16.0625px", "16px") = true, want false: a sixteenth of a pixel is further than a thirty-second`)
	}
	if want := []string{"padding-left: 16.0625px (want 16px)"}; !slices.Equal(recorder.failures, want) {
		t.Errorf(`Equal(tb, "padding-left", "16.0625px", "16px") wrote %q, want %q`, recorder.failures, want)
	}
}
