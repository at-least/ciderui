package main

import (
	"math"
	"testing"
)

// Node's Number.prototype.toFixed rounds a half away from zero, where strconv's
// 'f' rounds 0.03125 to 0.0312.
func TestToFixedRoundsAHalfAwayFromZeroAsJavaScriptDoes(t *testing.T) {
	for _, test := range []struct {
		x      float64
		digits int
		want   string
	}{
		{0.03125, 4, "0.0313"},
		{-0.03125, 4, "-0.0313"},
		{1.00005, 4, "1.0001"},
		{0.00005, 4, "0.0001"},
		{-0.00001, 4, "-0.0000"},
		{2.5, 0, "3"},
		{0.5, 0, "1"},
		{math.Copysign(0, -1), 4, "0.0000"},
		{0.0651234, 4, "0.0651"},
		{123.456789, 5, "123.45679"},
		{1e-7, 4, "0.0000"},
		{math.NaN(), 4, "NaN"},
	} {
		if got := toFixed(test.x, test.digits); got != test.want {
			t.Errorf("toFixed(%v, %d) = %s, want %s", test.x, test.digits, got, test.want)
		}
	}
}
