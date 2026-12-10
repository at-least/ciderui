package harness

import (
	"fmt"
	"strings"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/reference"
	asc "github.com/at-least/ciderui/reference/asc/results"
)

// one value a check reads, and what it is held to: a reference's value, or the record's under key, held for reason
type propWant struct {
	prop   string
	name   string
	want   string
	key    string
	reason string
}

type tbQuery struct {
	prop    string
	cssProp string
	value   string
	name    string
}

// fonts.css is imported before the parts: without it the image's Chromium falls back to Arial.
func kitSheet(parts []kit.Part) kit.Sheet {
	imports := make([]string, 0, 2+len(parts))
	imports = append(imports, `@import "fonts.css";`, `@import "index.css";`)
	for _, part := range parts {
		imports = append(imports, fmt.Sprintf(`@import "%s/%s.css";`, part.Dir, part.Name))
	}
	return kit.Sheet{
		CSS:     strings.Join(imports, "\n"),
		Classes: "",
		Sources: []string{"components"},
	}
}

// a case's reads, every wanted value resolved before any browser opens
type casePlan struct {
	testCase Case
	skip     string // Safari's reason the case is left to Chromium
	forced   int    // the check-reads Safari passes over, each forcing a state
	steps    []step
}

type step struct {
	width  int
	checks []checkAt
}

type checkAt struct {
	chk    Check
	wants  []propWant
	tokens []tbQuery
}

// a name keys a case's values in the record, where two cases of one name would share them
func planCases(part string, cases []Case, safari bool) ([]casePlan, error) {
	plans := make([]casePlan, 0, len(cases))
	named := map[string]bool{}
	for _, testCase := range cases {
		if named[testCase.Name] {
			return nil, fmt.Errorf("%s: two cases are named %q: a case's name keys its values in the record", part, testCase.Name)
		}
		named[testCase.Name] = true
		plan, err := planCase(part, testCase, safari)
		if err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}
	return plans, nil
}

// Safari's round passes over a check that forces a state, which only the DevTools protocol does
func planCase(part string, testCase Case, safari bool) (casePlan, error) {
	plan := casePlan{testCase: testCase}
	if safari {
		plan.skip = leftToChromium(testCase)
	}
	for _, chk := range testCase.Checks {
		sources := 0
		for _, active := range []bool{chk.Apple != nil, chk.ASC != nil, len(chk.TB) > 0, chk.Golden != ""} {
			if active {
				sources++
			}
		}
		if sources != 1 {
			return casePlan{}, fmt.Errorf("%s %s: %s: a check is one of apple, asc, tb or golden", part, testCase.Name, chk.Target)
		}
		if chk.On != "" && len(chk.State) == 0 {
			return casePlan{}, fmt.Errorf("%s %s: %s: %w", part, testCase.Name, chk.Target, browser.ErrOnNeedsState)
		}
	}
	widths, _ := caseViewport(testCase)
	for _, width := range widths {
		at := step{width: width}
		for _, chk := range testCase.Checks {
			planned, err := planCheck(part, testCase.Name, chk, width)
			if err != nil {
				return casePlan{}, err
			}
			if safari && len(chk.State) > 0 {
				plan.forced++
				continue
			}
			at.checks = append(at.checks, planned)
		}
		plan.steps = append(plan.steps, at)
	}
	// a case left to Chromium is planned for its refusals alone: Safari reads none of it
	if plan.skip != "" {
		return casePlan{testCase: testCase, skip: plan.skip}, nil
	}
	return plan, nil
}

func planCheck(part, caseName string, chk Check, width int) (checkAt, error) {
	label := checkLabel(part, caseName, chk, width)
	planned := checkAt{chk: chk}
	var err error
	switch {
	case chk.Apple != nil:
		planned.wants, err = resolveApple(label, chk, width)
	case chk.ASC != nil:
		planned.wants, err = resolveASC(label, chk, width)
	case len(chk.TB) > 0:
		planned.tokens, err = planTB(label, chk)
	default:
		for _, prop := range chk.Props {
			planned.wants = append(planned.wants, propWant{prop: prop, name: label + " " + prop, key: goldenKey(caseName, chk, width, prop), reason: chk.Golden})
		}
	}
	return planned, err
}

func caseViewport(testCase Case) ([]int, int) {
	widths := testCase.Widths
	if len(widths) == 0 {
		widths = reference.Widths
	}
	height := testCase.Height
	if height == 0 {
		height = browser.DefaultHeight
	}
	return widths, height
}

func stateSuffix(state []string) string {
	if len(state) == 0 {
		return ""
	}
	return ":" + strings.Join(state, ",")
}

func checkLabel(part, caseName string, chk Check, width int) string {
	return fmt.Sprintf("%s %s: %s%s%s at %dpx", part, caseName, chk.Target, chk.Pseudo, stateSuffix(chk.State), width)
}

func goldenKey(caseName string, chk Check, width int, prop string) string {
	return fmt.Sprintf("%s | %s%s%s | %d | %s", caseName, chk.Target, chk.Pseudo, stateSuffix(chk.State), width, prop)
}

// apple.com and App Store Connect drew SF while ciderui draws Inter here, so a
// width is the text's and cannot match across fonts
func isWidthProp(prop string) bool {
	return prop == "width" || prop == "box-width"
}

func resolveApple(label string, chk Check, width int) ([]propWant, error) {
	apple := chk.Apple
	refWidth := width
	if mappedWidth, ok := apple.At[width]; ok {
		refWidth = mappedWidth
	}
	appleState := ""
	if apple.State != "" {
		appleState = ":" + apple.State
	}
	wants := make([]propWant, 0, len(chk.Props))
	for _, prop := range chk.Props {
		if isWidthProp(prop) {
			return nil, fmt.Errorf("%s: an apple.com check reads no width (%s)", label, prop)
		}
		theirs := prop
		if mappedProp, ok := apple.As[prop]; ok {
			theirs = mappedProp
		}
		want, err := apple.Page.Value(apple.Probe, refWidth, theirs)
		if apple.State != "" {
			want, err = apple.Page.StateValue(apple.Probe, refWidth, apple.State, theirs)
		}
		if err != nil {
			return nil, err
		}
		wants = append(wants, propWant{
			prop: prop,
			name: fmt.Sprintf("%s %s is apple.com's %s:%s%s %s at %dpx", label, prop, apple.Page.Name, apple.Probe, appleState, theirs, refWidth),
			want: want,
		})
	}
	return wants, nil
}

// consoleStep is the console's one width that changes a part's layout, the toolkit's (decision 20)
const consoleStep = 640

// an App Store Connect probe read at a desktop's width holds at every width, a value that does not move
// with the window's (a console part's own sizes); one read below the console's step is a phone's layout,
// which the console draws below it alone. No box width, which moves with the window
func resolveASC(label string, chk Check, width int) ([]propWant, error) {
	probe := chk.ASC
	if read := int(probe.Page.Window.Width); read < consoleStep && width >= consoleStep {
		return nil, fmt.Errorf("%s: %s was read in a window %dpx wide, a phone's layout, which the console draws below %dpx alone", label, probe.Page.Name, read, consoleStep)
	}
	wants := make([]propWant, 0, len(chk.Props))
	for _, prop := range chk.Props {
		if isWidthProp(prop) {
			return nil, fmt.Errorf("%s: an asc check reads no width (%s)", label, prop)
		}
		want, err := probe.Page.Value(probe.Probe, prop)
		if err != nil {
			return nil, err
		}
		wants = append(wants, propWant{
			prop: prop,
			name: fmt.Sprintf("%s %s is App Store Connect's %s:%s %s", label, prop, probe.Page.Name, probe.Probe, prop),
			want: want,
		})
	}
	return wants, nil
}

// the harness's box reads (internal/browser) are lengths: a token for one is
// read on a block probe as height or width
func tbCSSProp(prop string) string {
	switch prop {
	case "box-height":
		return "height"
	case "box-width", "box-top", "box-left", "box-right", "box-x", "box-y":
		return "width"
	default:
		return prop
	}
}

func planTB(label string, chk Check) ([]tbQuery, error) {
	if len(chk.TB) != len(chk.Props) {
		return nil, fmt.Errorf("%s: tb names a token for each of props", label)
	}
	queries := make([]tbQuery, len(chk.Props))
	for i, prop := range chk.Props {
		tokenName := chk.TB[i]
		val, err := asc.Tokens.Token(tokenName)
		if err != nil {
			return nil, err
		}
		queries[i] = tbQuery{
			prop:    prop,
			cssProp: tbCSSProp(prop),
			value:   val,
			name:    fmt.Sprintf("%s %s is App Store Connect's --tb-%s", label, prop, tokenName),
		}
	}
	return queries, nil
}
