// Command popover: BROWSER=safari|ios|chrome|chromium|firefox go run ./reference/popover
// MEASURED.md holds its claims and method.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
)

func main() {
	allHeld, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, probe.ErrNoBrowser) {
			os.Exit(2)
		}
		os.Exit(1)
	}
	if !allHeld {
		os.Exit(1)
	}
}

type claim struct {
	name string
	ok   bool
}

func claimsOf(parsed any, ios, keyboard bool) []claim {
	near := func(have any, want float64) bool { return math.Abs(number(have)-want) <= 0.05 }
	wantLines := [][]float64{{3.5, 3.5, 11.5, 11.5}, {3.5, 3.5, 11.5, 11.5}}
	open1, close1 := at(parsed, "samples", 0), at(parsed, "samples", 1)
	opened := at(parsed, "opened")
	growing := false
	for _, frame := range list(at(open1, "frames")) {
		if height := number(at(frame, 1)); height > 48.5 && height < number(at(opened, "windowHeight"))-0.5 {
			growing = true
		}
	}
	underOne := false
	for _, frame := range list(at(open1, "frames")) {
		if at(frame, 3) != nil && number(at(frame, 3)) < 1 {
			underOne = true
		}
	}
	lines := list(at(opened, "lines"))
	anX := len(lines) == len(wantLines)
	for i, line := range lines {
		if !anX {
			break
		}
		coords := list(line)
		if len(coords) != len(wantLines[i]) {
			anX = false
			break
		}
		for j, coord := range coords {
			anX = anX && near(coord, wantLines[i][j])
		}
	}
	closedFlat := true
	for _, frame := range list(at(close1, "frames")) {
		closedFlat = closedFlat && number(at(frame, 1)) == 48
	}
	closed, again, tabbed, escaped := at(parsed, "closed"), at(parsed, "closedAgain"), at(parsed, "tabbed"), at(parsed, "afterEscape")
	claims := []claim{
		{"closed, the page shows the list as its row", at(closed, "open") == false && at(closed, "display") == "flex" && at(closed, "position") == "static" && number(at(closed, "height")) == 48},
		{"its button opens it over the window", at(opened, "open") == true && at(opened, "position") == "fixed" && number(at(opened, "top")) == 0 && number(at(opened, "height")) == number(at(opened, "windowHeight"))},
		{"it grows from the bar: a frame between 48px and the window", at(open1, "to") == "open" && growing},
		{"its rows come in from transparent", number(at(open1, "frames", 0, 2)) == 0 && number(at(opened, "rowOpacity")) == 1},
		{"the page is held while it is open", at(opened, "rootOverflow") == "hidden" && at(again, "rootOverflow") != "hidden"},
		{"the focus is on its close button", at(opened, "focus") == "close"},
		{"the close button's lines turn from two lines (a frame with a line under 1px tall) into an X, each 11.5 by 11.5 from 3.5, 3.5", underOne && anX},
	}
	if !ios {
		key := "Tab"
		if keyboard {
			key = "Option-Tab"
		}
		claims = append(claims, claim{key + " goes from the close button to the first link", at(tabbed, "focus") == "one"})
	}
	claims = append(claims, claim{"the close button closes it at once", at(again, "open") == false && at(again, "position") == "static" && number(at(again, "height")) == 48 && at(close1, "to") == "closed" && closedFlat})
	if !ios {
		claims = append(claims,
			claim{"the focus is back on the button", at(again, "focus") == "button"},
			claim{"Escape closes it, the focus back on the button", at(escaped, "open") == false && at(escaped, "focus") == "button"})
	}
	return claims
}

func run() (bool, error) {
	browser, err := probe.Browser(os.Getenv("BROWSER"))
	if err != nil {
		return false, err
	}
	html, err := os.ReadFile(filepath.Join(kit.ReferenceDir("popover"), "page.html"))
	if err != nil {
		return false, err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return false, err
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "text/html; charset=utf-8")
		w.Write(html)
	})}
	var serving sync.WaitGroup
	serving.Add(1)
	go func() {
		defer serving.Done()
		if serveErr := server.Serve(listener); !errors.Is(serveErr, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "serve:", serveErr)
		}
	}()
	defer func() {
		server.Close()
		serving.Wait()
	}()
	src, err := os.ReadFile(filepath.Join(kit.ReferenceDir("popover"), "popover.js"))
	if err != nil {
		return false, err
	}
	call := func(fn string) string { return "(async () => {\n" + string(src) + "\nreturn " + fn + ";\n})()" }
	ios := browser == "ios"
	keyboard := browser == "safari"
	tcpAddr, isTCP := listener.Addr().(*net.TCPAddr)
	if !isTCP {
		return false, fmt.Errorf("listen addr: %T", listener.Addr())
	}
	page, err := probe.Open(browser, fmt.Sprintf("http://127.0.0.1:%d/", tcpAddr.Port), nil)
	if err != nil {
		return false, err
	}
	got, err := steps(page, ios, keyboard, call)
	label := page.Label()
	if cerr := page.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return false, err
	}
	if err = probe.Record(kit.ResultsDir("popover"), browser+".json", ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}}.With(got...)); err != nil {
		return false, err
	}

	parsed, err := js(got)
	if err != nil {
		return false, err
	}
	claims := claimsOf(parsed, ios, keyboard)
	how := ""
	if ios {
		how = " (clicked by script; no Tab, no Escape)"
	} else if keyboard {
		how = " (by its keyboard: Return, Option-Tab)"
	}
	fmt.Println(label + how)
	pass := true
	for _, entry := range claims {
		pass = pass && entry.ok
		mark := "ok  "
		if !entry.ok {
			mark = "FAIL"
		}
		fmt.Printf("%s %s\n", mark, entry.name)
	}
	if !pass {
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

func steps(page probe.Page, ios, keyboard bool, call func(string) string) (ojson.Object, error) {
	got := ojson.Object{}
	click := func(selector string) error {
		if ios {
			return probe.Script(page, selector, "click")
		}
		if keyboard {
			if err := probe.Script(page, selector, "focus"); err != nil {
				return err
			}
			return page.Press("Enter")
		}
		return page.Click(selector)
	}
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
	if !ios {
		key := "Tab"
		if keyboard {
			key = "Alt+Tab"
		}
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
	if !ios {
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
	if err := record("samples", "Promise.resolve(window.cuiSamples)"); err != nil {
		return nil, err
	}
	return got, nil
}

func js(value ojson.Value) (any, error) {
	var parsed any
	if value != nil {
		if err := json.Unmarshal(ojson.Marshal(value), &parsed); err != nil {
			return nil, err
		}
	}
	return parsed, nil
}

func at(value any, path ...any) any {
	for _, step := range path {
		switch key := step.(type) {
		case string:
			obj, _ := value.(map[string]any)
			value = obj[key]
		case int:
			items, _ := value.([]any)
			if key < 0 || key >= len(items) {
				return nil
			}
			value = items[key]
		}
	}
	return value
}

// NaN where value is no number, so every comparison with it is false, as
// with undefined in JavaScript
func number(value any) float64 {
	parsed, ok := value.(float64)
	if !ok {
		return math.NaN()
	}
	return parsed
}

func list(value any) []any {
	items, _ := value.([]any)
	return items
}
