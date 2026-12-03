package check

import (
	"fmt"
	"slices"
	"testing"
)

// @external: testing.TB declares an unexported method so only embedding
// testing.TB satisfies the interface outside the standard library.
type tbRecorder struct {
	testing.TB
	failures []string
}

func (r *tbRecorder) Helper() {}

func (r *tbRecorder) Error(args ...any) {
	r.failures = append(r.failures, fmt.Sprint(args...))
}

func TestSame(t *testing.T) {
	t.Parallel()

	cases := []struct {
		got      string
		want     string
		maxDiff  float64
		wantSame bool
	}{
		{got: "rgb(0, 0, 0)", want: "rgb(0, 0, 0)", maxDiff: tolerance, wantSame: true},
		{got: "block", want: "flex", maxDiff: tolerance, wantSame: false},
		{got: "16px", want: "16px", maxDiff: 0, wantSame: true},
		{got: "16.03px", want: "16px", maxDiff: tolerance, wantSame: true},
		{got: "15.97px", want: "16px", maxDiff: tolerance, wantSame: true},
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
		{got: "1.2.3px", want: "1.2px", maxDiff: tolerance, wantSame: false},
		{got: "1.2px", want: "1.2.3px", maxDiff: tolerance, wantSame: false},
	}

	for _, testCase := range cases {
		if got := same(testCase.got, testCase.want, testCase.maxDiff); got != testCase.wantSame {
			t.Errorf("same(%q, %q, %v) = %v, want %v", testCase.got, testCase.want, testCase.maxDiff, got, testCase.wantSame)
		}
	}
}

func TestNumber(t *testing.T) {
	t.Parallel()

	cases := []struct {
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
	}

	for _, testCase := range cases {
		if got := Number(testCase.value); got != testCase.want {
			t.Errorf("Number(%v) = %q, want %q", testCase.value, got, testCase.want)
		}
	}
}

func TestHold(t *testing.T) {
	t.Parallel()

	passRecorder := &tbRecorder{}
	if got := Hold(passRecorder, true, "unused failure"); !got {
		t.Errorf("Hold(tb, true, \"unused failure\") = %v, want true", got)
	}
	if len(passRecorder.failures) != 0 {
		t.Errorf("Hold(tb, true, \"unused failure\") failures = %q, want nil", passRecorder.failures)
	}

	failRecorder := &tbRecorder{}
	if got := Hold(failRecorder, false, "picture changed"); got {
		t.Errorf("Hold(tb, false, \"picture changed\") = %v, want false", got)
	}
	if want := []string{"picture changed"}; !slices.Equal(failRecorder.failures, want) {
		t.Errorf("Hold(tb, false, \"picture changed\") failures = %q, want %q", failRecorder.failures, want)
	}
}

func TestWithin(t *testing.T) {
	t.Parallel()

	passRecorder := &tbRecorder{}
	if got := Within(passRecorder, "letter-spacing", "0.0493px", "0.049px", 0.001); !got {
		t.Errorf("Within(tb, \"letter-spacing\", \"0.0493px\", \"0.049px\", 0.001) = %v, want true", got)
	}
	if len(passRecorder.failures) != 0 {
		t.Errorf("Within(tb, \"letter-spacing\", \"0.0493px\", \"0.049px\", 0.001) failures = %q, want nil", passRecorder.failures)
	}

	failRecorder := &tbRecorder{}
	if got := Within(failRecorder, "letter-spacing", "0.055px", "0.049px", 0.001); got {
		t.Errorf("Within(tb, \"letter-spacing\", \"0.055px\", \"0.049px\", 0.001) = %v, want false", got)
	}
	if want := []string{"letter-spacing: 0.055px (want 0.049px)"}; !slices.Equal(failRecorder.failures, want) {
		t.Errorf("Within(tb, \"letter-spacing\", \"0.055px\", \"0.049px\", 0.001) failures = %q, want %q", failRecorder.failures, want)
	}
}

func TestEqual(t *testing.T) {
	t.Parallel()

	passRecorder := &tbRecorder{}
	if got := Equal(passRecorder, "padding-left", "15.02px", "15px"); !got {
		t.Errorf("Equal(tb, \"padding-left\", \"15.02px\", \"15px\") = %v, want true", got)
	}
	if len(passRecorder.failures) != 0 {
		t.Errorf("Equal(tb, \"padding-left\", \"15.02px\", \"15px\") failures = %q, want nil", passRecorder.failures)
	}

	failRecorder := &tbRecorder{}
	if got := Equal(failRecorder, "padding-left", "15.05px", "15px"); got {
		t.Errorf("Equal(tb, \"padding-left\", \"15.05px\", \"15px\") = %v, want false", got)
	}
	if want := []string{"padding-left: 15.05px (want 15px)"}; !slices.Equal(failRecorder.failures, want) {
		t.Errorf("Equal(tb, \"padding-left\", \"15.05px\", \"15px\") failures = %q, want %q", failRecorder.failures, want)
	}
}
