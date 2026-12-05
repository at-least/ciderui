package main

import (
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
