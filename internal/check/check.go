// Package check is how a test compares a value it read with the one it wants.
package check

import (
	"fmt"
	"regexp"
	"strconv"
	"testing"
)

var length = regexp.MustCompile(`^(-?[\d.]+)px$`)

const tolerance = 1.0 / 32

func same(got, want string, maxDiff float64) bool {
	if got == want {
		return true
	}
	gotMatch, wantMatch := length.FindStringSubmatch(got), length.FindStringSubmatch(want)
	if gotMatch == nil || wantMatch == nil {
		return false
	}
	gotPx, gotErr := strconv.ParseFloat(gotMatch[1], 64)
	wantPx, wantErr := strconv.ParseFloat(wantMatch[1], 64)
	if gotErr != nil || wantErr != nil {
		return false
	}
	diff := gotPx - wantPx
	return diff <= maxDiff && diff >= -maxDiff
}

// Equal fails tb where got is neither want nor a pixel length within 1/32 px of want, naming the check.
func Equal(tb testing.TB, name, got, want string) bool {
	tb.Helper()
	return Within(tb, name, got, want, tolerance)
}

func Within(tb testing.TB, name, got, want string, maxDiff float64) bool {
	tb.Helper()
	return Hold(tb, same(got, want, maxDiff), fmt.Sprintf("%s: %s (want %s)", name, got, want))
}

func Hold(tb testing.TB, ok bool, failure string) bool {
	tb.Helper()
	if !ok {
		tb.Error(failure)
	}
	return ok
}

// Number formats value in fixed-point decimal with the fewest digits that parse
// back as value, matching CSS pixel values a page reports.
func Number(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }
