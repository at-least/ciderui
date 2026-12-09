// Command dialog: BROWSER=safari|ios|chrome|chromium|firefox go run ./reference/dialog:
// MEASURED.md holds its claims and method.
package main

import (
	"fmt"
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
		return " (clicked by script; no Escape)"
	case probe.Safari:
		return " (by its keyboard: Return)"
	case probe.Playwright:
	}
	return ""
}

// unheld holds where the root's overflow was read in state and is not hidden
func unheld(state ojson.Value) bool {
	overflow, read := ojson.At(state, "rootOverflow").(ojson.String)
	return read && overflow != "hidden"
}

func claimsOf(got ojson.Object, drive probe.Drive) ([]probecmd.Claim, error) {
	samples, _ := got.Get("samples").(ojson.Array)
	if len(samples) == 0 {
		return nil, fmt.Errorf("no samples: %v", got.Get("samples"))
	}
	allFrames, _ := ojson.At(samples[0], "frames").(ojson.Array)
	var frames []ojson.Value
	for _, frame := range allFrames {
		if ojson.Truthy(ojson.At(frame, 3)) {
			frames = append(frames, frame)
		}
	}
	someUnder1 := false
	for _, frame := range frames {
		if ojson.Num(ojson.At(frame, 1)) < 1 {
			someUnder1 = true
		}
	}
	opened := got.Get("opened")
	closed, closedAgain, afterEscape := got.Get("closed"), got.Get("closedAgain"), got.Get("afterEscape")
	formButton, formSubmit := got.Get("formButton"), got.Get("formSubmit")
	claims := []probecmd.Claim{
		{Text: "the browser has the command attribute", OK: ojson.At(closed, "command") == ojson.Bool(true)},
		{Text: "the page's button opens it as a modal dialog, with no script", OK: ojson.Truthy(ojson.At(opened, "open")) && ojson.Truthy(ojson.At(opened, "modal"))},
		{Text: "it is the layer over the window", OK: ojson.Is(ojson.At(opened, "position"), "fixed") && ojson.Num(ojson.At(opened, "top")) == 0 && ojson.Num(ojson.At(opened, "left")) == 0 && ojson.Num(ojson.At(opened, "width")) == ojson.Num(ojson.At(opened, "windowWidth")) && ojson.Num(ojson.At(opened, "height")) == ojson.Num(ojson.At(opened, "windowHeight"))},
		{Text: "the page is dimmed under it", OK: ojson.Is(ojson.At(opened, "backdrop"), "rgba(0, 0, 0, 0.48)")},
		{Text: "the page is held while it is open", OK: ojson.Is(ojson.At(opened, "rootOverflow"), "hidden") && unheld(closed) && unheld(closedAgain)},
		{Text: "the layer scrolls the panel taller than the window", OK: ojson.At(opened, "scrolls") == ojson.Bool(true)},
		{Text: "a point above the panel hits the layer, not the page", OK: ojson.Is(ojson.At(opened, "hit"), "modal")},
		{Text: "the focus is on its close button, the dialog's first control", OK: ojson.Is(ojson.At(opened, "focus"), "close")},
		{Text: "it fades in: an open frame under 1, then 1", OK: someUnder1 && ojson.Truthy(ojson.At(opened, "open")) && ojson.Num(ojson.At(frames[len(frames)-1], 1)) == 1},
		{Text: "its close button closes it", OK: ojson.At(closedAgain, "open") == ojson.Bool(false)},
	}
	if drive != probe.Simulator {
		claims = append(claims,
			probecmd.Claim{Text: "the focus is back on the button that opened it", OK: ojson.Is(ojson.At(closedAgain, "focus"), "button")},
			probecmd.Claim{Text: "Escape closes it, the focus back on the button", OK: ojson.At(afterEscape, "open") == ojson.Bool(false) && ojson.Is(ojson.At(afterEscape, "focus"), "button")},
		)
	}
	claims = append(claims,
		probecmd.Claim{Text: "a button in a form, its type button, opens it, the form not sent", OK: ojson.At(formButton, "open") == ojson.Bool(true) && ojson.Is(ojson.At(formButton, "hash"), "")},
		probecmd.Claim{Text: "a button in a form with no type does nothing, the dialog closed and the form not sent (the control)", OK: ojson.At(formSubmit, "open") == ojson.Bool(false) && ojson.Is(ojson.At(formSubmit, "hash"), "")},
	)
	return claims, nil
}

// browserName is BROWSER's value
func run(repo kit.Repo, browserName string) (bool, error) {
	browser, err := probe.Browser(browserName)
	if err != nil {
		return false, err
	}
	html, err := os.ReadFile(filepath.Join(repo.ReferenceDir("dialog"), "page.html"))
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
	src, err := os.ReadFile(filepath.Join(repo.ReferenceDir("dialog"), "dialog.js"))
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
	claims, err := claimsOf(got, drive)
	if err != nil {
		return false, err
	}
	if err := probe.Record(repo.ResultsDir("dialog"), browser+".json", ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}}.With(got...)); err != nil {
		return false, err
	}
	fmt.Println(label + said(drive))
	lines, held := probecmd.Lines("", claims)
	fmt.Print(lines)
	if !held {
		samples, _ := got.Get("samples").(ojson.Array)
		var first10 ojson.Array
		for _, sample := range samples {
			frames, _ := ojson.At(sample, "frames").(ojson.Array)
			first10 = append(first10, frames[:min(10, len(frames))])
		}
		fmt.Println(string(ojson.Marshal(got.With(ojson.Member{Key: "samples", Value: first10}))))
		fmt.Println("FAIL")
		return false, nil
	}
	fmt.Println("PASS")
	return true, nil
}

// got's keys in the order the steps set them, as the record keeps them
func steps(page probe.Page, drive probe.Drive, call func(string) string) (ojson.Object, error) {
	var got ojson.Object
	set := func(key, expr string) error {
		value, err := page.Run(expr)
		got = got.With(ojson.Member{Key: key, Value: value})
		return err
	}
	wait := func(ms int) error {
		_, err := page.Run(probe.Wait(ms))
		return err
	}
	click := func(selector string) error { return drive.Click(page, selector) }
	if drive != probe.Simulator {
		if err := page.Size(1440, 900); err != nil {
			return nil, err
		}
	}
	if err := wait(300); err != nil {
		return nil, err
	}
	if err := set("closed", call("state()")); err != nil {
		return nil, err
	}
	if _, err := page.Run(call("watch()")); err != nil {
		return nil, err
	}
	if err := click("#button"); err != nil {
		return nil, err
	}
	if err := wait(700); err != nil {
		return nil, err
	}
	if err := set("opened", call("state()")); err != nil {
		return nil, err
	}
	if err := click("#close"); err != nil {
		return nil, err
	}
	if err := wait(300); err != nil {
		return nil, err
	}
	if err := set("closedAgain", call("state()")); err != nil {
		return nil, err
	}
	if drive != probe.Simulator {
		if err := click("#button"); err != nil {
			return nil, err
		}
		if err := wait(500); err != nil {
			return nil, err
		}
		if err := page.Press("Escape"); err != nil {
			return nil, err
		}
		if err := wait(300); err != nil {
			return nil, err
		}
		if err := set("afterEscape", call("state()")); err != nil {
			return nil, err
		}
	}
	if err := set("samples", call("samples()")); err != nil {
		return nil, err
	}
	const opened = "Promise.resolve({ open: document.querySelector('#modal').open, hash: location.hash })"
	if err := click("#form-button"); err != nil {
		return nil, err
	}
	if err := wait(500); err != nil {
		return nil, err
	}
	if err := set("formButton", opened); err != nil {
		return nil, err
	}
	if err := click("#close"); err != nil {
		return nil, err
	}
	if err := wait(300); err != nil {
		return nil, err
	}
	if err := click("#form-submit"); err != nil {
		return nil, err
	}
	if err := wait(1000); err != nil {
		return nil, err
	}
	if err := set("formSubmit", opened); err != nil {
		return nil, err
	}
	return got, nil
}
