package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/probecmd"
)

type popoverFixture struct {
	closed      map[string]any
	opened      map[string]any
	tabbed      map[string]any
	closedAgain map[string]any
	afterEscape map[string]any
	openSample  map[string]any
	closeSample map[string]any
}

// the fixture as the page's JSON reads: written in Go's maps for its cases to change one value each
func (fixture popoverFixture) value() ojson.Object {
	obj, _ := pageJSON(map[string]any{
		"closed":      fixture.closed,
		"opened":      fixture.opened,
		"tabbed":      fixture.tabbed,
		"closedAgain": fixture.closedAgain,
		"afterEscape": fixture.afterEscape,
		"samples":     []any{fixture.openSample, fixture.closeSample},
	}).(ojson.Object)
	return obj
}

func pageJSON(value any) ojson.Value {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	parsed, err := ojson.Parse(raw)
	if err != nil {
		panic(err)
	}
	return parsed
}

func passingPopoverRun() popoverFixture {
	return popoverFixture{
		closed: map[string]any{
			"open":         false,
			"display":      "flex",
			"position":     "static",
			"height":       48.0,
			"rootOverflow": "visible",
		},
		opened: map[string]any{
			"open":         true,
			"position":     "fixed",
			"top":          0.0,
			"height":       900.0,
			"windowHeight": 900.0,
			"rowOpacity":   1.0,
			"rootOverflow": "hidden",
			"focus":        "close",
			"lines": []any{
				[]any{3.5, 3.5, 11.5, 11.5},
				[]any{3.5, 3.5, 11.5, 11.5},
			},
		},
		tabbed: map[string]any{
			"focus": "one",
		},
		closedAgain: map[string]any{
			"open":         false,
			"position":     "static",
			"height":       48.0,
			"rootOverflow": "visible",
			"focus":        "button",
		},
		afterEscape: map[string]any{
			"open":  false,
			"focus": "button",
		},
		openSample: map[string]any{
			"to": "open",
			"frames": []any{
				[]any{1.0, 48.0, 0.0, 0.004},
				[]any{30.0, 200.0, 0.4, 2.5},
				[]any{120.0, 900.0, 1.0, 11.5},
			},
		},
		closeSample: map[string]any{
			"to": "closed",
			"frames": []any{
				[]any{1.0, 48.0, 1.0, nil},
				[]any{16.0, 48.0, 1.0, nil},
			},
		},
	}
}

func TestClaimsOfHoldsAPointersRunToEveryClaim(t *testing.T) {
	got := claimsOf(passingPopoverRun().value(), probe.Playwright)
	want := []probecmd.Claim{
		{Text: "closed, the page shows the list as its row", OK: true},
		{Text: "its button opens it over the window", OK: true},
		{Text: "it grows from the bar: a frame between 48px and the window", OK: true},
		{Text: "its rows come in from transparent", OK: true},
		{Text: "the page is held while it is open", OK: true},
		{Text: "the focus is on its close button", OK: true},
		{Text: "the close button's lines turn from two lines (a frame with a line under 1px tall) into an X, each 11.5 by 11.5 from 3.5, 3.5", OK: true},
		{Text: "Tab goes from the close button to the first link", OK: true},
		{Text: "the close button closes it at once", OK: true},
		{Text: "the focus is back on the button", OK: true},
		{Text: "Escape closes it, the focus back on the button", OK: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("claimsOf(desktop) = %+v, want %+v", got, want)
	}
}

func TestClaimsOfInSafariNamesOptionTab(t *testing.T) {
	got := claimsOf(passingPopoverRun().value(), probe.Safari)
	want := []probecmd.Claim{
		{Text: "closed, the page shows the list as its row", OK: true},
		{Text: "its button opens it over the window", OK: true},
		{Text: "it grows from the bar: a frame between 48px and the window", OK: true},
		{Text: "its rows come in from transparent", OK: true},
		{Text: "the page is held while it is open", OK: true},
		{Text: "the focus is on its close button", OK: true},
		{Text: "the close button's lines turn from two lines (a frame with a line under 1px tall) into an X, each 11.5 by 11.5 from 3.5, 3.5", OK: true},
		{Text: "Option-Tab goes from the close button to the first link", OK: true},
		{Text: "the close button closes it at once", OK: true},
		{Text: "the focus is back on the button", OK: true},
		{Text: "Escape closes it, the focus back on the button", OK: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("claimsOf(safari) = %+v, want %+v", got, want)
	}
}

func TestClaimsOfIOSOmitsTabFocusReturnAndEscape(t *testing.T) {
	input := slices.DeleteFunc(passingPopoverRun().value(), func(member ojson.Member) bool {
		return member.Key == "tabbed" || member.Key == "afterEscape"
	})
	got := claimsOf(input, probe.Simulator)
	want := []probecmd.Claim{
		{Text: "closed, the page shows the list as its row", OK: true},
		{Text: "its button opens it over the window", OK: true},
		{Text: "it grows from the bar: a frame between 48px and the window", OK: true},
		{Text: "its rows come in from transparent", OK: true},
		{Text: "the page is held while it is open", OK: true},
		{Text: "the focus is on its close button", OK: true},
		{Text: "the close button's lines turn from two lines (a frame with a line under 1px tall) into an X, each 11.5 by 11.5 from 3.5, 3.5", OK: true},
		{Text: "the close button closes it at once", OK: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("claimsOf(ios) = %+v, want %+v", got, want)
	}
}

func TestClaimsOfFailsTheOneClaimAStateBreaks(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*popoverFixture)
		wantIdx int
	}{
		{
			name: "open before its button is pressed",
			mutate: func(fixture *popoverFixture) {
				fixture.closed["open"] = true
			},
			wantIdx: 0,
		},
		{
			name: "closed list not a flex row",
			mutate: func(fixture *popoverFixture) {
				fixture.closed["display"] = "block"
			},
			wantIdx: 0,
		},
		{
			name: "closed list out of the page's flow",
			mutate: func(fixture *popoverFixture) {
				fixture.closed["position"] = "fixed"
			},
			wantIdx: 0,
		},
		{
			name: "button did not open it",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["open"] = false
			},
			wantIdx: 1,
		},
		{
			name: "opened not fixed",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["position"] = "absolute"
			},
			wantIdx: 1,
		},
		{
			name: "opened below the window's top",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["top"] = 10.0
			},
			wantIdx: 1,
		},
		{
			name: "first sample not of opening",
			mutate: func(fixture *popoverFixture) {
				fixture.openSample["to"] = "closed"
			},
			wantIdx: 2,
		},
		{
			name: "rows do not end opaque",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["rowOpacity"] = 0.5
			},
			wantIdx: 3,
		},
		{
			name: "root overflow not hidden while open",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["rootOverflow"] = "visible"
			},
			wantIdx: 4,
		},
		{
			name: "root overflow not read after close",
			mutate: func(fixture *popoverFixture) {
				delete(fixture.closedAgain, "rootOverflow")
			},
			wantIdx: 4,
		},
		{
			name: "a line's frames never under 1px tall, the first at exactly 1",
			mutate: func(fixture *popoverFixture) {
				fixture.openSample["frames"] = []any{
					[]any{1.0, 48.0, 0.0, 1.0},
					[]any{30.0, 200.0, 0.4, 2.5},
					[]any{120.0, 900.0, 1.0, 11.5},
				}
			},
			wantIdx: 6,
		},
		{
			name: "a frame with no line and none under 1px tall",
			mutate: func(fixture *popoverFixture) {
				fixture.openSample["frames"] = []any{
					[]any{1.0, 48.0, 0.0, nil},
					[]any{30.0, 200.0, 0.4, 2.5},
				}
			},
			wantIdx: 6,
		},
		{
			name: "close line's start outside tolerance",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["lines"] = []any{
					[]any{4.0, 3.5, 11.5, 11.5},
					[]any{3.5, 3.5, 11.5, 11.5},
				}
			},
			wantIdx: 6,
		},
		{
			name: "close button left it open",
			mutate: func(fixture *popoverFixture) {
				fixture.closedAgain["open"] = true
			},
			wantIdx: 8,
		},
		{
			name: "closed again but still out of the page's flow",
			mutate: func(fixture *popoverFixture) {
				fixture.closedAgain["position"] = "fixed"
			},
			wantIdx: 8,
		},
		{
			name: "closed again taller than the bar",
			mutate: func(fixture *popoverFixture) {
				fixture.closedAgain["height"] = 60.0
			},
			wantIdx: 8,
		},
		{
			name: "second sample not of closing",
			mutate: func(fixture *popoverFixture) {
				fixture.closeSample["to"] = "open"
			},
			wantIdx: 8,
		},
		{
			name: "focus not back on the button after Escape",
			mutate: func(fixture *popoverFixture) {
				fixture.afterEscape["focus"] = "BODY"
			},
			wantIdx: 10,
		},
		{
			name: "closed height not 48",
			mutate: func(fixture *popoverFixture) {
				fixture.closed["height"] = 60.0
			},
			wantIdx: 0,
		},
		{
			name: "opened does not fill window height",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["height"] = 800.0
			},
			wantIdx: 1,
		},
		{
			name: "no growing frame between 48.5 and windowHeight-0.5",
			mutate: func(fixture *popoverFixture) {
				fixture.openSample["frames"] = []any{
					[]any{1.0, 48.0, 0.0, 0.004},
					[]any{120.0, 900.0, 1.0, 11.5},
				}
			},
			wantIdx: 2,
		},
		{
			name: "rows do not start transparent",
			mutate: func(fixture *popoverFixture) {
				fixture.openSample["frames"] = []any{
					[]any{1.0, 48.0, 0.5, 0.004},
					[]any{30.0, 200.0, 0.8, 2.5},
				}
			},
			wantIdx: 3,
		},
		{
			name: "root overflow stays hidden after close",
			mutate: func(fixture *popoverFixture) {
				fixture.closedAgain["rootOverflow"] = "hidden"
			},
			wantIdx: 4,
		},
		{
			name: "initial focus not on close button",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["focus"] = "BODY"
			},
			wantIdx: 5,
		},
		{
			name: "close lines never under 1px tall",
			mutate: func(fixture *popoverFixture) {
				fixture.openSample["frames"] = []any{
					[]any{1.0, 48.0, 0.0, 1.2},
					[]any{30.0, 200.0, 0.4, 2.5},
				}
			},
			wantIdx: 6,
		},
		{
			name: "close lines missing",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["lines"] = nil
			},
			wantIdx: 6,
		},
		{
			name: "close lines wrong length",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["lines"] = []any{
					[]any{3.5, 3.5, 11.5, 11.5},
					[]any{3.5, 3.5, 11.5, 11.5},
					[]any{3.5, 3.5, 11.5, 11.5},
				}
			},
			wantIdx: 6,
		},
		{
			name: "close lines wrong coordinate count",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["lines"] = []any{
					[]any{3.5, 3.5, 11.5},
					[]any{3.5, 3.5, 11.5, 11.5},
				}
			},
			wantIdx: 6,
		},
		{
			name: "close lines outside tolerance",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["lines"] = []any{
					[]any{3.5, 3.5, 11.5, 11.5},
					[]any{3.5, 3.5, 11.5, 11.6},
				}
			},
			wantIdx: 6,
		},
		{
			name: "Tab did not reach first link",
			mutate: func(fixture *popoverFixture) {
				fixture.tabbed["focus"] = "close"
			},
			wantIdx: 7,
		},
		{
			name: "close animation not flat at 48",
			mutate: func(fixture *popoverFixture) {
				fixture.closeSample["frames"] = []any{
					[]any{1.0, 300.0, 1.0, nil},
					[]any{16.0, 48.0, 1.0, nil},
				}
			},
			wantIdx: 8,
		},
		{
			name: "focus not returned to button",
			mutate: func(fixture *popoverFixture) {
				fixture.closedAgain["focus"] = "BODY"
			},
			wantIdx: 9,
		},
		{
			name: "Escape left popover open",
			mutate: func(fixture *popoverFixture) {
				fixture.afterEscape["open"] = true
			},
			wantIdx: 10,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := passingPopoverRun()
			tc.mutate(&fixture)
			got := claimsOf(fixture.value(), probe.Playwright)
			for i, entry := range got {
				if want := i != tc.wantIdx; entry.OK != want {
					t.Errorf("claims[%d] (%q).OK = %v, want %v", i, entry.Text, entry.OK, want)
				}
			}
		})
	}
}

func TestSaidNamesTheDriveThatIsNotThePointers(t *testing.T) {
	for _, tc := range []struct {
		drive probe.Drive
		want  string
	}{{probe.Simulator, " (clicked by script; no Tab, no Escape)"}, {probe.Safari, " (by its keyboard: Return, Option-Tab)"}, {probe.Playwright, ""}} {
		if got := said(tc.drive); got != tc.want {
			t.Errorf("said(%d) = %q, want %q", tc.drive, got, tc.want)
		}
	}
}

type stepPage struct {
	probe.Page

	log    []string
	failAt int
	err    error
}

func (p *stepPage) note(line string) error {
	p.log = append(p.log, line)
	if len(p.log) == p.failAt {
		return p.err
	}
	return nil
}

func (p *stepPage) Click(selector string) error { return p.note("click " + selector) }
func (p *stepPage) Press(key string) error      { return p.note("press " + key) }
func (p *stepPage) Run(expr string) (ojson.Value, error) {
	return ojson.String(expr), p.note("run " + expr)
}

func callNamed(fn string) string { return "call " + fn }

func pointerSteps() []string {
	return []string{
		"run call arm()",
		"run call state()",
		"click #button",
		"run " + probe.Wait(900),
		"run call state()",
		"press Tab",
		"run call state()",
		`run Promise.resolve((document.querySelector("#close").focus(), true))`,
		"click #close",
		"run call state()",
		"run " + probe.Wait(800),
		"click #button",
		"run " + probe.Wait(600),
		"press Escape",
		"run call state()",
		"run call samples()",
	}
}

func TestStepsDrivesThePopoverAndKeepsEachStateUnderItsKey(t *testing.T) {
	page := &stepPage{Page: nil, log: nil, failAt: 0, err: nil}
	got, err := steps(page, probe.Playwright, callNamed)
	if err != nil {
		t.Fatalf("steps(page, Playwright): %v", err)
	}
	if want := pointerSteps(); !slices.Equal(page.log, want) {
		t.Errorf("steps(page, Playwright) made the calls\n%s\nwant\n%s", strings.Join(page.log, "\n"), strings.Join(want, "\n"))
	}
	want := ojson.Object{
		{Key: "closed", Value: ojson.String("call state()")},
		{Key: "opened", Value: ojson.String("call state()")},
		{Key: "tabbed", Value: ojson.String("call state()")},
		{Key: "closedAgain", Value: ojson.String("call state()")},
		{Key: "afterEscape", Value: ojson.String("call state()")},
		{Key: "samples", Value: ojson.String("call samples()")},
	}
	if !slices.Equal(got, want) {
		t.Errorf("steps(page, Playwright) = %v, want %v", got, want)
	}
}

func TestStepsInSafariLeavesTheCloseButtonByOptionTab(t *testing.T) {
	page := &stepPage{Page: nil, log: nil, failAt: 0, err: nil}
	if _, err := steps(page, probe.Safari, callNamed); err != nil {
		t.Fatalf("steps(page, Safari): %v", err)
	}
	var pressed []string
	for _, line := range page.log {
		if key, isPress := strings.CutPrefix(line, "press "); isPress {
			pressed = append(pressed, key)
		}
	}
	// Enter is how the Safari drive clicks: the open, the close and the second open
	if want := []string{"Enter", "Alt+Tab", "Enter", "Enter", "Escape"}; !slices.Equal(pressed, want) {
		t.Errorf("steps(page, Safari) pressed %v, want %v", pressed, want)
	}
}

func TestStepsOnTheSimulatorPressesNoKey(t *testing.T) {
	page := &stepPage{Page: nil, log: nil, failAt: 0, err: nil}
	got, err := steps(page, probe.Simulator, callNamed)
	if err != nil {
		t.Fatalf("steps(page, Simulator): %v", err)
	}
	for _, line := range page.log {
		if strings.HasPrefix(line, "press ") || strings.HasPrefix(line, "click ") {
			t.Errorf("steps(page, Simulator) made the call %q, want scripts alone", line)
		}
	}
	keys := make([]string, 0, len(got))
	for _, member := range got {
		keys = append(keys, member.Key)
	}
	if want := []string{"closed", "opened", "closedAgain", "samples"}; !slices.Equal(keys, want) {
		t.Errorf("steps(page, Simulator) keys = %v, want %v", keys, want)
	}
}

func TestStepsStopsAtTheCallThatFails(t *testing.T) {
	errCall := errors.New("the page is gone")
	for failAt, line := range pointerSteps() {
		t.Run(fmt.Sprintf("call %d %s", failAt+1, line), func(t *testing.T) {
			page := &stepPage{Page: nil, log: nil, failAt: failAt + 1, err: errCall}
			got, err := steps(page, probe.Playwright, callNamed)
			if !errors.Is(err, errCall) {
				t.Errorf("steps(page failing call %d): error %v, want %v", failAt+1, err, errCall)
			}
			if got != nil {
				t.Errorf("steps(page failing call %d) = %v, want nil", failAt+1, got)
			}
			if len(page.log) != failAt+1 {
				t.Errorf("steps(page failing call %d) made %d calls, want %d", failAt+1, len(page.log), failAt+1)
			}
		})
	}
}

func TestRunRefusesToStartWithNoBrowserNamed(t *testing.T) {
	held, err := run(kit.Repo{}, "")
	if !errors.Is(err, probe.ErrNoBrowser) {
		t.Errorf("run() with BROWSER empty: error %v, want probe.ErrNoBrowser", err)
	}
	if held {
		t.Errorf("run() with BROWSER empty = true, want false")
	}
}

func TestTabKeyIsPressedAsAltTabAndNamedOptionTabInSafariTabElsewhereAndNoneOnTheSimulator(t *testing.T) {
	for _, tc := range []struct {
		drive                  probe.Drive
		wantPressed, wantNamed string
	}{{probe.Playwright, "Tab", "Tab"}, {probe.Safari, "Alt+Tab", "Option-Tab"}, {probe.Simulator, "", ""}} {
		if pressed, named := tabKey(tc.drive); pressed != tc.wantPressed || named != tc.wantNamed {
			t.Errorf("tabKey(%d) = (%q, %q), want (%q, %q)", tc.drive, pressed, named, tc.wantPressed, tc.wantNamed)
		}
	}
}
