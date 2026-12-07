package harness

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/reference"
)

// one check of each source a case holds, as validateRun takes them
func sourcedChecks() []Check {
	return []Check{
		{Target: ".cui-btn", Props: []string{"color"}, Apple: &Apple{Page: reference.Page{Name: "home"}, Probe: "cta"}},
		{Target: ".cui-btn", Props: []string{"height"}, ASC: &ASC{Page: reference.SignedInPage{Name: "menu"}, Probe: "item"}},
		{Target: ".cui-btn", Props: []string{"outline-width"}, TB: []string{"border-focus-brand-width"}},
		{Target: ".cui-btn", Props: []string{"display"}, State: []string{"hover"}, On: ".cui-row", Golden: "kit layout"},
	}
}

// apple.com's home page as its probes recorded it: cta at two widths, hovered at one
func appleHome() reference.Page {
	return reference.Page{
		Name: "home",
		Widths: []reference.Width{
			{
				Width: 390,
				Probes: []reference.Probe{{
					Name:   "cta",
					Styles: []reference.Style{{Name: "font-size", Text: "14px"}},
				}},
			},
			{
				Width: 1200,
				Probes: []reference.Probe{{
					Name: "cta",
					Styles: []reference.Style{
						{Name: "font-size", Text: "17px"},
						{Name: "padding-left", Text: "21px"},
					},
					States: []reference.State{{
						Name:   "hover",
						Styles: []reference.Style{{Name: "background-color", Text: "rgb(0, 119, 237)"}},
					}},
				}},
			},
		},
	}
}

// App Store Connect's hover menu as its probes recorded it
func ascMenu() reference.SignedInPage {
	return reference.SignedInPage{
		Name: "hover-menu",
		Probes: []reference.SignedInProbe{{
			Name:   "menu.item",
			Styles: []reference.Style{{Name: "color", Text: "rgb(0, 0, 0)"}},
			Box:    &reference.Box{Width: 225.5, Height: 36},
		}},
	}
}

func TestValidateRunTakesACheckWithOneSource(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		recording bool
		runFilter string
	}{
		{name: "verifying"},
		{name: "recording", recording: true},
		{name: "verifying under -run", runFilter: "TestCases/default"},
	} {
		if err := validateRun("btn", []Case{{Name: "default", Checks: sourcedChecks()}}, tc.recording, tc.runFilter); err != nil {
			t.Errorf("validateRun(one check of each source, %s) = %v, want nil", tc.name, err)
		}
	}
}

// rewriting golden.json from some cases would drop the others' values
func TestValidateRunRefusesWhatWouldSpoilTheRecord(t *testing.T) {
	t.Parallel()
	oneSource := "btn default: .cui-btn: a check is one of apple, asc, tb or golden"
	for _, tc := range []struct {
		name      string
		checks    []Check
		recording bool
		runFilter string
		want      string
		// refused: the line wraps browser.ErrOnNeedsState
		refused bool
	}{
		{
			name:      "recording under -run",
			checks:    sourcedChecks(),
			recording: true,
			runFilter: "TestCases/default",
			want:      "UPDATE_GOLDEN=1 runs every case: drop -run",
		},
		{
			name:   "no source",
			checks: []Check{{Target: ".cui-btn", Props: []string{"color"}}},
			want:   oneSource,
		},
		{
			name:   "apple and golden",
			checks: []Check{{Target: ".cui-btn", Props: []string{"color"}, Apple: &Apple{Page: reference.Page{Name: "home"}, Probe: "cta"}, Golden: "both"}},
			want:   oneSource,
		},
		{
			name:   "asc and tb",
			checks: []Check{{Target: ".cui-btn", Props: []string{"color"}, ASC: &ASC{Page: reference.SignedInPage{Name: "menu"}, Probe: "item"}, TB: []string{"border-rule-color"}}},
			want:   oneSource,
		},
		{
			name:    "on without state",
			checks:  []Check{{Target: ".cui-btn", Props: []string{"color"}, On: ".cui-row", Golden: "kit"}},
			want:    "btn default: .cui-btn: on needs a state (on is where the state is forced)",
			refused: true,
		},
	} {
		err := validateRun("btn", []Case{{Name: "default", Checks: tc.checks}}, tc.recording, tc.runFilter)
		if err == nil || err.Error() != tc.want || errors.Is(err, browser.ErrOnNeedsState) != tc.refused {
			t.Errorf("validateRun(%s) = %v (%t ErrOnNeedsState), want %q (%t)", tc.name, err, errors.Is(err, browser.ErrOnNeedsState), tc.want, tc.refused)
		}
	}
}

func TestCaseViewportDefaultsToTheReferenceWidthsAnd800px(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		testCase   Case
		wantWidths []int
		wantHeight int
	}{
		{name: "no widths nor height", testCase: Case{Name: "default"}, wantWidths: []int{1200, 900, 390}, wantHeight: 800},
		{name: "widths and height", testCase: Case{Name: "wide", Widths: []int{1600, 390}, Height: 640}, wantWidths: []int{1600, 390}, wantHeight: 640},
	} {
		widths, height := caseViewport(tc.testCase)
		if !slices.Equal(widths, tc.wantWidths) || height != tc.wantHeight {
			t.Errorf("caseViewport(%s) = (%v, %d), want (%v, %d)", tc.name, widths, height, tc.wantWidths, tc.wantHeight)
		}
	}
}

func TestCheckLabelNamesTheCaseTargetPseudoStatesAndWidth(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		caseName  string
		chk       Check
		width     int
		wantLabel string
	}{
		{
			name:      "a target",
			caseName:  "default",
			chk:       Check{Target: ".cui-btn"},
			width:     1200,
			wantLabel: "btn default: .cui-btn at 1200px",
		},
		{
			name:      "a pseudo element",
			caseName:  "touch target",
			chk:       Check{Target: ".cui-btn:not([data-size])", Pseudo: "::after"},
			width:     390,
			wantLabel: "btn touch target: .cui-btn:not([data-size])::after at 390px",
		},
		{
			name:      "two states",
			caseName:  "fields",
			chk:       Check{Target: "#project", State: []string{"focus", "focus-visible"}},
			width:     1200,
			wantLabel: "btn fields: #project:focus,focus-visible at 1200px",
		},
	} {
		if got := checkLabel("btn", tc.caseName, tc.chk, tc.width); got != tc.wantLabel {
			t.Errorf("checkLabel(%s) = %q, want %q", tc.name, got, tc.wantLabel)
		}
	}
}

// On names where CDP forces the state without altering a golden key
func TestGoldenKeyNamesTheCaseTargetPseudoStatesWidthAndProp(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		caseName string
		chk      Check
		width    int
		prop     string
		wantKey  string
	}{
		{
			name:     "a target",
			caseName: "default",
			chk:      Check{Target: ".cui-btn"},
			width:    1200,
			prop:     "display",
			wantKey:  "default | .cui-btn | 1200 | display",
		},
		{
			name:     "a pseudo element",
			caseName: "touch target",
			chk:      Check{Target: ".cui-btn:not([data-size])", Pseudo: "::after"},
			width:    390,
			prop:     "height",
			wantKey:  "touch target | .cui-btn:not([data-size])::after | 390 | height",
		},
		{
			name:     "two states",
			caseName: "fields",
			chk:      Check{Target: "#project", State: []string{"focus", "focus-visible"}},
			width:    1200,
			prop:     "outline-offset",
			wantKey:  "fields | #project:focus,focus-visible | 1200 | outline-offset",
		},
		{
			name:     "a state forced on another element",
			caseName: "strip hovered",
			chk:      Check{Target: ".cui-tip", State: []string{"focus-visible"}, On: ".cui-item"},
			width:    900,
			prop:     "visibility",
			wantKey:  "strip hovered | .cui-tip:focus-visible | 900 | visibility",
		},
	} {
		if got := goldenKey(tc.caseName, tc.chk, tc.width, tc.prop); got != tc.wantKey {
			t.Errorf("goldenKey(%s) = %q, want %q", tc.name, got, tc.wantKey)
		}
	}
}

func TestResolveAppleReadsEachPropFromTheProbe(t *testing.T) {
	t.Parallel()
	label := "btn wide: .cui-btn at %dpx"
	for _, tc := range []struct {
		name  string
		chk   Check
		width int
		want  []propWant
	}{
		{
			name: "a width mapped and a prop renamed",
			chk: Check{Target: ".cui-btn", Props: []string{"font-size", "margin-left"}, Apple: &Apple{
				Page:  appleHome(),
				Probe: "cta",
				At:    map[int]int{1600: 1200},
				As:    map[string]string{"margin-left": "padding-left"},
			}},
			width: 1600,
			want: []propWant{
				{prop: "font-size", name: "btn wide: .cui-btn at 1600px font-size is apple.com's home:cta font-size at 1200px", want: "17px"},
				{prop: "margin-left", name: "btn wide: .cui-btn at 1600px margin-left is apple.com's home:cta padding-left at 1200px", want: "21px"},
			},
		},
		{
			name:  "a width not mapped reads its own",
			chk:   Check{Target: ".cui-btn", Props: []string{"font-size"}, Apple: &Apple{Page: appleHome(), Probe: "cta", At: map[int]int{1600: 1200}}},
			width: 390,
			want:  []propWant{{prop: "font-size", name: "btn wide: .cui-btn at 390px font-size is apple.com's home:cta font-size at 390px", want: "14px"}},
		},
		{
			name:  "a state's value",
			chk:   Check{Target: ".cui-btn", Props: []string{"background-color"}, Apple: AppleProbe(appleHome(), "cta", "hover")},
			width: 1200,
			want:  []propWant{{prop: "background-color", name: "btn wide: .cui-btn at 1200px background-color is apple.com's home:cta:hover background-color at 1200px", want: "rgb(0, 119, 237)"}},
		},
	} {
		got, err := resolveApple(fmt.Sprintf(label, tc.width), tc.chk, tc.width)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("resolveApple(%s) = (%+v, %v), want (%+v, nil)", tc.name, got, err, tc.want)
		}
	}
}

func TestResolveAppleRefusesAWidth(t *testing.T) {
	t.Parallel()
	for _, prop := range []string{"width", "box-width"} {
		_, err := resolveApple("btn default: .cui-btn at 1200px", Check{Target: ".cui-btn", Props: []string{prop}, Apple: AppleProbe(appleHome(), "cta")}, 1200)
		want := fmt.Sprintf("btn default: .cui-btn at 1200px: an apple.com check reads no width (%s)", prop)
		if err == nil || err.Error() != want {
			t.Errorf("resolveApple(%s) = %v, want %q", prop, err, want)
		}
	}
}

func TestResolveAppleGivesTheReferencesErrorForAProbeItLacks(t *testing.T) {
	t.Parallel()
	if _, err := resolveApple("btn default: .cui-btn at 1200px", Check{Target: ".cui-btn", Props: []string{"color"}, Apple: AppleProbe(appleHome(), "missing")}, 1200); err == nil {
		t.Errorf("resolveApple(probe missing) = nil, want the reference's error")
	}
}

func TestResolveASCReadsEachPropFromTheProbe(t *testing.T) {
	t.Parallel()
	label := "console-menu default: .cui-console-menu-item at 1200px"
	chk := Check{Target: ".cui-console-menu-item", Props: []string{"color", "box-height"}, ASC: ASCProbe(ascMenu(), "menu.item")}
	got, err := resolveASC(label, chk)
	want := []propWant{
		{prop: "color", name: label + " color is App Store Connect's hover-menu:menu.item color", want: "rgb(0, 0, 0)"},
		{prop: "box-height", name: label + " box-height is App Store Connect's hover-menu:menu.item box-height", want: "36px"},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("resolveASC(menu.item) = (%+v, %v), want (%+v, nil)", got, err, want)
	}
}

func TestResolveASCRefusesAWidth(t *testing.T) {
	t.Parallel()
	label := "console-menu default: .cui-console-menu-item at 1200px"
	for _, prop := range []string{"width", "box-width"} {
		_, err := resolveASC(label, Check{Target: ".cui-console-menu-item", Props: []string{prop}, ASC: ASCProbe(ascMenu(), "menu.item")})
		want := fmt.Sprintf("%s: an asc check reads no width (%s)", label, prop)
		if err == nil || err.Error() != want {
			t.Errorf("resolveASC(%s) = %v, want %q", prop, err, want)
		}
	}
}

func TestResolveASCGivesTheReferencesErrorForAProbeItLacks(t *testing.T) {
	t.Parallel()
	if _, err := resolveASC("console-menu default: .cui-console-menu-item at 1200px", Check{Target: ".cui-console-menu-item", Props: []string{"color"}, ASC: ASCProbe(ascMenu(), "unknown")}); err == nil {
		t.Errorf("resolveASC(probe unknown) = nil, want the reference's error")
	}
}

// the harness's box reads (internal/browser) are lengths: a token for one is read on a block probe as
// height or width
func TestTBCSSPropReadsABoxAsALength(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		prop string
		want string
	}{
		{prop: "box-height", want: "height"},
		{prop: "box-width", want: "width"},
		{prop: "box-top", want: "width"},
		{prop: "box-left", want: "width"},
		{prop: "box-right", want: "width"},
		{prop: "box-x", want: "width"},
		{prop: "box-y", want: "width"},
		{prop: "outline-width", want: "outline-width"},
		{prop: "color", want: "color"},
	} {
		if got := tbCSSProp(tc.prop); got != tc.want {
			t.Errorf("tbCSSProp(%q) = %q, want %q", tc.prop, got, tc.want)
		}
	}
}

func TestPlanTBReadsEachPropsToken(t *testing.T) {
	t.Parallel()
	label := "console-btn default: .cui-console-btn at 1200px"
	chk := Check{Target: ".cui-console-btn", Props: []string{"box-height", "box-x", "outline-style"}, TB: []string{"border-focus-brand-width", "border-rule-width", "border-focus-brand-style"}}
	got, err := planTB(label, chk)
	want := []tbQuery{
		{prop: "box-height", cssProp: "height", value: "3px", name: label + " box-height is App Store Connect's --tb-border-focus-brand-width"},
		{prop: "box-x", cssProp: "width", value: "0.5px", name: label + " box-x is App Store Connect's --tb-border-rule-width"},
		{prop: "outline-style", cssProp: "outline-style", value: "solid", name: label + " outline-style is App Store Connect's --tb-border-focus-brand-style"},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("planTB(three props, three tokens) = (%+v, %v), want (%+v, nil)", got, err, want)
	}
}

func TestPlanTBRefusesANumberOfTokensOtherThanItsProps(t *testing.T) {
	t.Parallel()
	label := "console-btn default: .cui-console-btn at 1200px"
	want := label + ": tb names a token for each of props"
	for _, tc := range []struct {
		name   string
		props  []string
		tokens []string
	}{
		{name: "more props than tokens", props: []string{"outline-width", "outline-style"}, tokens: []string{"border-focus-brand-width"}},
		{name: "more tokens than props", props: []string{"outline-width"}, tokens: []string{"border-focus-brand-width", "border-rule-width"}},
	} {
		_, err := planTB(label, Check{Target: ".cui-console-btn", Props: tc.props, TB: tc.tokens})
		if err == nil || err.Error() != want {
			t.Errorf("planTB(%s) = %v, want %q", tc.name, err, want)
		}
	}
}

func TestPlanTBGivesTheTokensErrorForANameItLacks(t *testing.T) {
	t.Parallel()
	if _, err := planTB("console-btn default: .cui-console-btn at 1200px", Check{Target: ".cui-console-btn", Props: []string{"color"}, TB: []string{"nonexistent-token-name"}}); err == nil {
		t.Errorf("planTB(token nonexistent-token-name) = nil, want the tokens' error")
	}
}
