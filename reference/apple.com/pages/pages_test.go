package pages

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/pagespec"
	"github.com/at-least/ciderui/reference/apple.com/results"
)

// TestSpecs holds the registry to the records: every spec builds (touched and pick panic on
// a name their base lacks) and has its record in results/, and every record its spec.
func TestSpecs(t *testing.T) {
	for name, build := range Specs {
		func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					t.Errorf("%s: %v", name, recovered)
				}
			}()
			if spec := build(); spec.URL == "" || len(spec.Probes) == 0 {
				t.Errorf("%s: no url or no probes", name)
			}
		}()
		if _, ok := results.Pages[name]; !ok {
			t.Errorf("%s: no record in results/", name)
		}
	}
	// @invariant: a record no spec reads again is a probe nobody can rerun
	for name := range results.Pages {
		if _, ok := Specs[name]; !ok {
			t.Errorf("results/%s.go: no spec in Specs", name)
		}
	}
}

func TestTouched(t *testing.T) {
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
	if len(got.Probes[2].States) != 0 {
		t.Errorf("got active-only.States = %v, want empty", got.Probes[2].States)
	}
}

func TestTouchedPanics(t *testing.T) {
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
			wantMatch: "empty states",
		},
		{
			name:      "empty states",
			names:     []string{"first"},
			states:    []string{},
			wantMatch: "empty states",
		},
		{
			name:      "missing probe",
			names:     []string{"first", "ghost"},
			states:    []string{"hover"},
			wantMatch: "ghost",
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
			if !strings.Contains(gotPanic, tc.wantMatch) {
				t.Errorf("got panic %q, want substring %q", gotPanic, tc.wantMatch)
			}
		})
	}
}

func TestPick(t *testing.T) {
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

func TestPickPanicsOnMissing(t *testing.T) {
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
		pick(probes, "alpha", "missing-probe")
	}()
	if gotPanic == "" {
		t.Errorf("got no panic, want panic naming missing-probe")
		return
	}
	if !strings.Contains(gotPanic, "missing-probe") {
		t.Errorf("got panic %q, want substring %q", gotPanic, "missing-probe")
	}
}
