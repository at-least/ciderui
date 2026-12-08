package pages

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/pagespec"
	"github.com/at-least/ciderui/reference/apple.com/results"
)

// The registry is held to the records: every spec builds (touched and pick panic on
// a name their base lacks), names a url and probes, reads each of its probes at a width of
// its own (a probe read at none is counted in the run's line and never read), and has its
// record in results/, and every record its spec.
func TestEverySpecBuildsReadsEachProbeAtAWidthAndHasItsRecord(t *testing.T) {
	for name, build := range Specs {
		func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					t.Errorf("%s: %v", name, recovered)
				}
			}()
			spec := build().Resolved()
			if spec.URL == "" || len(spec.Probes) == 0 {
				t.Errorf("%s: no url or no probes", name)
			}
			for _, probe := range probesReadAtNoWidth(spec) {
				t.Errorf("%s: probe %s is read at none of the page's widths: its %v, the page's %v", name, probe.Name, probe.Widths, spec.Widths)
			}
		}()
		if _, ok := results.Pages[name]; !ok {
			t.Errorf("%s: no record in results/", name)
		}
	}
	// a record no spec reads again is a probe nobody can rerun
	for name := range results.Pages {
		if _, ok := Specs[name]; !ok {
			t.Errorf("results/%s.go: no spec in Specs", name)
		}
	}
}

// probesReadAtNoWidth is each probe that names widths of its own and not one of them is one of the page's: the
// run counts it and never reads it
func probesReadAtNoWidth(spec pagespec.Page) []pagespec.Probe {
	var unread []pagespec.Probe
	for _, probe := range spec.Probes {
		if len(probe.Widths) > 0 && !slices.ContainsFunc(probe.Widths, func(width int) bool { return slices.Contains(spec.Widths, width) }) {
			unread = append(unread, probe)
		}
	}
	return unread
}

// A record is its spec's reading: the url the spec names, at its widths (the record keeps them ascending).
// A spec whose url or widths changed since stands against its record until the page is read again.
func TestEveryRecordIsOfItsSpecsURLAndWidths(t *testing.T) {
	for name, build := range Specs {
		record, recorded := results.Pages[name]
		if !recorded {
			continue
		}
		spec := build().Resolved()
		if record.URL != spec.URL {
			t.Errorf("results/%s.go is of %s, its spec names %s", name, record.URL, spec.URL)
		}
		wantWidths := slices.Sorted(slices.Values(spec.Widths))
		var gotWidths []int
		for _, width := range record.Widths {
			gotWidths = append(gotWidths, width.Width)
		}
		if !slices.Equal(gotWidths, wantWidths) {
			t.Errorf("results/%s.go holds the widths %v, its spec names %v", name, gotWidths, wantWidths)
		}
	}
}

func TestProbesReadAtNoWidthAreThoseWhoseWidthsMeetNoneOfThePages(t *testing.T) {
	cases := []struct {
		name string
		spec pagespec.Page
		want []string
	}{
		{name: "a probe whose widths meet none of the page's", spec: pagespec.Page{Widths: []int{1600, 390}, Probes: []pagespec.Probe{{Name: "phone", Widths: []int{734}}}}, want: []string{"phone"}},
		{name: "one of several widths meets", spec: pagespec.Page{Widths: []int{1600, 390}, Probes: []pagespec.Probe{{Name: "wide", Widths: []int{1600, 1068}}}}, want: nil},
		{name: "a probe read at every width names none", spec: pagespec.Page{Widths: []int{1600}, Probes: []pagespec.Probe{{Name: "all"}}}, want: nil},
		{name: "each unread, in the spec's order", spec: pagespec.Page{Widths: []int{390}, Probes: []pagespec.Probe{{Name: "b", Widths: []int{900}}, {Name: "read"}, {Name: "a", Widths: []int{735}}}}, want: []string{"b", "a"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, probe := range probesReadAtNoWidth(tc.spec) {
				got = append(got, probe.Name)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("probesReadAtNoWidth(a page of widths %v holding %s) = %q, want %q", tc.spec.Widths, probeNames(tc.spec.Probes), got, tc.want)
			}
		})
	}
}

func probeNames(probes []pagespec.Probe) string {
	var names []string
	for _, probe := range probes {
		names = append(names, fmt.Sprintf("%s %v", probe.Name, probe.Widths))
	}
	return "[" + strings.Join(names, ", ") + "]"
}

func TestTouchedKeepsTheNamedProbesInTheSpecsOrderForcingTheNamedStatesAlone(t *testing.T) {
	base := pagespec.Page{
		URL: "https://example.com/",
		Probes: []pagespec.Probe{
			{Name: "first", States: []string{"hover", "focus-visible"}},
			{Name: "skipped", States: []string{"hover"}},
			{Name: "plain"},
			{Name: "active-only", States: []string{"active"}},
		},
	}

	got := touched(base, []string{"active-only", "plain", "first"}, []string{"hover"})
	if !got.Touch {
		t.Errorf("got Touch = false, want true")
	}
	wantNames := []string{"first", "plain", "active-only"}
	gotNames := make([]string, len(got.Probes))
	for i, probe := range got.Probes {
		gotNames[i] = probe.Name
	}
	if !slices.Equal(gotNames, wantNames) {
		t.Errorf("got probe order %v, want %v", gotNames, wantNames)
	}
	if !slices.Equal(got.Probes[0].States, []string{"hover"}) {
		t.Errorf("got first.States = %v, want [hover]", got.Probes[0].States)
	}
	if got.Probes[1].States != nil {
		t.Errorf("got plain.States = %v, want nil", got.Probes[1].States)
	}
	// empty and not nil: a probe that had states is still one that forces states, here none
	if got.Probes[2].States == nil || len(got.Probes[2].States) != 0 {
		t.Errorf("got active-only.States = %#v, want an empty list that is not nil", got.Probes[2].States)
	}
}

func TestTouchedPanicsOnNoStatesAndOnNamesTheSpecLacks(t *testing.T) {
	base := pagespec.Page{
		URL: "https://example.com/",
		Probes: []pagespec.Probe{
			{Name: "first", States: []string{"hover"}},
		},
	}

	cases := []struct {
		name      string
		names     []string
		states    []string
		wantMatch string
	}{
		{
			name:      "nil states",
			names:     []string{"first"},
			states:    nil,
			wantMatch: "touched(https://example.com/): empty states",
		},
		{
			name:      "empty states",
			names:     []string{"first"},
			states:    []string{},
			wantMatch: "touched(https://example.com/): empty states",
		},
		{
			name:      "two missing probes",
			names:     []string{"ghost", "first", "shade"},
			states:    []string{"hover"},
			wantMatch: "no probe [ghost shade] in https://example.com/'s spec",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotPanic string
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						gotPanic = fmt.Sprint(recovered)
					}
				}()
				touched(base, tc.names, tc.states)
			}()
			if gotPanic == "" {
				t.Errorf("got no panic, want panic containing %q", tc.wantMatch)
				return
			}
			if gotPanic != tc.wantMatch {
				t.Errorf("got panic %q, want %q", gotPanic, tc.wantMatch)
			}
		})
	}
}

func TestPickGivesTheNamedProbesInTheProbesOrder(t *testing.T) {
	probes := []pagespec.Probe{
		{Name: "alpha"},
		{Name: "beta"},
		{Name: "gamma"},
	}

	got := pick(probes, "gamma", "alpha")
	wantNames := []string{"alpha", "gamma"}
	gotNames := make([]string, len(got))
	for i, probe := range got {
		gotNames[i] = probe.Name
	}
	if !slices.Equal(gotNames, wantNames) {
		t.Errorf("got probe order %v, want %v", gotNames, wantNames)
	}
}

func TestPickPanicsNamingEachProbeItLacks(t *testing.T) {
	probes := []pagespec.Probe{
		{Name: "alpha"},
	}

	var gotPanic string
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				gotPanic = fmt.Sprint(recovered)
			}
		}()
		pick(probes, "missing-probe", "alpha", "another")
	}()
	if want := "pick: no probe [missing-probe another]"; gotPanic != want {
		t.Errorf("pick(alpha; missing-probe, alpha, another) panicked with %q, want %q", gotPanic, want)
	}
}
