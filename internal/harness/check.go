package harness

import (
	"errors"
	"fmt"
	"strings"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/reference"
	asc "github.com/at-least/ciderui/reference/asc/results"
)

const (
	defaultWidth  = 1200
	defaultHeight = 800
)

type propWant struct {
	prop string
	name string
	want string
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

// rewriting golden.json from some cases would drop the others' values
func validateRun(part string, cases []Case, recording bool, runFilter string) error {
	if recording && runFilter != "" {
		return errors.New("UPDATE_GOLDEN=1 runs every case: drop -run")
	}
	for _, testCase := range cases {
		for _, chk := range testCase.Checks {
			sources := 0
			for _, active := range []bool{chk.Apple != nil, chk.ASC != nil, len(chk.TB) > 0, chk.Golden != ""} {
				if active {
					sources++
				}
			}
			if sources != 1 {
				return fmt.Errorf("%s %s: %s: a check is one of apple, asc, tb or golden", part, testCase.Name, chk.Target)
			}
			if chk.On != "" && len(chk.State) == 0 {
				return fmt.Errorf("%s %s: %s: %w", part, testCase.Name, chk.Target, browser.ErrOnNeedsState)
			}
		}
	}
	return nil
}

func caseViewport(testCase Case) ([]int, int) {
	widths := testCase.Widths
	if len(widths) == 0 {
		widths = reference.Widths
	}
	height := testCase.Height
	if height == 0 {
		height = defaultHeight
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

// App Store Connect's probes were read at 1920px: a value that does not move
// with the window's width (a console part's own sizes)
func resolveASC(label string, chk Check) ([]propWant, error) {
	probe := chk.ASC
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
