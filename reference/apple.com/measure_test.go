package main

import (
	"fmt"
	"slices"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/pagespec"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/reference"
	"github.com/mxschmitt/playwright-go"
)

// strip holds strip to the Node probe's: each want is what its strip gave. The head as a result
// records it without the page's words
func TestStripLeavesAHeadWithoutThePagesWords(t *testing.T) {
	cases := []struct{ name, head, want string }{
		{name: "a labelled element", head: `<nav id="g" aria-label="Global">x</nav>`, want: `<nav id="g" aria-label="…"></nav>`},
		{name: "two attributes and a cut one", head: `<a title="Hi there" alt="A">b</a><img placeholder="cut`, want: `<a title="…" alt="…"></a><img placeholder="…`},
		{name: "an empty label is no word", head: `<p class="x">text<span aria-label="">y`, want: `<p class="x"><span aria-label="">`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := strip(tc.head); got != tc.want {
				t.Errorf("strip(%q) = %q, want %q", tc.head, got, tc.want)
			}
		})
	}
}

// saying is the action as the tables below compare it: its kind, target, point at 390px, keys and first
func saying(act probeAction) string {
	point := "-"
	if act.at != nil {
		point = fmt.Sprint(act.at(390))
	}
	return fmt.Sprintf("%s %q %s %v %t", kinds[act.kind], act.target, point, act.keys, act.first)
}

var kinds = []string{"none", "hover", "tap", "typing", "click"}

// action holds action to what it decides from a probe's fields and a spec's touch: every kind, both refusals, and
// the first kind a probe names alone; which width an action is first at is TestAnActionIsFirstAtItsFirstWidthAndOnlyAHoverIsTakenAtALaterOne's
func TestActionIsTheFirstKindAProbeNamesAndRefusesAHoverOnTouchAndATapOffIt(t *testing.T) {
	at := pagespec.At(120, 44)
	cases := []struct {
		name    string
		probe   pagespec.Probe
		touch   bool
		want    string
		wantErr string
	}{
		{name: "no action field", probe: pagespec.Probe{Name: "p"}, touch: false, wantErr: "", want: `none "" - [] false`},
		{name: "hover", probe: pagespec.Probe{Name: "p", Hover: ".a"}, touch: false, wantErr: "", want: `hover ".a" - [] false`},
		{name: "hover at a point over a selector", probe: pagespec.Probe{Name: "p", Hover: ".a", HoverAt: at}, touch: false, wantErr: "", want: `hover ".a" [120 44] [] false`},
		{name: "a point alone hovers", probe: pagespec.Probe{Name: "p", HoverAt: at}, touch: false, wantErr: "", want: `hover "" [120 44] [] false`},
		{name: "hover and click: hover alone", probe: pagespec.Probe{Name: "p", Hover: ".a", Click: ".c"}, touch: false, wantErr: "", want: `hover ".a" - [] false`},
		{name: "a hover on a touch spec", probe: pagespec.Probe{Name: "p", Hover: ".a"}, touch: true, wantErr: "p: a hover on a touch spec", want: ""},
		{name: "tap", probe: pagespec.Probe{Name: "p", Tap: ".b"}, touch: true, wantErr: "", want: `tap ".b" - [] false`},
		{name: "a tap on a spec that is not touch", probe: pagespec.Probe{Name: "p", Tap: ".b"}, touch: false, wantErr: "p: a tap on a spec that is not touch", want: ""},
		{name: "tap and type: tap alone", probe: pagespec.Probe{Name: "p", Tap: ".b", Type: []string{"m", "a"}}, touch: true, wantErr: "", want: `tap ".b" - [] false`},
		{name: "type", probe: pagespec.Probe{Name: "p", Type: []string{"m", "a"}}, touch: false, wantErr: "", want: `typing "" - [m a] false`},
		{name: "type and click: typing alone", probe: pagespec.Probe{Name: "p", Type: []string{"m"}, Click: ".c"}, touch: false, wantErr: "", want: `typing "" - [m] false`},
		{name: "click", probe: pagespec.Probe{Name: "p", Click: ".c"}, touch: false, wantErr: "", want: `click ".c" - [] false`},
		{name: "click at a point over a selector", probe: pagespec.Probe{Name: "p", Click: ".c", ClickAt: at}, touch: false, wantErr: "", want: `click ".c" [120 44] [] false`},
		{name: "a point alone clicks", probe: pagespec.Probe{Name: "p", ClickAt: at}, touch: false, wantErr: "", want: `click "" [120 44] [] false`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := action(tc.probe, tc.touch)
			switch {
			case tc.wantErr != "":
				if err == nil || err.Error() != tc.wantErr {
					t.Errorf("action(%+v, %t) error = %v, want %q", tc.probe, tc.touch, err, tc.wantErr)
				}
			case err != nil:
				t.Errorf("action(%+v, %t) error = %v, want none", tc.probe, tc.touch, err)
			default:
				if want := saying(got); want != tc.want {
					t.Errorf("action(%+v, %t) = %s, want %s", tc.probe, tc.touch, want, tc.want)
				}
			}
		})
	}
}

// an action at the first width the probe is read at is the action, its animations watched there; at a later
// width, what a tap, typing or a click opens stays so as the window narrows, so it is none, and a hover is at
// every width, its animations watched at the first alone
func TestAnActionIsFirstAtItsFirstWidthAndOnlyAHoverIsTakenAtALaterOne(t *testing.T) {
	hovered := probeAction{kind: hover, target: ".a", at: nil, keys: nil, first: false}
	tapped := probeAction{kind: tap, target: ".b", at: nil, keys: nil, first: false}
	typed := probeAction{kind: typing, target: "", at: nil, keys: []string{"m"}, first: false}
	clicked := probeAction{kind: click, target: ".c", at: nil, keys: nil, first: false}
	cases := []struct {
		name   string
		action probeAction
		later  bool
		want   string
	}{
		{name: "a hover at the first width", action: hovered, later: false, want: `hover ".a" - [] true`},
		{name: "a hover at a later width", action: hovered, later: true, want: `hover ".a" - [] false`},
		{name: "a hover first at one width, at a later one", action: hovered.atFirstWidth(), later: true, want: `hover ".a" - [] false`},
		{name: "a tap at the first width", action: tapped, later: false, want: `tap ".b" - [] true`},
		{name: "a tap at a later width", action: tapped, later: true, want: `none "" - [] false`},
		{name: "typing at the first width", action: typed, later: false, want: `typing "" - [m] true`},
		{name: "typing at a later width", action: typed, later: true, want: `none "" - [] false`},
		{name: "a click at the first width", action: clicked, later: false, want: `click ".c" - [] true`},
		{name: "a click at a later width", action: clicked, later: true, want: `none "" - [] false`},
		{name: "no action at the first width", action: probeAction{kind: none, target: "", at: nil, keys: nil, first: false}, later: false, want: `none "" - [] false`},
		{name: "no action at a later width", action: probeAction{kind: none, target: "", at: nil, keys: nil, first: false}, later: true, want: `none "" - [] false`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.action.atFirstWidth()
			if tc.later {
				got = tc.action.atLaterWidth()
			}
			if got := saying(got); got != tc.want {
				t.Errorf("%s at a later width %t = %s, want %s", saying(tc.action), tc.later, got, tc.want)
			}
		})
	}
}

// keyframeNulls names each rule the entry's keyframes hold as null, in their order, and nothing where the keyframes
// are all found, or the entry holds none, or holds another kind of value
func TestKeyframeNullsNamesEachRuleHeldAsNull(t *testing.T) {
	frames := ojson.Array{ojson.Object{{Key: "at", Value: ojson.String("0")}}}
	cases := []struct {
		name  string
		entry ojson.Object
		want  []string
	}{
		{name: "no keyframes", entry: ojson.Object{{Key: "html", Value: ojson.String("<a>")}}, want: nil},
		{name: "all found", entry: ojson.Object{{Key: "keyframes", Value: ojson.Object{{Key: "spin", Value: frames}, {Key: "rise", Value: frames}}}}, want: nil},
		{name: "one not found", entry: ojson.Object{{Key: "keyframes", Value: ojson.Object{{Key: "spin", Value: frames}, {Key: "rise", Value: ojson.Null{}}}}}, want: []string{"rise"}},
		{name: "each not found, in their order", entry: ojson.Object{{Key: "keyframes", Value: ojson.Object{{Key: "rise", Value: ojson.Null{}}, {Key: "spin", Value: ojson.Null{}}}}}, want: []string{"rise", "spin"}},
		{name: "keyframes not an object", entry: ojson.Object{{Key: "keyframes", Value: ojson.String("none")}}, want: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := keyframeNulls(tc.entry); !slices.Equal(got, tc.want) {
				t.Errorf("keyframeNulls(%s) = %q, want %q", ojson.MarshalCompact(tc.entry), got, tc.want)
			}
		})
	}
}

// lines holds lines to what a run said: where the page was asked for each probe that read nothing, nothing for a
// keyframes rule it lacks, then the summary, which counts both
func TestLinesSaysWhereEachProbeThatReadNothingWasAskedForThenTheSummary(t *testing.T) {
	cases := []struct {
		name string
		run  measurement
		want []string
	}{
		{
			name: "nothing read as nothing",
			run: measurement{
				name:   "demo",
				spec:   pagespec.Page{Widths: []int{1600, 390}, Probes: []pagespec.Probe{{Name: "nav"}, {Name: "type.title"}}},
				record: ojson.Object{{Key: "browser", Value: ojson.String("chromium 151.0.7922.34 on linux")}, {Key: "finalUrl", Value: ojson.String("https://www.apple.com/tw/")}},
				nulls:  nil,
			},
			want: []string{"demo: 2 probes at 1600, 390px, 0 null; chromium 151.0.7922.34 on linux; https://www.apple.com/tw/"},
		},
		{
			name: "a probe that read nothing, and a keyframes rule the page lacks",
			run: measurement{
				name:   "demo",
				spec:   pagespec.Page{Widths: []int{1600, 390}, Probes: []pagespec.Probe{{Name: "nav"}, {Name: "type.title"}}},
				record: ojson.Object{{Key: "browser", Value: ojson.String("chromium 151.0.7922.34 on linux")}, {Key: "finalUrl", Value: ojson.String("https://www.apple.com/tw/")}},
				nulls: []null{
					{width: 390, probe: pagespec.Probe{Name: "nav", Select: "#globalnav", StateOn: "#globalnav"}, keyframes: ""},
					{width: 390, probe: pagespec.Probe{Name: "type.title"}, keyframes: "rise"},
				},
			},
			want: []string{
				"NULL 390px nav: #globalnav   #globalnav",
				"demo: 2 probes at 1600, 390px, 2 null; chromium 151.0.7922.34 on linux; https://www.apple.com/tw/",
			},
		},
		{
			name: "a probe of injected markup that read nothing",
			run: measurement{
				name:   "demo",
				spec:   pagespec.Page{Widths: []int{390}, Probes: []pagespec.Probe{{Name: "type.title"}}},
				record: ojson.Object{{Key: "browser", Value: ojson.String("chromium 151.0.7922.34 on linux")}, {Key: "finalUrl", Value: ojson.String("https://www.apple.com/tw/")}},
				nulls: []null{
					{width: 390, probe: pagespec.Probe{Name: "type.title", Select: "h1", Inject: "<h1>", Into: "main", StateOn: "a"}, keyframes: ""},
				},
			},
			want: []string{
				"NULL 390px type.title: h1 <h1> main a",
				"demo: 1 probes at 390px, 1 null; chromium 151.0.7922.34 on linux; https://www.apple.com/tw/",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := lines(tc.run); !slices.Equal(got, tc.want) {
				t.Errorf("lines(%s) = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

// reportLines gives the record's report, and names the record the results hold none for
func TestReportLinesGivesARecordsReportAndNamesTheRecordResultsLack(t *testing.T) {
	pages := map[string]reference.Page{
		"home": {Name: "home", FinalURL: "https://www.apple.com/", Browser: "chromium 130", Date: "2026-11-01", Widths: []reference.Width{
			{Width: 390, Probes: []reference.Probe{{Name: "nav.link", HTML: "<a>"}, {Name: "type.title", HTML: "<h1>"}}},
		}},
	}
	got, err := reportLines(pages, "missing", "")
	if err == nil || err.Error() != "results/ holds no record missing" {
		t.Errorf("reportLines(results holding home, %q, %q) error = %v, want %q", "missing", "", err, "results/ holds no record missing")
	}
	if len(got) != 0 {
		t.Errorf("reportLines(results holding home, %q, %q) = %q, want no lines", "missing", "", got)
	}

	home, err := reportLines(pages, "home", "nav.")
	if err != nil {
		t.Fatalf("reportLines(results holding home, %q, %q) error = %v, want nil", "home", "nav.", err)
	}
	want := []string{
		"home: https://www.apple.com/ chromium 130 2026-11-01",
		"",
		"nav.link  <a>",
	}
	if !slices.Equal(home, want) {
		t.Errorf("reportLines(results holding home, %q, %q) = %q, want %q", "home", "nav.", home, want)
	}

	if _, err := reportLines(pages, "home", "menu."); err == nil || err.Error() != `home: no probe's name begins with "menu."` {
		t.Errorf("reportLines(results holding home, %q, %q) error = %v, want %q", "home", "menu.", err, `home: no probe's name begins with "menu."`)
	}
}

// node is a DevTools node as DOM.getDocument gives it: its attributes' names and values in one list
func node(id float64, attributes ...any) map[string]any {
	return map[string]any{"nodeId": id, "attributes": attributes}
}

func TestHasAttributeFindsANameInTheNodesList(t *testing.T) {
	cases := []struct {
		name string
		node map[string]any
		want bool
	}{
		{name: "the attribute among others", node: node(1, "class", "a", "data-cui-state", ""), want: true},
		{name: "other attributes", node: node(1, "class", "a"), want: false},
		{name: "a node of no attributes", node: map[string]any{"nodeId": 1.0}, want: false},
	}
	for _, tc := range cases {
		if got := hasAttribute(tc.node, "data-cui-state"); got != tc.want {
			t.Errorf("hasAttribute(%s, data-cui-state) = %t, want %t", tc.name, got, tc.want)
		}
	}
}

// the nodes under each key, in the keys' order: a list's (`children`, `shadowRoots`) and a single node
// (`contentDocument`); what is no node is left out
func TestChildrenAreTheNodesUnderEachKeyNamed(t *testing.T) {
	parent := map[string]any{
		"children":        []any{node(2), "text", node(3)},
		"contentDocument": node(4),
		"shadowRoots":     []any{node(5)},
		"pseudoElements":  []any{node(6)},
	}
	var got []any
	for _, child := range children(parent, []string{"children", "contentDocument", "shadowRoots", "templateContent"}) {
		got = append(got, child["nodeId"])
	}
	if want := []any{2.0, 3.0, 4.0, 5.0}; !slices.Equal(got, want) {
		t.Errorf("children(a node, children contentDocument shadowRoots templateContent) = nodes %v, want %v", got, want)
	}
}

func TestFindGivesTheFirstNodeWithTheAttributeDownTheKeysNamed(t *testing.T) {
	keys := []string{"children", "shadowRoots"}
	under := func(id float64, key string, nodes ...any) map[string]any {
		return map[string]any{"nodeId": id, key: nodes}
	}
	cases := []struct {
		name string
		root map[string]any
		want any
	}{
		{name: "the root itself", root: node(1, "data-cui-state", ""), want: 1.0},
		{name: "a second child's child", root: under(1, "children", node(2), under(3, "children", node(4, "data-cui-state", ""))), want: 4.0},
		{name: "in a shadow root", root: under(1, "shadowRoots", under(2, "children", node(3, "data-cui-state", ""))), want: 3.0},
		{name: "the root before one under it", root: map[string]any{"nodeId": 1.0, "attributes": []any{"data-cui-state", ""}, "children": []any{node(2, "data-cui-state", "")}}, want: 1.0},
		{name: "under a key not named", root: under(1, "contentDocument", node(2, "data-cui-state", "")), want: nil},
		{name: "nowhere", root: under(1, "children", node(2)), want: nil},
	}
	for _, tc := range cases {
		got, found := find(tc.root, "data-cui-state", keys)
		if found != (tc.want != nil) || got["nodeId"] != tc.want {
			t.Errorf("find(%s) = node %v, %t, want node %v", tc.name, got["nodeId"], found, tc.want)
		}
	}
}

func TestMeasureRefusesAPageNoSpecIsNamedFor(t *testing.T) {
	got, err := measure("no-such-page")
	if want := `PAGE="no-such-page" names no spec in pages/`; err == nil || err.Error() != want {
		t.Errorf("measure(no-such-page): error %v, want %s", err, want)
	}
	if got.name != "" || got.record != nil || got.nulls != nil {
		t.Errorf("measure(no-such-page) = a measurement named %q of %d members and %d nulls, want none", got.name, len(got.record), len(got.nulls))
	}
}

// driverPage is a page of a browser Playwright does not drive
type driverPage struct {
	probe.Page
}

func (driverPage) Playwright() playwright.Page { return nil }

func (driverPage) Label() string { return "safari 27 on macOS" }

func TestMeasureOpenRefusesAPageThatIsNotPlaywrights(t *testing.T) {
	record, nulls, err := measureOpen(driverPage{Page: nil}, pagespec.Page{URL: "https://www.apple.com/"})
	if want := "safari 27 on macOS: measure needs Playwright's page"; err == nil || err.Error() != want {
		t.Errorf("measureOpen(a page with no Playwright page): error %v, want %s", err, want)
	}
	if record != nil || nulls != nil {
		t.Errorf("measureOpen(a page with no Playwright page) = %d members and %d nulls, want none", len(record), len(nulls))
	}
}
