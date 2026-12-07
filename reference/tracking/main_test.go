package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/reference"
)

func syntheticMeasureResult(browser string, deltaEm float64) result {
	rows := make([]row, 0, len(scale)*len(weights))
	for _, entry := range scale {
		size := float64(entry.size)
		offsetPx := deltaEm * sampleRunes * size
		for _, weight := range weights {
			textWidth := 500.0
			displayWidth := 520.0
			sysWidth := displayWidth + offsetPx
			if entry.cut == "Text" {
				sysWidth = textWidth + offsetPx
			}
			rows = append(rows, row{
				Size:     size,
				Weight:   float64(weight),
				Text:     textWidth,
				Display:  displayWidth,
				System:   sysWidth,
				Families: nil,
				Web:      0,
				Inter:    0,
				Inter0:   0,
				Web0:     0,
			})
		}
	}
	return result{Browser: browser, UA: browser + "/1.0", Rows: rows}
}

func syntheticInterResult(deltaEm, inter0DeltaEm float64) result {
	rows := make([]row, 0, len(scale)*len(weights))
	for _, entry := range scale {
		size := float64(entry.size)
		for _, weight := range weights {
			web := 500.0
			web0 := 510.0
			rows = append(rows, row{
				Size:     size,
				Weight:   float64(weight),
				Text:     0,
				Display:  0,
				System:   0,
				Families: nil,
				Web:      web,
				Inter:    web + deltaEm*sampleRunes*size,
				Inter0:   web0 + inter0DeltaEm*sampleRunes*size,
				Web0:     web0,
			})
		}
	}
	return result{Browser: "Safari", UA: "Safari/1.0", Rows: rows}
}

func TestDeriveTable(t *testing.T) {
	safari := syntheticMeasureResult("Safari", 0.004)
	chrome := syntheticMeasureResult("Chrome", 0.002)

	got, err := deriveTable(safari, chrome)
	if err != nil {
		t.Fatalf("deriveTable returned unexpected error: %v", err)
	}
	if len(got.rows) != len(scale) {
		t.Fatalf("len(derived.rows) = %d, want %d", len(got.rows), len(scale))
	}
	if math.Abs(got.maxGap-0.002) > 1e-12 {
		t.Errorf("derived.maxGap = %v, want 0.002", got.maxGap)
	}

	var wantRows []reference.Tracking
	for _, entry := range scale {
		wantEm := math.Round((entry.letterSpacing-0.003)*1e4) / 1e4
		wantRows = append(wantRows, reference.Tracking{Size: entry.size, Em: wantEm})
	}
	if !slices.Equal(got.rows, wantRows) {
		t.Errorf("derived.rows = %v, want %v", got.rows, wantRows)
	}

	source := string(got.source)
	for _, wantSubstr := range []string{
		"package table",
		"var CUITracking = []reference.Tracking{",
		"{Size: 12, Em: -0.013},",
		"{Size: 19, Em: 0.009},",
	} {
		if !strings.Contains(source, wantSubstr) {
			t.Errorf("derived.source missing %q:\n%s", wantSubstr, source)
		}
	}

	incompleteChrome := result{Browser: "Chrome", UA: "Chrome/1.0", Rows: chrome.Rows[:len(chrome.Rows)-1]}
	if _, err := deriveTable(safari, incompleteChrome); err == nil {
		t.Errorf("deriveTable with missing Chrome row = nil error, want error")
	}
}

func TestFormatTables(t *testing.T) {
	safari := syntheticMeasureResult("Safari", 0.002)
	chrome := syntheticMeasureResult("Chrome", -0.001)
	ios := syntheticMeasureResult("iOS", 0.0)
	inter := syntheticInterResult(-0.005, 0.001)

	tracking := make([]reference.Tracking, 0, len(scale))
	for _, entry := range scale {
		tracking = append(tracking, reference.Tracking{Size: entry.size, Em: entry.letterSpacing})
	}

	got, err := formatTables(safari, chrome, ios, inter, tracking)
	if err != nil {
		t.Fatalf("formatTables returned unexpected error: %v", err)
	}
	for _, wantSubstr := range []string{
		"| size | apple.com cut | apple.com letter-spacing | Δ at 400 (Safari / Chrome / iOS) | Δ at 600 (Safari / Chrome / iOS) | ciderui letter-spacing |",
		"| 12px | Text | −0.0100 | +0.0020 / −0.0010 / +0.0000 | +0.0020 / −0.0010 / +0.0000 | −0.0100 |",
		"| 19px | Display | +0.0120 | +0.0020 / −0.0010 / +0.0000 | +0.0020 / −0.0010 / +0.0000 | +0.0120 |",
		"| size | Δ at 400 | Δ at 600 | Inter alone at 400 | Inter alone at 600 |",
		"| 12px | −0.0050 | −0.0050 | −0.0110 | −0.0110 |",
	} {
		if !strings.Contains(got, wantSubstr) {
			t.Errorf("formatTables output missing %q:\n%s", wantSubstr, got)
		}
	}

	incompleteInter := result{Browser: "Safari", UA: "Safari/1.0", Rows: inter.Rows[:1]}
	if partial, err := formatTables(safari, chrome, ios, incompleteInter, tracking); err == nil {
		t.Errorf("formatTables with missing inter row = nil error, want error")
	} else if partial != "" {
		t.Errorf("formatTables on error returned non-empty output: %q", partial)
	}

	if _, err := formatTables(safari, chrome, ios, inter, tracking[:len(tracking)-1]); err == nil {
		t.Errorf("formatTables with missing tracking size = nil error, want error")
	}
}

func TestAnalyzeVerify(t *testing.T) {
	stack := `-apple-system, BlinkMacSystemFont, "Inter", sans-serif`
	families := []string{"system-ui", "-apple-system", "BlinkMacSystemFont", stack}
	size := 17.0
	web := 500.0
	withinPx := 0.0005 * sampleRunes * size
	outsidePx := 0.0025 * sampleRunes * size

	passing := result{
		Browser: "Safari",
		UA:      "Safari/1.0",
		Rows: []row{
			{
				Size:    size,
				Weight:  400,
				Text:    0,
				Display: 0,
				System:  0,
				Web:     web,
				Inter:   0,
				Inter0:  0,
				Web0:    0,
				Families: map[string]float64{
					"system-ui":          web + withinPx,
					"-apple-system":      web + withinPx,
					"BlinkMacSystemFont": web - withinPx,
					stack:                web + withinPx,
				},
			},
		},
	}
	gotPass, report := analyzeVerify("Safari", passing, stack, families)
	if !gotPass {
		t.Errorf("analyzeVerify(passing) = false, want true\n%s", report)
	}
	if !strings.Contains(report, "PASS:") || !strings.Contains(report, "the stack ("+stack+"): 0.0005em within 0.0015") {
		t.Errorf("analyzeVerify(passing) report missing expected summary:\n%s", report)
	}

	failing := result{
		Browser: "Safari",
		UA:      "Safari/1.0",
		Rows: []row{
			{
				Size:    size,
				Weight:  400,
				Text:    0,
				Display: 0,
				System:  0,
				Web:     web,
				Inter:   0,
				Inter0:  0,
				Web0:    0,
				Families: map[string]float64{
					"system-ui":          web,
					"-apple-system":      web,
					"BlinkMacSystemFont": web,
					stack:                web + outsidePx,
				},
			},
		},
	}
	gotPass, report = analyzeVerify("Safari", failing, stack, families)
	if gotPass {
		t.Errorf("analyzeVerify(failing) = true, want false\n%s", report)
	}
	if !strings.Contains(report, "FAIL:") || !strings.Contains(report, "the stack ("+stack+"): 0.0025em OUTSIDE 0.0015") {
		t.Errorf("analyzeVerify(failing) report missing expected failure summary:\n%s", report)
	}

	missingStack := result{
		Browser: "Safari",
		UA:      "Safari/1.0",
		Rows: []row{
			{
				Size:    size,
				Weight:  400,
				Text:    0,
				Display: 0,
				System:  0,
				Web:     web,
				Inter:   0,
				Inter0:  0,
				Web0:    0,
				Families: map[string]float64{
					"system-ui":          web,
					"-apple-system":      web,
					"BlinkMacSystemFont": web,
				},
			},
		},
	}
	gotPass, report = analyzeVerify("Safari", missingStack, stack, families)
	if gotPass {
		t.Errorf("analyzeVerify(missingStack) = true, want false\n%s", report)
	}
	if !strings.Contains(report, "NaN") || !strings.Contains(report, "FAIL:") {
		t.Errorf("analyzeVerify(missingStack) report missing NaN/FAIL:\n%s", report)
	}
}

// MODE names one of the three modes, and an unset or other value is refused: never a default,
// which would have run measure over its record
func TestModeOf(t *testing.T) {
	for _, tc := range []struct {
		named string
		want  mode
	}{{"measure", modeMeasure}, {"verify", modeVerify}, {"inter", modeInter}} {
		got, err := modeOf(tc.named)
		if err != nil || got != tc.want {
			t.Errorf("modeOf(%q) = (%q, %v), want (%q, nil)", tc.named, got, err, tc.want)
		}
	}
	for _, named := range []string{"", "Measure", "tables"} {
		want := fmt.Sprintf("MODE=%s: no such mode (measure, verify, inter)", named)
		if got, err := modeOf(named); err == nil || err.Error() != want || got != "" {
			t.Errorf("modeOf(%q) = (%q, %v), want (%q, %s)", named, got, err, "", want)
		}
	}
}

// a measurement of no rows passes nothing: in no mode was anything held to a mark
func TestAnalysisRefusesAResultWithNoRows(t *testing.T) {
	for _, m := range []mode{modeMeasure, modeVerify, modeInter} {
		pass, report, err := analysis(m, "Safari", result{Browser: "Safari", UA: "", Rows: nil}, "", nil)
		if err == nil || err.Error() != "tracking: Safari measured no rows" {
			t.Errorf("analysis(%s, a result of no rows) error = %v, want %q", m, err, "tracking: Safari measured no rows")
		}
		if pass || report != "" {
			t.Errorf("analysis(%s, a result of no rows) = (%t, %q), want (false, \"\")", m, pass, report)
		}
	}
}

// analysis gives each mode its own verdict and report: system-ui against apple.com's cut, the
// kit's stack within its tolerance, Inter drawn
func TestAnalysisGivesEachModeItsVerdictAndReport(t *testing.T) {
	stack := `-apple-system, BlinkMacSystemFont, "Inter", sans-serif`
	families := []string{"system-ui", stack}
	verified := result{Browser: "Safari", UA: "Safari/1.0", Rows: []row{{
		Size: 17, Weight: 400, Text: 0, Display: 0, System: 0, Families: map[string]float64{"system-ui": 500.5, stack: 500.5}, Web: 500, Inter: 0, Inter0: 0, Web0: 0,
	}}}
	undrawn := syntheticInterResult(0, 0)
	undrawn.Rows = undrawn.Rows[:1]
	undrawn.Rows[0].Inter0 = 0
	cases := []struct {
		name     string
		mode     mode
		measured result
		wantPass bool
		wantLine string
	}{
		{name: "measure, system-ui off the cut", mode: modeMeasure, measured: syntheticMeasureResult("Safari", 0.01), wantPass: false, wantLine: "FAIL: system-ui off apple.com's cut by 0.003em or more somewhere"},
		{name: "measure, system-ui within", mode: modeMeasure, measured: syntheticMeasureResult("Safari", 0.001), wantPass: true, wantLine: "PASS: system-ui within 0.003em of apple.com's cut at every size"},
		{name: "verify, the stack on apple.com's widths", mode: modeVerify, measured: verified, wantPass: true, wantLine: "PASS: the kit's font stack at ciderui's letter-spacing lands on apple.com's widths"},
		{name: "inter, drawn", mode: modeInter, measured: syntheticInterResult(-0.005, 0.001), wantPass: true, wantLine: "worst |Δ| Inter at ciderui's letter-spacing: 0.0050em a character"},
		{name: "inter, not drawn", mode: modeInter, measured: undrawn, wantPass: false, wantLine: "worst |Δ| Inter at ciderui's letter-spacing: 0.0000em a character"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pass, report, err := analysis(tc.mode, tc.measured.Browser, tc.measured, stack, families)
			if err != nil {
				t.Fatalf("analysis(%s, %s) error = %v, want nil", tc.mode, tc.measured.Browser, err)
			}
			if pass != tc.wantPass {
				t.Errorf("analysis(%s, %s) pass = %t, want %t\n%s", tc.mode, tc.measured.Browser, pass, tc.wantPass, report)
			}
			if !strings.Contains(report, tc.wantLine) {
				t.Errorf("analysis(%s, %s) report lacks %q:\n%s", tc.mode, tc.measured.Browser, tc.wantLine, report)
			}
		})
	}
}
