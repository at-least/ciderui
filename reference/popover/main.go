// Command popover: BROWSER=safari|ios|chrome|chromium|firefox go run ./reference/popover
// MEASURED.md holds its claims and method.
package main

import (
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/probecmd"
)

func main() {
	repo, err := kit.FindRepo(".")
	if err != nil {
		os.Exit(probecmd.Finish(false, err))
	}
	held, err := run(repo, os.Getenv("BROWSER"))
	os.Exit(probecmd.Finish(held, err))
}

func said(drive probe.Drive) string {
	switch drive {
	case probe.Simulator:
		return " (clicked by script; no Tab, no Escape)"
	case probe.Safari:
		return " (by its keyboard: Return, Option-Tab)"
	case probe.Playwright:
	}
	return ""
}

// tabKey is the key that moves the focus on drive, as pressed and as a claim names it; none on the simulator,
// where nothing is pressed
func tabKey(drive probe.Drive) (pressed, named string) {
	switch drive {
	case probe.Simulator:
		return "", ""
	case probe.Safari:
		return "Alt+Tab", "Option-Tab"
	case probe.Playwright:
	}
	return "Tab", "Tab"
}

// unheld holds where the root's overflow was read in state and is not hidden
func unheld(state ojson.Value) bool {
	overflow, read := ojson.At(state, "rootOverflow").(ojson.String)
	return read && overflow != "hidden"
}

func claimsOf(got ojson.Value, drive probe.Drive) []probecmd.Claim {
	near := func(have ojson.Value, want float64) bool { return math.Abs(ojson.Num(have)-want) <= 0.05 }
	framesOf := func(sample ojson.Value) ojson.Array {
		frames, _ := ojson.At(sample, "frames").(ojson.Array)
		return frames
	}
	wantLines := [][]float64{{3.5, 3.5, 11.5, 11.5}, {3.5, 3.5, 11.5, 11.5}}
	open1, close1 := ojson.At(got, "samples", 0), ojson.At(got, "samples", 1)
	opened := ojson.At(got, "opened")
	growing := false
	for _, frame := range framesOf(open1) {
		if height := ojson.Num(ojson.At(frame, 1)); height > 48.5 && height < ojson.Num(ojson.At(opened, "windowHeight"))-0.5 {
			growing = true
		}
	}
	underOne := false
	for _, frame := range framesOf(open1) {
		if ojson.Num(ojson.At(frame, 3)) < 1 {
			underOne = true
		}
	}
	lines, _ := ojson.At(opened, "lines").(ojson.Array)
	anX := len(lines) == len(wantLines)
	for i, line := range lines {
		if !anX {
			break
		}
		coords, _ := line.(ojson.Array)
		if len(coords) != len(wantLines[i]) {
			anX = false
			break
		}
		for j, coord := range coords {
			anX = anX && near(coord, wantLines[i][j])
		}
	}
	closedFlat := true
	for _, frame := range framesOf(close1) {
		closedFlat = closedFlat && ojson.Num(ojson.At(frame, 1)) == 48
	}
	closed, again, tabbed, escaped := ojson.At(got, "closed"), ojson.At(got, "closedAgain"), ojson.At(got, "tabbed"), ojson.At(got, "afterEscape")
	claims := []probecmd.Claim{
		{Text: "closed, the page shows the list as its row", OK: ojson.At(closed, "open") == ojson.Bool(false) && ojson.Is(ojson.At(closed, "display"), "flex") && ojson.Is(ojson.At(closed, "position"), "static") && ojson.Num(ojson.At(closed, "height")) == 48},
		{Text: "its button opens it over the window", OK: ojson.At(opened, "open") == ojson.Bool(true) && ojson.Is(ojson.At(opened, "position"), "fixed") && ojson.Num(ojson.At(opened, "top")) == 0 && ojson.Num(ojson.At(opened, "height")) == ojson.Num(ojson.At(opened, "windowHeight"))},
		{Text: "it grows from the bar: a frame between 48px and the window", OK: ojson.Is(ojson.At(open1, "to"), "open") && growing},
		{Text: "its rows come in from transparent", OK: ojson.Num(ojson.At(open1, "frames", 0, 2)) == 0 && ojson.Num(ojson.At(opened, "rowOpacity")) == 1},
		{Text: "the page is held while it is open", OK: ojson.Is(ojson.At(opened, "rootOverflow"), "hidden") && unheld(again)},
		{Text: "the focus is on its close button", OK: ojson.Is(ojson.At(opened, "focus"), "close")},
		{Text: "the close button's lines turn from two lines (a frame with a line under 1px tall) into an X, each 11.5 by 11.5 from 3.5, 3.5", OK: underOne && anX},
	}
	if _, key := tabKey(drive); key != "" {
		claims = append(claims, probecmd.Claim{Text: key + " goes from the close button to the first link", OK: ojson.Is(ojson.At(tabbed, "focus"), "one")})
	}
	claims = append(claims, probecmd.Claim{Text: "the close button closes it at once", OK: ojson.At(again, "open") == ojson.Bool(false) && ojson.Is(ojson.At(again, "position"), "static") && ojson.Num(ojson.At(again, "height")) == 48 && ojson.Is(ojson.At(close1, "to"), "closed") && closedFlat})
	if drive != probe.Simulator {
		claims = append(claims,
			probecmd.Claim{Text: "the focus is back on the button", OK: ojson.Is(ojson.At(again, "focus"), "button")},
			probecmd.Claim{Text: "Escape closes it, the focus back on the button", OK: ojson.At(escaped, "open") == ojson.Bool(false) && ojson.Is(ojson.At(escaped, "focus"), "button")})
	}
	return claims
}

// browserName is BROWSER's value
func run(repo kit.Repo, browserName string) (bool, error) {
	browser, err := probe.Browser(browserName)
	if err != nil {
		return false, err
	}
	html, err := os.ReadFile(filepath.Join(repo.ReferenceDir("popover"), "page.html"))
	if err != nil {
		return false, err
	}
	server, origin, err := probe.ServeHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "text/html; charset=utf-8")
		w.Write(html)
	}))
	if err != nil {
		return false, err
	}
	defer server.Close()
	src, err := os.ReadFile(filepath.Join(repo.ReferenceDir("popover"), "popover.js"))
	if err != nil {
		return false, err
	}
	call := func(fn string) string { return "(async () => {\n" + string(src) + "\nreturn " + fn + ";\n})()" }
	drive := probe.DriveOf(browser)
	page, err := probe.Open(browser, origin+"/", &probe.Options{Safari: probe.FreshSafari})
	if err != nil {
		return false, err
	}
	got, err := steps(page, drive, call)
	label := page.Label()
	err = probecmd.CloseAfter(err, page)
	if err != nil {
		return false, err
	}
	if err = probe.Record(repo.ResultsDir("popover"), browser+".json", ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}}.With(got...)); err != nil {
		return false, err
	}
	fmt.Println(label + said(drive))
	lines, held := probecmd.Lines("", claimsOf(got, drive))
	fmt.Print(lines)
	if !held {
		samples, _ := got.Get("samples").(ojson.Array)
		short := ojson.Array{}
		for _, sample := range samples {
			obj, _ := sample.(ojson.Object)
			frames, _ := obj.Get("frames").(ojson.Array)
			short = append(short, ojson.Object{{Key: "to", Value: obj.Get("to")}, {Key: "frames", Value: frames[:min(12, len(frames))]}})
		}
		fmt.Println(string(ojson.Marshal(got.With(ojson.Member{Key: "samples", Value: short}))))
		fmt.Println("FAIL")
		return false, nil
	}
	fmt.Println("PASS")
	return true, nil
}

func steps(page probe.Page, drive probe.Drive, call func(string) string) (ojson.Object, error) {
	got := ojson.Object{}
	click := func(selector string) error { return drive.Click(page, selector) }
	record := func(key, expr string) error {
		value, err := page.Run(expr)
		got = got.With(ojson.Member{Key: key, Value: value})
		return err
	}
	wait := func(ms int) error { _, err := page.Run(probe.Wait(ms)); return err }
	if _, err := page.Run(call("arm()")); err != nil {
		return nil, err
	}
	if err := record("closed", call("state()")); err != nil {
		return nil, err
	}
	if err := click("#button"); err != nil {
		return nil, err
	}
	if err := wait(900); err != nil {
		return nil, err
	}
	if err := record("opened", call("state()")); err != nil {
		return nil, err
	}
	if key, _ := tabKey(drive); key != "" {
		if err := page.Press(key); err != nil {
			return nil, err
		}
		if err := record("tabbed", call("state()")); err != nil {
			return nil, err
		}
		if err := probe.Script(page, "#close", "focus"); err != nil {
			return nil, err
		}
	}
	if err := click("#close"); err != nil {
		return nil, err
	}
	if err := record("closedAgain", call("state()")); err != nil {
		return nil, err
	}
	if drive != probe.Simulator {
		if err := wait(800); err != nil {
			return nil, err
		}
		if err := click("#button"); err != nil {
			return nil, err
		}
		if err := wait(600); err != nil {
			return nil, err
		}
		if err := page.Press("Escape"); err != nil {
			return nil, err
		}
		if err := record("afterEscape", call("state()")); err != nil {
			return nil, err
		}
	}
	if err := record("samples", call("samples()")); err != nil {
		return nil, err
	}
	return got, nil
}
