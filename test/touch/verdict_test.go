package touch

import (
	"math"
	"testing"
)

// the HIG's control sizes (Accessibility, Mobility): 44x44pt the default on iOS, 28x28pt the minimum.
// A target is read up to 0.5px short each way, so 43 holds a 44px one
const (
	defaultTarget = 43
	minimumTarget = 28
)

type verdict string

const (
	holds        verdict = "ok"
	inText       verdict = "text"
	underDefault verdict = "MIN"
	underMinimum verdict = "SHORT"
)

// verdictOf judges a control by the shorter side of its target. A link inside a sentence is WCAG
// 2.5.8's inline exception: listed, not judged
func verdictOf(target [2]float64, linkInText bool) verdict {
	least := math.Min(target[0], target[1])
	switch {
	case linkInText:
		return inText
	case least < minimumTarget:
		return underMinimum
	case least < defaultTarget:
		return underDefault
	}
	return holds
}

func (v verdict) fails() bool {
	return v == underDefault || v == underMinimum
}

func TestAControlFailsUnderTheDefaultTargetOnEitherSideUnlessItIsALinkInASentence(t *testing.T) {
	for _, tc := range []struct {
		name       string
		target     [2]float64
		linkInText bool
		want       verdict
		wantFails  bool
	}{
		{name: "the default", target: [2]float64{44, 44}, linkInText: false, want: holds, wantFails: false},
		{name: "read half a pixel short each way", target: [2]float64{43, 43}, linkInText: false, want: holds, wantFails: false},
		{name: "wider than the default", target: [2]float64{80, 44}, linkInText: false, want: holds, wantFails: false},
		{name: "its height just under the default", target: [2]float64{80, 42.5}, linkInText: false, want: underDefault, wantFails: true},
		{name: "its width just under the default", target: [2]float64{42.5, 80}, linkInText: false, want: underDefault, wantFails: true},
		{name: "the minimum", target: [2]float64{28, 28}, linkInText: false, want: underDefault, wantFails: true},
		{name: "just under the minimum", target: [2]float64{44, 27.5}, linkInText: false, want: underMinimum, wantFails: true},
		{name: "no target", target: [2]float64{0, 0}, linkInText: false, want: underMinimum, wantFails: true},
		{name: "a link in a sentence, a line high", target: [2]float64{60, 20}, linkInText: true, want: inText, wantFails: false},
	} {
		got := verdictOf(tc.target, tc.linkInText)
		if got != tc.want || got.fails() != tc.wantFails {
			t.Errorf("%s: verdictOf(%v, %t) = %q, fails %t; want %q, fails %t", tc.name, tc.target, tc.linkInText, got, got.fails(), tc.want, tc.wantFails)
		}
	}
}
