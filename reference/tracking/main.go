// Command tracking: how far system-ui's widths sit from apple.com's own cut (SF Pro
// Text, SF Pro Display) at apple.com's sizes, and the letter-spacing that lands the
// kit's font stack on them. One step a run:
//
//	BROWSER=safari|ios|chrome|chromium|firefox MODE=measure|verify|inter go run ./reference/tracking run
//	    the page is https://www.apple.com/ (the browsers: internal/probe); the
//	    result is results/<browser>-<mode>.json, then analyzed
//	BROWSER=… MODE=… go run ./reference/tracking analyze
//	    run's analysis of the results/<browser>-<mode>.json written before
//	go run ./reference/tracking derive
//	    table/table.go, the table (table.CUITracking), from the Safari and Chrome
//	    measurements
//	go run ./reference/tracking tables
//	    MEASURED.md's two tables, from results/ and the table
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/reference"
	"github.com/at-least/ciderui/reference/tracking/table"
)

// apple.com's scale (measured, ../apple.com/: the store's t- ladder and the
// home page's 56px): the size, the cut it sets at that size, and
// its letter-spacing in em. 32px and 48px are the store's and the product
// page's (+0.004em, -0.003em), not the home page's (+0.002em, -0.002em).
var scale = []struct {
	size          int
	cut           string
	letterSpacing float64
}{
	{12, "Text", -0.01},
	{14, "Text", -0.016},
	{17, "Text", -0.022},
	{19, "Display", 0.012},
	{21, "Display", 0.011},
	{24, "Display", 0.009},
	{28, "Display", 0.007},
	{32, "Display", 0.004},
	{40, "Display", 0},
	{48, "Display", -0.003},
	{56, "Display", -0.005},
	{64, "Display", -0.009},
	{80, "Display", -0.015},
	{96, "Display", -0.015},
}

func scaleAt(size float64) (cut string, letterSpacing float64, err error) {
	for _, entry := range scale {
		if float64(entry.size) == size {
			return entry.cut, entry.letterSpacing, nil
		}
	}
	return "", 0, fmt.Errorf("tracking: no size %v in the scale", size)
}

var weights = []int{400, 600}

const sample = "Sphinx of black quartz judge my vow 0123456789 AVATAR Wave"

// the face MODE=inter adds to apple.com's page, from the repository's root
const interFont = "fonts/inter-roman-latin.woff2"

// decided before the run: system-ui matches apple.com's cut within 0.003em per
// character (apple.com's smallest nonzero letter-spacing is 0.002em)
const tolerance = 0.003

// verify: decided before the run, the kit's own font stack (tokens.css's
// --cui-font, whichever of its names the browser has: -apple-system in
// Safari, BlinkMacSystemFont in Chrome, which has no -apple-system) at
// ciderui's letter-spacing within 0.0015em per character of apple.com's text
// (the table averages two weights and two browsers; at 56px 0.0015em is 0.08px
// a character); each name read beside it, system-ui too, which derived it
const verifyTolerance = 0.0015

var cuiFont = regexp.MustCompile(`--cui-font:\s*([^;]+);`)

func fontStack(repo kit.Repo) (stack string, families []string, err error) {
	css, err := os.ReadFile(filepath.Join(repo.Root, "tokens.css"))
	if err != nil {
		return "", nil, err
	}
	match := cuiFont.FindStringSubmatch(string(css))
	if len(match) < 2 {
		return "", nil, fmt.Errorf("tokens.css: no --cui-font declaration")
	}
	stack = match[1]
	return stack, []string{"system-ui", "-apple-system", "BlinkMacSystemFont", stack}, nil
}

type row struct {
	Size     float64            `json:"size"`
	Weight   float64            `json:"weight"`
	Text     float64            `json:"text"`
	Display  float64            `json:"display"`
	System   float64            `json:"sys"`
	Families map[string]float64 `json:"fams"`
	Web      float64            `json:"web"`
	Inter    float64            `json:"inter"`
	Inter0   float64            `json:"inter0"`
	Web0     float64            `json:"web0"`
}

type result struct {
	Browser string `json:"browser"`
	UA      string `json:"ua"`
	Rows    []row  `json:"rows"`
}

func (r result) find(size, weight float64) (row, error) {
	for _, entry := range r.Rows {
		if entry.Size == size && entry.Weight == weight {
			return entry, nil
		}
	}
	return row{}, fmt.Errorf("tracking: %s has no row at %vpx and %v", r.Browser, size, weight)
}

var sampleRunes = float64(utf8.RuneCountInString(sample))

func emDelta(pxDelta, size float64) float64 { return pxDelta / (sampleRunes * size) }

func cutDelta(entry row, cut string) float64 {
	against := entry.Display
	if cut == "Text" {
		against = entry.Text
	}
	return emDelta(entry.System-against, entry.Size)
}

// JavaScript's Number.prototype.toFixed: of the two nearest, the larger in
// magnitude where x lies halfway, which strconv's 'f' (to the even one) is not
func toFixed(value float64, digits int) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return strconv.FormatFloat(value, 'g', -1, 64)
	}
	if value < 0 {
		return "-" + toFixed(-value, digits)
	}
	exact := new(big.Float).SetFloat64(value).Text('f', 1100)
	whole, frac, _ := strings.Cut(exact, ".")
	kept, rest := frac[:digits], frac[digits:]
	rounded, ok := new(big.Int).SetString(whole+kept, 10)
	if !ok {
		return exact
	}
	if rest[0] >= '5' {
		rounded.Add(rounded, big.NewInt(1))
	}
	text := rounded.String()
	if len(text) <= digits {
		text = strings.Repeat("0", digits-len(text)+1) + text
	}
	if digits == 0 {
		return text
	}
	return text[:len(text)-digits] + "." + text[len(text)-digits:]
}

func signed(value float64) string {
	if value >= 0 {
		return "+" + toFixed(value, 4)
	}
	return toFixed(value, 4)
}

func number(value float64) string { return string(ojson.Float(value)) }

func padStart(text string, width int) string {
	return strings.Repeat(" ", max(0, width-utf8.RuneCountInString(text))) + text
}

func padEnd(text string, width int) string {
	return text + strings.Repeat(" ", max(0, width-utf8.RuneCountInString(text)))
}

func analyze(label string, measured result) (bool, string, error) {
	var out strings.Builder
	fmt.Fprintf(&out, "\n%s\n%s\n", label, measured.UA)
	out.WriteString("size weight cut      apple-ls  Δ(sys−cut)em  Δ(sys−Text)  Δ(sys−Display)  ok\n")
	pass := true
	for _, entry := range measured.Rows {
		cut, ls, err := scaleAt(entry.Size)
		if err != nil {
			return false, "", err
		}
		delta := cutDelta(entry, cut)
		ok := math.Abs(delta) < tolerance
		pass = pass && ok
		yes := "NO"
		if ok {
			yes = "yes"
		}
		fmt.Fprintf(&out, "%s %s %s %s  %s  %s  %s  %s\n",
			padStart(number(entry.Size), 4),
			padStart(number(entry.Weight), 6),
			padEnd(cut, 8),
			padStart(signed(ls), 8),
			padStart(signed(delta), 12),
			padStart(signed(emDelta(entry.System-entry.Text, entry.Size)), 11),
			padStart(signed(emDelta(entry.System-entry.Display, entry.Size)), 14),
			yes,
		)
	}
	if pass {
		fmt.Fprintf(&out, "PASS: system-ui within %sem of apple.com's cut at every size\n", number(tolerance))
	} else {
		fmt.Fprintf(&out, "FAIL: system-ui off apple.com's cut by %sem or more somewhere\n", number(tolerance))
	}
	return pass, out.String(), nil
}

func analyzeVerify(label string, measured result, stack string, families []string) (bool, string) {
	var out strings.Builder
	fmt.Fprintf(&out, "\n%s\n%s\n", label, measured.UA)
	out.WriteString("Δ(name at ciderui ls − apple.com cut at apple.com ls), em per character\n")
	out.WriteString("size weight")
	for _, family := range families {
		name := family
		if family == stack {
			name = "the stack"
		}
		out.WriteString(padStart(name, 20))
	}
	out.WriteByte('\n')
	worst := map[string]float64{}
	for _, entry := range measured.Rows {
		var cells strings.Builder
		for _, family := range families {
			// an unread name is NaN: its column prints NaN and the run fails
			fam, ok := entry.Families[family]
			if !ok {
				fam = math.NaN()
			}
			delta := emDelta(fam-entry.Web, entry.Size)
			worst[family] = math.Max(worst[family], math.Abs(delta))
			cells.WriteString(padStart(signed(delta), 20))
		}
		fmt.Fprintf(&out, "%s %s%s\n", padStart(number(entry.Size), 4), padStart(number(entry.Weight), 6), cells.String())
	}
	for _, family := range families {
		name := family
		if family == stack {
			name = "the stack (" + stack + ")"
		}
		within := "OUTSIDE"
		if worst[family] < verifyTolerance {
			within = "within"
		}
		fmt.Fprintf(&out, "worst |Δ| %s: %sem %s %s\n", name, toFixed(worst[family], 4), within, number(verifyTolerance))
	}
	pass := worst[stack] < verifyTolerance
	if pass {
		out.WriteString("PASS: the kit's font stack at ciderui's letter-spacing lands on apple.com's widths\n")
	} else {
		out.WriteString("FAIL: the kit's font stack at ciderui's letter-spacing misses apple.com's widths\n")
	}
	return pass, out.String()
}

// inter: no pass mark for the distance, which is what is being measured; the
// run fails only if Inter did not load (inter.js throws) or drew nothing.
func analyzeInter(label string, measured result) (bool, string, error) {
	var out strings.Builder
	fmt.Fprintf(&out, "\n%s\n%s\n", label, measured.UA)
	out.WriteString("size weight  Δ(Inter at ciderui ls − apple.com)  Inter alone: ls to land on apple.com\n")
	drew := true
	worst := math.Inf(-1)
	for _, entry := range measured.Rows {
		drew = drew && entry.Inter0 > 0
		delta := emDelta(entry.Inter-entry.Web, entry.Size)
		_, ls, err := scaleAt(entry.Size)
		if err != nil {
			return false, "", err
		}
		own := ls - emDelta(entry.Inter0-entry.Web0, entry.Size)
		worst = math.Max(worst, math.Abs(delta))
		fmt.Fprintf(&out, "%s %s  %s  %s\n", padStart(number(entry.Size), 4), padStart(number(entry.Weight), 6), padStart(signed(delta), 33), padStart(signed(own), 36))
	}
	fmt.Fprintf(&out, "worst |Δ| Inter at ciderui's letter-spacing: %sem a character\n", toFixed(worst, 4))
	return drew, out.String(), nil
}

type mode string

const (
	modeMeasure mode = "measure"
	modeVerify  mode = "verify"
	modeInter   mode = "inter"
)

func modeOf(named string) (mode, error) {
	switch m := mode(named); m {
	case modeMeasure, modeVerify, modeInter:
		return m, nil
	}
	return "", fmt.Errorf("MODE=%s: no such mode (measure, verify, inter)", named)
}

func analysis(m mode, label string, measured result, stack string, families []string) (bool, string, error) {
	if len(measured.Rows) == 0 {
		return false, "", fmt.Errorf("tracking: %s measured no rows", label)
	}
	var (
		pass   bool
		report string
		err    error
	)
	switch m {
	case modeMeasure:
		pass, report, err = analyze(label, measured)
	case modeVerify:
		pass, report = analyzeVerify(label, measured, stack, families)
	case modeInter:
		pass, report, err = analyzeInter(label, measured)
	}
	return pass, report, err
}

func main() {
	browserName, mode := os.Getenv("BROWSER"), os.Getenv("MODE")
	steps := map[string]func(kit.Repo) (bool, error){
		"run": func(repo kit.Repo) (bool, error) { return run(repo, browserName, mode) },
		"analyze": func(repo kit.Repo) (bool, error) {
			return reanalyze(repo, repo.ResultsDir("tracking"), browserName, mode)
		},
		"derive": derive,
		"tables": tables,
	}
	if len(os.Args) < 2 || steps[os.Args[1]] == nil {
		fmt.Fprintln(os.Stderr, "usage: go run ./reference/tracking run|analyze|derive|tables")
		os.Exit(2)
	}
	repo, err := kit.FindRepo(".")
	var pass bool
	if err == nil {
		pass, err = steps[os.Args[1]](repo)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, probe.ErrNoBrowser) {
			os.Exit(2)
		}
		os.Exit(1)
	}
	if !pass {
		os.Exit(1)
	}
}

func dir(repo kit.Repo, name string) string {
	return filepath.Join(repo.ReferenceDir("tracking"), name)
}

// load reads <name>.json in the results directory given
func load(results, name string) (result, error) {
	var loaded result
	raw, err := os.ReadFile(filepath.Join(results, name+".json"))
	if err != nil {
		return loaded, err
	}
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return loaded, fmt.Errorf("results/%s.json: %w", name, err)
	}
	return loaded, nil
}

func tableJSON(rows []reference.Tracking) ojson.Object {
	obj := ojson.Object{}
	for _, entry := range rows {
		obj = append(obj, ojson.Member{Key: strconv.Itoa(entry.Size), Value: ojson.Float(entry.Em)})
	}
	return obj
}

func intArray(values []int) ojson.Array {
	arr := ojson.Array{}
	for _, value := range values {
		arr = append(arr, ojson.Float(float64(value)))
	}
	return arr
}

func stringArray(values []string) ojson.Array {
	arr := ojson.Array{}
	for _, value := range values {
		arr = append(arr, ojson.String(value))
	}
	return arr
}

func scaleJSON() ojson.Object {
	obj := ojson.Object{}
	for _, entry := range scale {
		obj = append(obj, ojson.Member{Key: strconv.Itoa(entry.size), Value: ojson.Array{ojson.String(entry.cut), ojson.Float(entry.letterSpacing)}})
	}
	return obj
}

// browserName and mode are BROWSER's and MODE's values
func run(repo kit.Repo, browserName, mode string) (bool, error) {
	browser, err := probe.Browser(browserName)
	if err != nil {
		return false, err
	}
	runMode, err := modeOf(mode)
	if err != nil {
		return false, err
	}
	src, err := os.ReadFile(dir(repo, string(runMode)+".js"))
	if err != nil {
		return false, err
	}
	var (
		args     ojson.Array
		stack    string
		families []string
	)
	switch runMode {
	case modeMeasure:
		sizes := []int{}
		for _, entry := range scale {
			sizes = append(sizes, entry.size)
		}
		args = ojson.Array{intArray(sizes), intArray(weights), ojson.String(sample)}
	case modeVerify:
		stack, families, err = fontStack(repo)
		if err != nil {
			return false, err
		}
		args = ojson.Array{scaleJSON(), tableJSON(table.CUITracking), intArray(weights), ojson.String(sample), stringArray(families)}
	case modeInter:
		fontBytes, fontErr := os.ReadFile(filepath.Join(repo.Root, interFont))
		if fontErr != nil {
			return false, fontErr
		}
		args = ojson.Array{scaleJSON(), tableJSON(table.CUITracking), intArray(weights), ojson.String(sample), ojson.String(base64.StdEncoding.EncodeToString(fontBytes))}
	}
	expr := fmt.Sprintf("(async () => {\n%s\nreturn %s(...%s);\n})()", src, runMode, ojson.Marshal(args))
	page, err := probe.Open(browser, "https://www.apple.com/", &probe.Options{Safari: probe.FreshSafari})
	if err != nil {
		return false, err
	}
	raw, err := page.Run(expr)
	if cerr := page.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return false, err
	}
	got, ok := raw.(ojson.Object)
	if !ok {
		return false, fmt.Errorf("%s() gave %T", runMode, raw)
	}
	record := ojson.Object{{Key: "browser", Value: ojson.String(page.Label())}, {Key: "date", Value: probe.Date()}}.With(got...)
	if recErr := probe.Record(repo.ResultsDir("tracking"), browser+"-"+string(runMode)+".json", record); recErr != nil {
		return false, recErr
	}
	var measured result
	if unmarshalErr := json.Unmarshal(ojson.Marshal(got), &measured); unmarshalErr != nil {
		return false, unmarshalErr
	}
	pass, report, err := analysis(runMode, page.Label(), measured, stack, families)
	if err != nil {
		return false, err
	}
	fmt.Print(report)
	return pass, nil
}

// browserName and mode are BROWSER's and MODE's values
func reanalyze(repo kit.Repo, results, browserName, mode string) (bool, error) {
	browser, err := probe.Browser(browserName)
	if err != nil {
		return false, err
	}
	runMode, err := modeOf(mode)
	if err != nil {
		return false, err
	}
	measured, err := load(results, browser+"-"+string(runMode))
	if err != nil {
		return false, err
	}
	var (
		stack    string
		families []string
	)
	if runMode == modeVerify {
		stack, families, err = fontStack(repo)
		if err != nil {
			return false, err
		}
	}
	pass, report, err := analysis(runMode, measured.Browser, measured, stack, families)
	if err != nil {
		return false, err
	}
	fmt.Print(report)
	return pass, nil
}

type derivedTable struct {
	rows   []reference.Tracking
	maxGap float64
	source []byte
}

// the letter-spacing system-ui needs per size: apple.com's value minus the measured Δ, averaged over both
// browsers and both weights
func deriveTable(safari, chrome result) (derivedTable, error) {
	maxGap := 0.0
	var rows []reference.Tracking
	for _, entry := range scale {
		var deltas []float64
		for _, weight := range weights {
			saRow, err := safari.find(float64(entry.size), float64(weight))
			if err != nil {
				return derivedTable{}, err
			}
			chRow, err := chrome.find(float64(entry.size), float64(weight))
			if err != nil {
				return derivedTable{}, err
			}
			sa := cutDelta(saRow, entry.cut)
			ch := cutDelta(chRow, entry.cut)
			maxGap = math.Max(maxGap, math.Abs(sa-ch))
			deltas = append(deltas, sa, ch)
		}
		sum := deltas[0]
		for _, delta := range deltas[1:] {
			sum += delta
		}
		mean := sum / float64(len(deltas))
		em, err := strconv.ParseFloat(toFixed(entry.letterSpacing-mean, 4), 64)
		if err != nil {
			return derivedTable{}, err
		}
		rows = append(rows, reference.Tracking{Size: entry.size, Em: em})
	}
	source, err := tableFile(rows)
	if err != nil {
		return derivedTable{}, err
	}
	return derivedTable{rows: rows, maxGap: maxGap, source: source}, nil
}

func derive(repo kit.Repo) (bool, error) {
	safari, err := load(repo.ResultsDir("tracking"), "safari-measure")
	if err != nil {
		return false, err
	}
	chrome, err := load(repo.ResultsDir("tracking"), "chrome-measure")
	if err != nil {
		return false, err
	}
	derived, err := deriveTable(safari, chrome)
	if err != nil {
		return false, err
	}
	fmt.Println(safari.Browser + " | " + chrome.Browser)
	fmt.Println("max |Δ safari − Δ chrome| over all sizes and weights:", toFixed(derived.maxGap, 5), "em")
	fmt.Println("letter-spacing for system-ui (em):", string(ojson.MarshalCompact(tableJSON(derived.rows))))
	return true, os.WriteFile(dir(repo, "table/table.go"), derived.source, 0o644)
}

func tableFile(rows []reference.Tracking) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("// Code generated by go run ./reference/tracking derive; DO NOT EDIT.\n\n")
	buf.WriteString("// Package table is ciderui's letter-spacing per size, from reference/tracking's\n// Safari and Chrome measurements.\npackage table\n\nimport \"github.com/at-least/ciderui/internal/reference\"\n\n")
	buf.WriteString("// CUITracking is the letter-spacing at each of apple.com's sizes, ascending.\nvar CUITracking = []reference.Tracking{\n")
	for _, entry := range rows {
		fmt.Fprintf(&buf, "{Size: %d, Em: %s},\n", entry.Size, strconv.FormatFloat(entry.Em, 'g', -1, 64))
	}
	buf.WriteString("}\n")
	return format.Source(buf.Bytes())
}

// what MEASURED.md's tables are made from: Safari's, Chrome's and iOS's MODE=measure runs and Safari's
// MODE=inter run
type tableRuns struct {
	safari, chrome, ios, inter result
}

func formatTables(runs tableRuns, tracking []reference.Tracking) (string, error) {
	cui := make(map[int]float64, len(tracking))
	for _, entry := range tracking {
		cui[entry.Size] = entry.Em
	}
	formatEm := func(value float64) string {
		if value >= 0 {
			return "+" + toFixed(math.Abs(value), 4)
		}
		return "−" + toFixed(math.Abs(value), 4)
	}
	measured := []result{runs.safari, runs.chrome, runs.ios}
	var out strings.Builder
	out.WriteString("| size | apple.com cut | apple.com letter-spacing | Δ at 400 (Safari / Chrome / iOS) | Δ at 600 (Safari / Chrome / iOS) | ciderui letter-spacing |\n")
	out.WriteString("| ---: | --- | ---: | ---: | ---: | ---: |\n")
	for _, entry := range scale {
		var cells []string
		for _, weight := range weights {
			var browsers []string
			for _, browser := range measured {
				found, err := browser.find(float64(entry.size), float64(weight))
				if err != nil {
					return "", err
				}
				browsers = append(browsers, formatEm(cutDelta(found, entry.cut)))
			}
			cells = append(cells, strings.Join(browsers, " / "))
		}
		ls, ok := cui[entry.size]
		if !ok {
			return "", fmt.Errorf("table.CUITracking has no %d", entry.size)
		}
		fmt.Fprintf(&out, "| %dpx | %s | %s | %s | %s | %s |\n", entry.size, entry.cut, formatEm(entry.letterSpacing), cells[0], cells[1], formatEm(ls))
	}
	out.WriteByte('\n')
	out.WriteString("| size | Δ at 400 | Δ at 600 | Inter alone at 400 | Inter alone at 600 |\n")
	out.WriteString("| ---: | ---: | ---: | ---: | ---: |\n")
	for _, entry := range scale {
		size := float64(entry.size)
		var deltas, alone []string
		for _, weight := range weights {
			found, err := runs.inter.find(size, float64(weight))
			if err != nil {
				return "", err
			}
			deltas = append(deltas, formatEm(emDelta(found.Inter-found.Web, size)))
			alone = append(alone, formatEm(entry.letterSpacing-emDelta(found.Inter0-found.Web0, size)))
		}
		fmt.Fprintf(&out, "| %dpx | %s | %s |\n", entry.size, strings.Join(deltas, " | "), strings.Join(alone, " | "))
	}
	return out.String(), nil
}

func tables(repo kit.Repo) (bool, error) {
	safari, err := load(repo.ResultsDir("tracking"), "safari-measure")
	if err != nil {
		return false, err
	}
	chrome, err := load(repo.ResultsDir("tracking"), "chrome-measure")
	if err != nil {
		return false, err
	}
	ios, err := load(repo.ResultsDir("tracking"), "ios-measure")
	if err != nil {
		return false, err
	}
	inter, err := load(repo.ResultsDir("tracking"), "safari-inter")
	if err != nil {
		return false, err
	}
	rendered, err := formatTables(tableRuns{safari: safari, chrome: chrome, ios: ios, inter: inter}, table.CUITracking)
	if err != nil {
		return false, err
	}
	fmt.Print(rendered)
	return true, nil
}
