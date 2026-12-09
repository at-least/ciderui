package probecmd

import (
	"errors"
	"testing"

	"github.com/at-least/ciderui/internal/probe"
)

func TestLinesMarksEachClaimAfterTheIndentAndHoldsOnlyWhereEveryOneHeld(t *testing.T) {
	cases := []struct {
		name      string
		indent    string
		claims    []Claim
		wantLines string
		wantHeld  bool
	}{
		{name: "none", indent: "", claims: nil, wantLines: "", wantHeld: true},
		{name: "all held", indent: "", claims: []Claim{{Text: "a", OK: true}, {Text: "b", OK: true}}, wantLines: "ok   a\nok   b\n", wantHeld: true},
		{name: "one failed, indented", indent: "  ", claims: []Claim{{Text: "a", OK: false}, {Text: "b", OK: true}}, wantLines: "  FAIL a\n  ok   b\n", wantHeld: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lines, held := Lines(tc.indent, tc.claims)
			if lines != tc.wantLines || held != tc.wantHeld {
				t.Errorf("Lines(%q, %v) = %q, %v; want %q, %v", tc.indent, tc.claims, lines, held, tc.wantLines, tc.wantHeld)
			}
		})
	}
}

type closer struct {
	err    error
	closed int
}

func (c *closer) Close() error {
	c.closed++
	return c.err
}

func TestCloseAfterClosesAndKeepsBothErrors(t *testing.T) {
	errRun := errors.New("run failed")
	errClose := errors.New("close failed")
	cases := []struct {
		name     string
		runErr   error
		closeErr error
		want     []error
		text     string
	}{
		{name: "neither fails", runErr: nil, closeErr: nil, want: nil, text: ""},
		{name: "the close fails", runErr: nil, closeErr: errClose, want: []error{errClose}, text: "close failed"},
		{name: "the run fails", runErr: errRun, closeErr: nil, want: []error{errRun}, text: "run failed"},
		{name: "both fail", runErr: errRun, closeErr: errClose, want: []error{errRun, errClose}, text: "run failed\nclose failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opened := &closer{err: tc.closeErr, closed: 0}
			got := CloseAfter(tc.runErr, opened)
			gotText := ""
			if got != nil {
				gotText = got.Error()
			}
			if (got == nil) != (len(tc.want) == 0) || gotText != tc.text {
				t.Errorf("CloseAfter(%v, closer failing with %v) = %q, want %q", tc.runErr, tc.closeErr, gotText, tc.text)
			}
			for _, want := range tc.want {
				if !errors.Is(got, want) {
					t.Errorf("CloseAfter(%v, closer failing with %v) = %v, want it to hold %v", tc.runErr, tc.closeErr, got, want)
				}
			}
			if opened.closed != 1 {
				t.Errorf("CloseAfter(%v, closer) closed it %d times, want 1", tc.runErr, opened.closed)
			}
		})
	}
}

func TestFinishIsTwoForNoBrowserOneForAnErrorOrAFailedClaim(t *testing.T) {
	cases := []struct {
		name string
		held bool
		err  error
		want int
	}{
		{name: "held", held: true, err: nil, want: 0},
		{name: "a claim failed", held: false, err: nil, want: 1},
		{name: "an error", held: true, err: errors.New("boom"), want: 1},
		{name: "no browser named", held: false, err: probe.ErrNoBrowser, want: 2},
		{name: "no browser among the command's", held: false, err: errNoBrowser(), want: 2},
		{name: "no browser named, wrapped", held: false, err: errors.Join(errors.New("run"), probe.ErrNoBrowser), want: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Finish(tc.held, tc.err); got != tc.want {
				t.Errorf("Finish(%v, %v) = %d, want %d", tc.held, tc.err, got, tc.want)
			}
		})
	}
}

func errNoBrowser() error {
	_, err := probe.Browser("", "chromium")
	return err
}
