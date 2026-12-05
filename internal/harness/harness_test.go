package harness

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/reference"
)

func catchPanicText(fn func()) (panicked bool, text string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			panicked = true
			text = fmt.Sprint(recovered)
		}
	}()
	fn()
	return false, ""
}

func TestAppleProbeAndASCProbe(t *testing.T) {
	t.Parallel()
	applePage := reference.Page{Name: "home"}

	rest := AppleProbe(applePage, "cta")
	if rest.Page.Name != "home" || rest.Probe != "cta" || rest.State != "" || rest.At != nil || rest.As != nil {
		t.Errorf("AppleProbe(home, cta) = %+v, want rest probe with nil maps", rest)
	}

	hovered := AppleProbe(applePage, "cta", "hover")
	if hovered.State != "hover" {
		t.Errorf("AppleProbe(home, cta, hover).State = %q, want %q", hovered.State, "hover")
	}

	panicked, panicMsg := catchPanicText(func() {
		AppleProbe(applePage, "cta", "hover", "focus")
	})
	wantPanic := "harness: home:cta in 2 states: a probe was read in one"
	if !panicked || panicMsg != wantPanic {
		t.Errorf("AppleProbe(2 states) panic = (%v, %q), want (true, %q)", panicked, panicMsg, wantPanic)
	}

	ascPage := reference.SignedInPage{Name: "hover-menu"}
	ascProbe := ASCProbe(ascPage, "menu.item")
	if ascProbe.Page.Name != "hover-menu" || ascProbe.Probe != "menu.item" {
		t.Errorf("ASCProbe(hover-menu, menu.item) = %+v, want Page.Name=hover-menu Probe=menu.item", ascProbe)
	}
}

func TestWith1600(t *testing.T) {
	t.Parallel()
	wantWidths := []int{1600, 1200, 900, 390}
	if !slices.Equal(With1600, wantWidths) {
		t.Errorf("With1600 = %v, want %v", With1600, wantWidths)
	}
}

func TestExample(t *testing.T) {
	tempDir := t.TempDir()
	t.Chdir(tempDir)

	examplesDir := filepath.Join(tempDir, "examples")
	if err := os.MkdirAll(examplesDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(%s): %v", examplesDir, err)
	}
	examplePath := filepath.Join(examplesDir, "primary.html")
	if err := os.WriteFile(examplePath, []byte("\n  <button class=\"cui-btn\">Save</button>\t\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(%s): %v", examplePath, err)
	}

	got := Example("primary")
	want := `<button class="cui-btn">Save</button>`
	if got != want {
		t.Errorf("Example(\"primary\") = %q, want %q", got, want)
	}

	panicked, panicMsg := catchPanicText(func() {
		Example("missing")
	})
	if !panicked || !strings.HasPrefix(panicMsg, "harness: ") {
		t.Errorf("Example(\"missing\") panic = (%v, %q), want (true, prefix \"harness: \")", panicked, panicMsg)
	}
}

func TestKitSheet(t *testing.T) {
	t.Parallel()
	parts := []kit.Part{
		{Set: "site", Name: "accordion", Dir: "components/site/accordion"},
		{Set: "console", Name: "console-btn", Dir: "components/console/console-btn"},
	}
	got := kitSheet(parts)
	wantCSS := strings.Join([]string{
		`@import "fonts.css";`,
		`@import "index.css";`,
		`@import "components/site/accordion/accordion.css";`,
		`@import "components/console/console-btn/console-btn.css";`,
	}, "\n")
	if got.CSS != wantCSS || got.Classes != "" || !slices.Equal(got.Sources, []string{"components"}) {
		t.Errorf("kitSheet(%v) = %+v, want CSS=%q Classes=\"\" Sources=[\"components\"]", parts, got, wantCSS)
	}
}

func TestValidateRun(t *testing.T) {
	t.Parallel()
	appleSource := &Apple{Page: reference.Page{Name: "home"}, Probe: "cta"}
	ascSource := &ASC{Page: reference.SignedInPage{Name: "menu"}, Probe: "item"}

	validCases := []Case{{
		Name: "default",
		Checks: []Check{
			{Target: ".cui-btn", Props: []string{"color"}, Apple: appleSource},
			{Target: ".cui-btn", Props: []string{"height"}, ASC: ascSource},
			{Target: ".cui-btn", Props: []string{"outline-width"}, TB: []string{"border-focus-brand-width"}},
			{Target: ".cui-btn", Props: []string{"display"}, State: []string{"hover"}, On: ".cui-row", Golden: "kit layout"},
		},
	}}

	if err := validateRun("btn", validCases, false, ""); err != nil {
		t.Errorf("validateRun(valid, normal) = %v, want nil", err)
	}
	if err := validateRun("btn", validCases, true, ""); err != nil {
		t.Errorf("validateRun(valid, update without -run) = %v, want nil", err)
	}
	if err := validateRun("btn", validCases, false, "TestCases/default"); err != nil {
		t.Errorf("validateRun(valid, filtered without update) = %v, want nil", err)
	}

	for _, tc := range []struct {
		desc      string
		cases     []Case
		update    bool
		runFilter string
		wantErr   string
	}{
		{
			desc:      "update with -run",
			cases:     validCases,
			update:    true,
			runFilter: "TestCases/default",
			wantErr:   "UPDATE_GOLDEN=1 runs every case: drop -run",
		},
		{
			desc: "zero check sources",
			cases: []Case{{
				Name:   "default",
				Checks: []Check{{Target: ".cui-btn", Props: []string{"color"}}},
			}},
			wantErr: "btn default: .cui-btn: a check is one of apple, asc, tb or golden",
		},
		{
			desc: "multiple check sources (apple + golden)",
			cases: []Case{{
				Name:   "default",
				Checks: []Check{{Target: ".cui-btn", Props: []string{"color"}, Apple: appleSource, Golden: "both"}},
			}},
			wantErr: "btn default: .cui-btn: a check is one of apple, asc, tb or golden",
		},
		{
			desc: "multiple check sources (asc + tb)",
			cases: []Case{{
				Name:   "default",
				Checks: []Check{{Target: ".cui-btn", Props: []string{"color"}, ASC: ascSource, TB: []string{"border-rule-color"}}},
			}},
			wantErr: "btn default: .cui-btn: a check is one of apple, asc, tb or golden",
		},
		{
			desc: "on without state",
			cases: []Case{{
				Name:   "default",
				Checks: []Check{{Target: ".cui-btn", Props: []string{"color"}, On: ".cui-row", Golden: "kit"}},
			}},
			wantErr: "btn default: .cui-btn: on needs a state (on is where the state is forced)",
		},
	} {
		err := validateRun("btn", tc.cases, tc.update, tc.runFilter)
		if err == nil || err.Error() != tc.wantErr {
			t.Errorf("validateRun(%s) = %v, want %q", tc.desc, err, tc.wantErr)
		}
	}
}

func TestCaseViewport(t *testing.T) {
	t.Parallel()
	defaultWidths, defaultH := caseViewport(Case{Name: "default"})
	if !slices.Equal(defaultWidths, []int{1200, 900, 390}) || defaultH != 800 {
		t.Errorf("caseViewport(zero) = (%v, %d), want ([1200 900 390], 800)", defaultWidths, defaultH)
	}

	customWidths, customH := caseViewport(Case{Name: "wide", Widths: []int{1600, 390}, Height: 640})
	if !slices.Equal(customWidths, []int{1600, 390}) || customH != 640 {
		t.Errorf("caseViewport(custom) = (%v, %d), want ([1600 390], 640)", customWidths, customH)
	}
}

func TestLabelsAndGoldenKeys(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		desc      string
		caseName  string
		chk       Check
		width     int
		prop      string
		wantLabel string
		wantKey   string
	}{
		{
			desc:      "plain selector",
			caseName:  "default",
			chk:       Check{Target: ".cui-btn"},
			width:     1200,
			prop:      "display",
			wantLabel: "btn default: .cui-btn at 1200px",
			wantKey:   "default | .cui-btn | 1200 | display",
		},
		{
			desc:      "pseudo element",
			caseName:  "touch target",
			chk:       Check{Target: ".cui-btn:not([data-size])", Pseudo: "::after"},
			width:     390,
			prop:      "height",
			wantLabel: "btn touch target: .cui-btn:not([data-size])::after at 390px",
			wantKey:   "touch target | .cui-btn:not([data-size])::after | 390 | height",
		},
		{
			desc:      "multi-state",
			caseName:  "fields",
			chk:       Check{Target: "#project", State: []string{"focus", "focus-visible"}},
			width:     1200,
			prop:      "outline-offset",
			wantLabel: "btn fields: #project:focus,focus-visible at 1200px",
			wantKey:   "fields | #project:focus,focus-visible | 1200 | outline-offset",
		},
		{
			// @invariant: On names where CDP forces the state without altering labels or golden keys
			desc:      "state forced on ancestor",
			caseName:  "strip hovered",
			chk:       Check{Target: ".cui-tip", State: []string{"focus-visible"}, On: ".cui-item"},
			width:     900,
			prop:      "visibility",
			wantLabel: "btn strip hovered: .cui-tip:focus-visible at 900px",
			wantKey:   "strip hovered | .cui-tip:focus-visible | 900 | visibility",
		},
	} {
		gotLabel := checkLabel("btn", tc.caseName, tc.chk, tc.width)
		if gotLabel != tc.wantLabel {
			t.Errorf("checkLabel(%s) = %q, want %q", tc.desc, gotLabel, tc.wantLabel)
		}
		gotKey := goldenKey(tc.caseName, tc.chk, tc.width, tc.prop)
		if gotKey != tc.wantKey {
			t.Errorf("goldenKey(%s) = %q, want %q", tc.desc, gotKey, tc.wantKey)
		}
	}
}

func TestResolveApple(t *testing.T) {
	t.Parallel()
	page := reference.Page{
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

	labelAt1600 := "btn wide: .cui-btn at 1600px"
	mappedCheck := Check{
		Target: ".cui-btn",
		Props:  []string{"font-size", "margin-left"},
		Apple: &Apple{
			Page:  page,
			Probe: "cta",
			At:    map[int]int{1600: 1200},
			As:    map[string]string{"margin-left": "padding-left"},
		},
	}
	gotMapped, err := resolveApple(labelAt1600, mappedCheck, 1600)
	wantMapped := []propWant{
		{prop: "font-size", name: "btn wide: .cui-btn at 1600px font-size is apple.com's home:cta font-size at 1200px", want: "17px"},
		{prop: "margin-left", name: "btn wide: .cui-btn at 1600px margin-left is apple.com's home:cta padding-left at 1200px", want: "21px"},
	}
	if err != nil || !slices.Equal(gotMapped, wantMapped) {
		t.Errorf("resolveApple(At+As at 1600) = (%v, %v), want (%v, nil)", gotMapped, err, wantMapped)
	}

	labelAt390 := "btn wide: .cui-btn at 390px"
	unmappedCheck := Check{
		Target: ".cui-btn",
		Props:  []string{"font-size"},
		Apple:  mappedCheck.Apple,
	}
	gotUnmapped, err := resolveApple(labelAt390, unmappedCheck, 390)
	wantUnmapped := []propWant{
		{prop: "font-size", name: "btn wide: .cui-btn at 390px font-size is apple.com's home:cta font-size at 390px", want: "14px"},
	}
	if err != nil || !slices.Equal(gotUnmapped, wantUnmapped) {
		t.Errorf("resolveApple(fallback width 390) = (%v, %v), want (%v, nil)", gotUnmapped, err, wantUnmapped)
	}

	hoverLabel := "btn hover: .cui-btn:hover at 1200px"
	hoverCheck := Check{
		Target: ".cui-btn",
		Props:  []string{"background-color"},
		Apple:  AppleProbe(page, "cta", "hover"),
	}
	gotHover, err := resolveApple(hoverLabel, hoverCheck, 1200)
	wantHover := []propWant{
		{prop: "background-color", name: "btn hover: .cui-btn:hover at 1200px background-color is apple.com's home:cta:hover background-color at 1200px", want: "rgb(0, 119, 237)"},
	}
	if err != nil || !slices.Equal(gotHover, wantHover) {
		t.Errorf("resolveApple(hover state) = (%v, %v), want (%v, nil)", gotHover, err, wantHover)
	}

	for _, widthProp := range []string{"width", "box-width"} {
		refusalCheck := Check{Target: ".cui-btn", Props: []string{widthProp}, Apple: AppleProbe(page, "cta")}
		_, widthErr := resolveApple("btn default: .cui-btn at 1200px", refusalCheck, 1200)
		wantErr := fmt.Sprintf("btn default: .cui-btn at 1200px: an apple.com check reads no width (%s)", widthProp)
		if widthErr == nil || widthErr.Error() != wantErr {
			t.Errorf("resolveApple(%q) error = %v, want %q", widthProp, widthErr, wantErr)
		}
	}

	missingCheck := Check{Target: ".cui-btn", Props: []string{"color"}, Apple: AppleProbe(page, "missing")}
	if _, missingErr := resolveApple("btn default: .cui-btn at 1200px", missingCheck, 1200); missingErr == nil {
		t.Errorf("resolveApple(missing probe) = nil, want reference error")
	}
}

func TestResolveASC(t *testing.T) {
	t.Parallel()
	page := reference.SignedInPage{
		Name: "hover-menu",
		Probes: []reference.SignedInProbe{{
			Name:   "menu.item",
			Styles: []reference.Style{{Name: "color", Text: "rgb(0, 0, 0)"}},
			Box:    &reference.Box{Width: 225.5, Height: 36},
		}},
	}

	label := "console-menu default: .cui-console-menu-item at 1200px"
	validCheck := Check{
		Target: ".cui-console-menu-item",
		Props:  []string{"color", "box-height"},
		ASC:    ASCProbe(page, "menu.item"),
	}
	got, err := resolveASC(label, validCheck)
	want := []propWant{
		{prop: "color", name: label + " color is App Store Connect's hover-menu:menu.item color", want: "rgb(0, 0, 0)"},
		{prop: "box-height", name: label + " box-height is App Store Connect's hover-menu:menu.item box-height", want: "36px"},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("resolveASC(valid) = (%v, %v), want (%v, nil)", got, err, want)
	}

	for _, widthProp := range []string{"width", "box-width"} {
		refusalCheck := Check{Target: ".cui-console-menu-item", Props: []string{widthProp}, ASC: ASCProbe(page, "menu.item")}
		_, widthErr := resolveASC(label, refusalCheck)
		wantErr := fmt.Sprintf("%s: an asc check reads no width (%s)", label, widthProp)
		if widthErr == nil || widthErr.Error() != wantErr {
			t.Errorf("resolveASC(%q) error = %v, want %q", widthProp, widthErr, wantErr)
		}
	}

	missingCheck := Check{Target: ".cui-console-menu-item", Props: []string{"color"}, ASC: ASCProbe(page, "unknown")}
	if _, missingErr := resolveASC(label, missingCheck); missingErr == nil {
		t.Errorf("resolveASC(missing probe) = nil, want reference error")
	}
}

func TestPlanTBAndCSSProp(t *testing.T) {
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

	label := "console-btn default: .cui-console-btn at 1200px"
	mismatchCheck := Check{
		Target: ".cui-console-btn",
		Props:  []string{"outline-width", "outline-style"},
		TB:     []string{"border-focus-brand-width"},
	}
	_, mismatchErr := planTB(label, mismatchCheck)
	wantMismatch := label + ": tb names a token for each of props"
	if mismatchErr == nil || mismatchErr.Error() != wantMismatch {
		t.Errorf("planTB(length mismatch) = %v, want %q", mismatchErr, wantMismatch)
	}

	unknownCheck := Check{
		Target: ".cui-console-btn",
		Props:  []string{"color"},
		TB:     []string{"nonexistent-token-name"},
	}
	if _, unknownErr := planTB(label, unknownCheck); unknownErr == nil {
		t.Errorf("planTB(unknown token) = nil, want missing token error")
	}

	validCheck := Check{
		Target: ".cui-console-btn",
		Props:  []string{"box-height", "box-x", "outline-style"},
		TB:     []string{"border-focus-brand-width", "border-rule-width", "border-focus-brand-style"},
	}
	gotQueries, err := planTB(label, validCheck)
	wantQueries := []tbQuery{
		{
			prop:    "box-height",
			cssProp: "height",
			value:   "3px",
			name:    label + " box-height is App Store Connect's --tb-border-focus-brand-width",
		},
		{
			prop:    "box-x",
			cssProp: "width",
			value:   "0.5px",
			name:    label + " box-x is App Store Connect's --tb-border-rule-width",
		},
		{
			prop:    "outline-style",
			cssProp: "outline-style",
			value:   "solid",
			name:    label + " outline-style is App Store Connect's --tb-border-focus-brand-style",
		},
	}
	if err != nil || !slices.Equal(gotQueries, wantQueries) {
		t.Errorf("planTB(valid) = (%+v, %v), want (%+v, nil)", gotQueries, err, wantQueries)
	}
}

func TestGoldenCodecRecorderAndVerifier(t *testing.T) {
	t.Parallel()
	var emptyRecorder goldenRecorder
	if got := string(emptyRecorder.bytes()); got != "{}\n" {
		t.Errorf("empty goldenRecorder.bytes() = %q, want %q", got, "{}\n")
	}

	var recorder goldenRecorder
	recorder.record("icon | .cui-btn > svg & path | 1200 | fill", "currentColor")
	recorder.record("type | .cui-btn | 1200 | font-family", "\"Noto Sans TC\", 繁體")
	recorder.record("escapes | .cui-btn | 1200 | content", "a\\b\bc\fd\ne\rf\tg\x00h\x1f")
	// @invariant: recording an existing key again updates its value in place without moving its key position
	recorder.record("icon | .cui-btn > svg & path | 1200 | fill", "rgb(29, 29, 31)")

	gotJSON := string(recorder.bytes())
	wantJSON := "{\n" +
		" \"icon | .cui-btn > svg & path | 1200 | fill\": \"rgb(29, 29, 31)\",\n" +
		" \"type | .cui-btn | 1200 | font-family\": \"\\\"Noto Sans TC\\\", 繁體\",\n" +
		" \"escapes | .cui-btn | 1200 | content\": \"a\\\\b\\bc\\fd\\ne\\rf\\tg\\u0000h\\u001f\"\n" +
		"}\n"
	if gotJSON != wantJSON {
		t.Errorf("goldenRecorder.bytes() =\n%s\nwant:\n%s", gotJSON, wantJSON)
	}

	parsed, err := parseGolden("btn/golden.json", []byte(gotJSON))
	wantParsed := map[string]string{
		"icon | .cui-btn > svg & path | 1200 | fill": "rgb(29, 29, 31)",
		"type | .cui-btn | 1200 | font-family":       "\"Noto Sans TC\", 繁體",
		"escapes | .cui-btn | 1200 | content":        "a\\b\bc\fd\ne\rf\tg\x00h\x1f",
	}
	if err != nil || !maps.Equal(parsed, wantParsed) {
		t.Errorf("parseGolden(recorded) = (%v, %v), want (%v, nil)", parsed, err, wantParsed)
	}

	if _, badErr := parseGolden("/tmp/btn/golden.json", []byte("{bad")); badErr == nil || !strings.HasPrefix(badErr.Error(), "/tmp/btn/golden.json: ") {
		t.Errorf("parseGolden(invalid) = %v, want prefix \"/tmp/btn/golden.json: \"", badErr)
	}

	tempDir := t.TempDir()
	missingMap, missingErr := loadGolden(filepath.Join(tempDir, "golden.json"))
	if missingErr != nil || len(missingMap) != 0 {
		t.Errorf("loadGolden(missing) = (%v, %v), want (empty map, nil)", missingMap, missingErr)
	}

	verifier := newGoldenVerifier("btn", map[string]string{
		"z-unused | .cui-btn | 1200 | color":    "rgb(0, 0, 0)",
		"default | .cui-btn | 1200 | display":   "inline-flex",
		"a-unused | .cui-btn | 390 | font-size": "14px",
	}, chromiumGolden, recordHint(chromiumRecord, filepath.Join(kit.Root, "components", "console", "btn")))

	gotChecks := verifier.check(
		"default",
		Check{Target: ".cui-btn", Props: []string{"display", "gap"}, Golden: "kit layout"},
		1200,
		map[string]string{"display": "flex", "gap": "8px"},
	)
	wantChecks := []assertion{
		{
			name: "btn default: .cui-btn at 1200px display is held to its recorded value in golden.json (kit layout)",
			got:  "flex",
			want: "inline-flex",
		},
		{
			name: "btn default: .cui-btn at 1200px gap has a value recorded in golden.json (UPDATE_GOLDEN=1 go run ./scripts/docker go test -count=1 -tags browser ./components/console/btn)",
			got:  "none",
			want: "recorded",
		},
	}
	if !slices.Equal(gotChecks, wantChecks) {
		t.Errorf("verifier.check() = %+v, want %+v", gotChecks, wantChecks)
	}

	wantUnused := []string{
		`btn golden.json holds "a-unused | .cui-btn | 390 | font-size", which no check reads (a check was removed or renamed): re-record the file with UPDATE_GOLDEN=1 go run ./scripts/docker go test -count=1 -tags browser ./components/console/btn`,
		`btn golden.json holds "z-unused | .cui-btn | 1200 | color", which no check reads (a check was removed or renamed): re-record the file with UPDATE_GOLDEN=1 go run ./scripts/docker go test -count=1 -tags browser ./components/console/btn`,
	}
	if gotUnused := verifier.unused(); !slices.Equal(gotUnused, wantUnused) {
		t.Errorf("verifier.unused() = %q, want %q", gotUnused, wantUnused)
	}
}

// @invariant: a case that skips is one that ran and did not fail, as the Safari round's cases left to Chromium are
func TestRunCases(t *testing.T) {
	var ran []string
	ranCount, failed := runCases(t, []Case{{Name: "passes"}, {Name: "skips"}}, func(t *testing.T, testCase Case) {
		ran = append(ran, testCase.Name)
		if testCase.Name == "skips" {
			t.Skip("left to Chromium (input)")
		}
	})
	if ranCount != len(ran) || failed != 0 {
		t.Errorf("runCases(%d run, one skipping) = (%d ran, %d failed), want (%d, 0)", len(ran), ranCount, failed, len(ran))
	}
}

// @invariant: what becomes of a run's record for its cases: written from those that ran unless one failed, when it
// is held back; read for values no check read by a verification alone; -run matching no case refused, recording or not
func TestPlanRecord(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		ran       int
		failed    int
		runFilter string
		update    bool
		want      recordPlan
	}{
		{name: "-run matching no case", ran: 0, runFilter: "Btn/click", want: refusedRun},
		{name: "-run matching no case, recording", ran: 0, runFilter: "Btn/click", update: true, want: refusedRun},
		{name: "every case passed, recording", ran: 3, update: true, want: writeRecord},
		{name: "a case died, recording", ran: 3, failed: 1, update: true, want: holdRecord},
		{name: "two cases failed, recording", ran: 3, failed: 2, update: true, want: holdRecord},
		{name: "no case, recording", update: true, want: writeRecord},
		{name: "whole verification", ran: 3, want: readStale},
		{name: "whole verification, a case failed", ran: 3, failed: 1, want: readStale},
		{name: "no case, verifying", want: readStale},
		{name: "verification under -run", ran: 2, runFilter: "Btn/click", want: leaveRecord},
	} {
		if got := planRecord(tc.ran, tc.failed, tc.runFilter, tc.update); got != tc.want {
			t.Errorf("planRecord(%s) = %d, want %d", tc.name, got, tc.want)
		}
	}
}
