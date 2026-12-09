// Command stack: BROWSER=safari|ios|chrome|chromium|firefox EXPECT=sf|inter go run ./reference/stack
// Serves the repository on 127.0.0.1 and opens page.html (the browsers and the
// server: internal/probe). EXPECT=sf: the stack draws the system font and no Inter
// face was fetched; EXPECT=inter: the stack draws Inter, and its Latin face
// was fetched. The result is results/<browser>.json.
package main

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
)

func main() {
	passed, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, probe.ErrNoBrowser) {
			os.Exit(2)
		}
		os.Exit(1)
	}
	if !passed {
		os.Exit(1)
	}
}

type checkResult struct {
	name string
	ok   bool
}

// what stack.js read: the sample's width in the stack, in system-ui and in Inter, the
// faces fetched by first paint and each Inter face's status then
type reading struct {
	stackWidth, systemWidth, interWidth float64
	fetched, inter                      []string
}

func checksOf(expect string, got reading) []checkResult {
	same := func(left, right float64) bool { return math.Abs(left-right) < 0.01 }
	if expect == "sf" {
		interFetched := slices.ContainsFunc(got.fetched, func(name string) bool { return strings.HasPrefix(name, "inter-") })
		return []checkResult{
			{name: "the stack draws the system font", ok: same(got.stackWidth, got.systemWidth)},
			{name: "the system font is not Inter", ok: !same(got.systemWidth, got.interWidth)},
			{name: "no Inter face fetched", ok: !interFetched},
			{name: "every Inter face unloaded", ok: len(got.inter) > 0 && !slices.ContainsFunc(got.inter, func(status string) bool { return status != "unloaded" })},
		}
	}
	return []checkResult{
		{name: "the stack draws Inter", ok: same(got.stackWidth, got.interWidth)},
		{name: "Inter is not the system font here", ok: !same(got.systemWidth, got.interWidth)},
		{name: "Inter's Latin face fetched", ok: slices.Contains(got.fetched, "inter-roman-latin.woff2")},
	}
}

func run() (bool, error) {
	expect := os.Getenv("EXPECT")
	if expect != "sf" && expect != "inter" {
		return false, fmt.Errorf("EXPECT must be sf or inter, not %s", expect)
	}
	browser, err := probe.Browser(os.Getenv("BROWSER"))
	if err != nil {
		return false, err
	}

	server, origin, err := probe.Serve(kit.Root)
	if err != nil {
		return false, err
	}
	defer server.Close()
	pageURL := origin + "/reference/stack/page.html"

	src, err := os.ReadFile(filepath.Join(kit.ReferenceDir("stack"), "stack.js"))
	if err != nil {
		return false, err
	}
	page, err := probe.Open(browser, pageURL, nil)
	if err != nil {
		return false, err
	}
	value, err := page.Run("(async () => {\n" + string(src) + "\nreturn stack();\n})()")
	label := page.Label()
	if closeErr := page.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return false, err
	}
	result, ok := value.(ojson.Object)
	if !ok {
		return false, fmt.Errorf("stack() gave %T", value)
	}
	if err := probe.Record(kit.ResultsDir("stack"), browser+".json", ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}, {Key: "expect", Value: ojson.String(expect)}}.With(result...)); err != nil {
		return false, err
	}

	before, _ := result.Get("before").(ojson.Object)
	fmt.Printf("%s\n%s\n", label, plain(result.Get("ua")))
	fmt.Println("fetched by first paint:", string(ojson.MarshalCompact(before.Get("fetched"))))
	fmt.Println("Inter's faces then:", string(ojson.MarshalCompact(before.Get("inter"))))
	stackWidth, systemWidth, interWidth := number(result.Get("stackWidth")), number(result.Get("systemWidth")), number(result.Get("interWidth"))
	fmt.Printf("width: stack %spx, system-ui %spx, Inter %spx\n", toFixed(stackWidth, 3), toFixed(systemWidth, 3), toFixed(interWidth, 3))
	checks := checksOf(expect, reading{stackWidth: stackWidth, systemWidth: systemWidth, interWidth: interWidth, fetched: stringsOf(before.Get("fetched")), inter: stringsOf(before.Get("inter"))})
	pass := true
	for _, item := range checks {
		pass = pass && item.ok
		mark := "ok  "
		if !item.ok {
			mark = "FAIL"
		}
		fmt.Printf("%s %s\n", mark, item.name)
	}
	if !pass {
		fmt.Printf("FAIL (EXPECT=%s)\n", expect)
		return false, nil
	}
	fmt.Printf("PASS (EXPECT=%s)\n", expect)
	return true, nil
}

func plain(val ojson.Value) string {
	if str, ok := val.(ojson.String); ok {
		return string(str)
	}
	return string(ojson.MarshalCompact(val))
}

func number(val ojson.Value) float64 {
	raw, ok := val.(ojson.Number)
	if !ok {
		return math.NaN()
	}
	parsed, err := strconv.ParseFloat(string(raw), 64)
	if err != nil {
		return math.NaN()
	}
	return parsed
}

func stringsOf(val ojson.Value) []string {
	var out []string
	if items, ok := val.(ojson.Array); ok {
		for _, item := range items {
			elem, _ := item.(ojson.String)
			out = append(out, string(elem))
		}
	}
	return out
}

// JavaScript's toFixed takes the larger of two equally near: 512.8125 is
// 512.813 there, where %.3f rounds to even (512.812); the widths are 64ths of a
// pixel, so such ties occur
func toFixed(value float64, digits int) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return strconv.FormatFloat(value, 'g', -1, 64)
	}
	if value < 0 {
		return "-" + toFixed(-value, digits)
	}
	scale := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil))
	scaled := new(big.Rat).Mul(new(big.Rat).SetFloat64(value), scale)
	scaled.Add(scaled, big.NewRat(1, 2))
	rounded := new(big.Int).Quo(scaled.Num(), scaled.Denom())
	return new(big.Rat).SetFrac(rounded, scale.Num()).FloatString(digits)
}
