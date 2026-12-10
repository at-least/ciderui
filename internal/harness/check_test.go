package harness

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/reference"
)

func sourcedChecks() []Check {
	return []Check{
		{Target: ".cui-btn", Props: []string{"font-size"}, Apple: &Apple{Page: appleHome(), Probe: "cta"}},
		{Target: ".cui-btn", Props: []string{"color"}, ASC: &ASC{Page: ascMenu(), Probe: "menu.item"}},
		{Target: ".cui-btn", Props: []string{"outline-width"}, TB: []string{"border-focus-brand-width"}},
		{Target: ".cui-btn", Props: []string{"display"}, State: []string{"hover"}, On: ".cui-row", Golden: "kit layout"},
	}
}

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

func ascMenu() reference.SignedInPage {
	return reference.SignedInPage{
		Name:   "hover-menu",
		Window: reference.Window{Width: 1920, Height: 907, PixelRatio: 2},
		Probes: []reference.SignedInProbe{{
			Name:   "menu.item",
			Styles: []reference.Style{{Name: "color", Text: "rgb(0, 0, 0)"}},
			Box:    &reference.Box{Width: 225.5, Height: 36},
		}},
	}
}

func TestPlanCasesTakesACheckWithOneSource(t *testing.T) {
	t.Parallel()
	for _, safari := range []bool{false, true} {
		if _, err := planCases("btn", []Case{{Name: "default", Widths: []int{1200}, Checks: sourcedChecks()}}, safari); err != nil {
			t.Errorf("planCases(one check of each source, Safari %t) = %v, want nil", safari, err)
		}
	}
}

func TestPlanCasesRefusesWhatNoBrowserCouldRead(t *testing.T) {
	t.Parallel()
	oneSource := "btn default: .cui-btn: a check is one of apple, asc, tb or golden"
	for _, tc := range []struct {
		name    string
		checks  []Check
		want    string
		refused bool
	}{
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
		{
			name:   "an apple.com check reading a width",
			checks: []Check{{Target: ".cui-btn", Props: []string{"width"}, Apple: &Apple{Page: appleHome(), Probe: "cta"}}},
			want:   "btn default: .cui-btn at 1200px: an apple.com check reads no width (width)",
		},
		{
			name:   "an asc check reading a width",
			checks: []Check{{Target: ".cui-btn", Props: []string{"box-width"}, ASC: &ASC{Page: ascMenu(), Probe: "menu.item"}}},
			want:   "btn default: .cui-btn at 1200px: an asc check reads no width (box-width)",
		},
		{
			name:   "fewer tokens than props",
			checks: []Check{{Target: ".cui-btn", Props: []string{"outline-width", "outline-style"}, TB: []string{"border-focus-brand-width"}}},
			want:   "btn default: .cui-btn at 1200px: tb names a token for each of props",
		},
	} {
		_, err := planCases("btn", []Case{{Name: "default", Widths: []int{1200}, Checks: tc.checks}}, false)
		if err == nil || err.Error() != tc.want || errors.Is(err, browser.ErrOnNeedsState) != tc.refused {
			t.Errorf("planCases(%s) = %v (%t ErrOnNeedsState), want %q (%t)", tc.name, err, errors.Is(err, browser.ErrOnNeedsState), tc.want, tc.refused)
		}
	}
}

func TestPlanCasesRefusesTwoCasesOfOneName(t *testing.T) {
	t.Parallel()
	golden := []Check{{Target: ".cui-btn", Props: []string{"color"}, Golden: "kit"}}
	_, err := planCases("btn", []Case{{Name: "default", Checks: golden}, {Name: "wide", Checks: golden}, {Name: "default", Checks: golden}}, false)
	want := `btn: two cases are named "default": a case's name keys its values in the record`
	if err == nil || err.Error() != want {
		t.Errorf("planCases(default, wide, default) = %v, want %q", err, want)
	}
}

// a probe the reference lacks is refused at a width the case reads alone, before any browser opens
func TestPlanCaseResolvesEveryWidthsWantsBeforeItRuns(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-btn", Props: []string{"font-size"}, Apple: &Apple{Page: appleHome(), Probe: "cta"}}
	plan, err := planCase("btn", Case{Name: "default", Widths: []int{1200, 390}, Checks: []Check{chk}}, false)
	if err != nil {
		t.Fatalf("planCase(font-size at 1200 and 390): %v", err)
	}
	var wants []string
	for _, at := range plan.steps {
		for _, planned := range at.checks {
			for _, want := range planned.wants {
				wants = append(wants, fmt.Sprintf("%d %s", at.width, want.want))
			}
		}
	}
	if want := []string{"1200 17px", "390 14px"}; !slices.Equal(wants, want) {
		t.Errorf("planCase(font-size at 1200 and 390) wants %q, want %q", wants, want)
	}
	if _, err := planCase("btn", Case{Name: "default", Widths: []int{1200, 900}, Checks: []Check{chk}}, false); err == nil {
		t.Errorf("planCase(font-size at 900, a width home:cta was not read at) = nil, want the reference's error")
	}
}

func TestPlanCaseLeavesToChromiumUnderSafariAlone(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		testCase   Case
		safari     bool
		wantSkip   string
		wantForced int
		wantReads  int
	}{
		{name: "a touch case in Chromium", testCase: Case{Name: "touch", Touch: true, Widths: []int{390}}, wantSkip: ""},
		{name: "a touch case in Safari", testCase: Case{Name: "touch", Touch: true, Widths: []int{390}}, safari: true, wantSkip: "emulation"},
		{name: "a clicking case in Safari", testCase: Case{Name: "menu", Click: []string{"button"}, Widths: []int{390}}, safari: true, wantSkip: "input"},
		{name: "a hover check in Chromium", testCase: hoverCase(), wantReads: 4},
		{name: "a hover check in Safari", testCase: hoverCase(), safari: true, wantForced: 2, wantReads: 2},
		{name: "a clicking case with a hover check in Safari", testCase: Case{Name: "menu", Click: []string{"button"}, Widths: []int{390}, Checks: hoverCase().Checks}, safari: true, wantSkip: "input"},
	} {
		plan, err := planCase("btn", tc.testCase, tc.safari)
		reads := 0
		for _, at := range plan.steps {
			reads += len(at.checks)
		}
		if err != nil || plan.skip != tc.wantSkip || plan.forced != tc.wantForced || reads != tc.wantReads {
			t.Errorf("planCase(%s) = (skip %q, %d forced, %d reads, %v), want (skip %q, %d forced, %d reads, nil)", tc.name, plan.skip, plan.forced, reads, err, tc.wantSkip, tc.wantForced, tc.wantReads)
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
			caseName: "tip hovered",
			chk:      Check{Target: ".cui-tip", State: []string{"focus-visible"}, On: ".cui-item"},
			width:    900,
			prop:     "visibility",
			wantKey:  "tip hovered | .cui-tip:focus-visible | 900 | visibility",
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
			chk:   Check{Target: ".cui-btn", Props: []string{"background-color"}, Apple: &Apple{Page: appleHome(), Probe: "cta", State: "hover"}},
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
		_, err := resolveApple("btn default: .cui-btn at 1200px", Check{Target: ".cui-btn", Props: []string{prop}, Apple: &Apple{Page: appleHome(), Probe: "cta"}}, 1200)
		want := fmt.Sprintf("btn default: .cui-btn at 1200px: an apple.com check reads no width (%s)", prop)
		if err == nil || err.Error() != want {
			t.Errorf("resolveApple(%s) = %v, want %q", prop, err, want)
		}
	}
}

func TestResolveAppleGivesTheReferencesErrorForAProbeItLacks(t *testing.T) {
	t.Parallel()
	if _, err := resolveApple("btn default: .cui-btn at 1200px", Check{Target: ".cui-btn", Props: []string{"color"}, Apple: &Apple{Page: appleHome(), Probe: "missing"}}, 1200); err == nil {
		t.Errorf("resolveApple(probe missing) = nil, want the reference's error")
	}
}

func TestResolveASCReadsEachPropFromTheProbe(t *testing.T) {
	t.Parallel()
	label := "console-menu default: .cui-console-menu-item at 1200px"
	chk := Check{Target: ".cui-console-menu-item", Props: []string{"color", "box-height"}, ASC: &ASC{Page: ascMenu(), Probe: "menu.item"}}
	got, err := resolveASC(label, chk, 1200)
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
		_, err := resolveASC(label, Check{Target: ".cui-console-menu-item", Props: []string{prop}, ASC: &ASC{Page: ascMenu(), Probe: "menu.item"}}, 1200)
		want := fmt.Sprintf("%s: an asc check reads no width (%s)", label, prop)
		if err == nil || err.Error() != want {
			t.Errorf("resolveASC(%s) = %v, want %q", prop, err, want)
		}
	}
}

func TestResolveASCRefusesARecordOfAPhonesWidthFromTheConsolesStep(t *testing.T) {
	t.Parallel()
	narrow := ascMenu()
	narrow.Window.Width = 390
	label := "console-menu default: .cui-console-menu-item at 640px"
	_, err := resolveASC(label, Check{Target: ".cui-console-menu-item", Props: []string{"color"}, ASC: &ASC{Page: narrow, Probe: "menu.item"}}, 640)
	want := label + ": hover-menu was read in a window 390px wide, a phone's layout, which the console draws below 640px alone"
	if err == nil || err.Error() != want {
		t.Errorf("resolveASC(a 390px record at 640px) = %v, want %q", err, want)
	}
	for _, at := range []struct {
		page  reference.SignedInPage
		width int
	}{{narrow, 639}, {ascMenu(), 390}} {
		if _, err := resolveASC(label, Check{Target: ".cui-console-menu-item", Props: []string{"color"}, ASC: &ASC{Page: at.page, Probe: "menu.item"}}, at.width); err != nil {
			t.Errorf("resolveASC(a %.0fpx record at %dpx) = %v, want nil", at.page.Window.Width, at.width, err)
		}
	}
}

func TestResolveASCGivesTheReferencesErrorForAProbeItLacks(t *testing.T) {
	t.Parallel()
	if _, err := resolveASC("console-menu default: .cui-console-menu-item at 1200px", Check{Target: ".cui-console-menu-item", Props: []string{"color"}, ASC: &ASC{Page: ascMenu(), Probe: "unknown"}}, 1200); err == nil {
		t.Errorf("resolveASC(probe unknown) = nil, want the reference's error")
	}
}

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
