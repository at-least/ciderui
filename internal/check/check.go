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

func Number(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }
