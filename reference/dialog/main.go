// Command dialog: BROWSER=safari|ios|chrome|chromium|firefox go run ./reference/dialog:
// MEASURED.md holds its claims and method.
package main

import (
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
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
	text string
	ok   bool
}

func claimsOf(got ojson.Object, ios bool) ([]claim, error) {
	samples, _ := got.Get("samples").(ojson.Array)
	if len(samples) == 0 {
		return nil, fmt.Errorf("no samples: %v", got.Get("samples"))
	}
	allFrames, _ := get(samples[0], "frames").(ojson.Array)
	var frames []ojson.Value
	for _, frame := range allFrames {
		if truthy(at(frame, 3)) {
			frames = append(frames, frame)
		}
	}
	someUnder1 := false
	for _, frame := range frames {
		if number(at(frame, 1)) < 1 {
			someUnder1 = true
		}
	}
	opened := got.Get("opened")
	closed, closedAgain, afterEscape := got.Get("closed"), got.Get("closedAgain"), got.Get("afterEscape")
	formButton, formSubmit := got.Get("formButton"), got.Get("formSubmit")
	claims := []claim{
		{"the browser has the command attribute", get(closed, "command") == ojson.Bool(true)},
		{"the page's button opens it as a modal dialog, with no script", truthy(get(opened, "open")) && truthy(get(opened, "modal"))},
		{"it is the layer over the window", is(get(opened, "position"), "fixed") && number(get(opened, "top")) == 0 && number(get(opened, "left")) == 0 && number(get(opened, "width")) == number(get(opened, "windowWidth")) && number(get(opened, "height")) == number(get(opened, "windowHeight"))},
		{"the page is dimmed under it", is(get(opened, "backdrop"), "rgba(0, 0, 0, 0.48)")},
		{"the page is held while it is open", is(get(opened, "rootOverflow"), "hidden") && !is(get(closed, "rootOverflow"), "hidden") && !is(get(closedAgain, "rootOverflow"), "hidden")},
		{"the layer scrolls the panel taller than the window", get(opened, "scrolls") == ojson.Bool(true)},
		{"a point above the panel hits the layer, not the page", is(get(opened, "hit"), "modal")},
		{"the focus is on its close button, the dialog's first control", is(get(opened, "focus"), "close")},
		{"it fades in: an open frame under 1, then 1", someUnder1 && truthy(get(opened, "open")) && number(at(frames[len(frames)-1], 1)) == 1},
		{"its close button closes it", get(closedAgain, "open") == ojson.Bool(false)},
	}
	if !ios {
		claims = append(claims,
			claim{"the focus is back on the button that opened it", is(get(closedAgain, "focus"), "button")},
			claim{"Escape closes it, the focus back on the button", get(afterEscape, "open") == ojson.Bool(false) && is(get(afterEscape, "focus"), "button")},
		)
	}
	claims = append(claims,
		claim{"a button in a form, its type button, opens it, the form not sent", get(formButton, "open") == ojson.Bool(true) && is(get(formButton, "hash"), "")},
		claim{"a button in a form with no type does nothing, the dialog closed and the form not sent (the control)", get(formSubmit, "open") == ojson.Bool(false) && is(get(formSubmit, "hash"), "")},
	)
	return claims, nil
}

func run() (bool, error) {
	browser, err := probe.Browser(os.Getenv("BROWSER"))
	if err != nil {
		return false, err
	}
	html, err := os.ReadFile(filepath.Join(kit.ReferenceDir("dialog"), "page.html"))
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
	src, err := os.ReadFile(filepath.Join(kit.ReferenceDir("dialog"), "dialog.js"))
	if err != nil {
		return false, err
	}
	call := func(fn string) string { return "(async () => {\n" + string(src) + "\nreturn " + fn + ";\n})()" }
	ios := browser == "ios"
	keyboard := browser == "safari"
	tcpAddr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		return false, fmt.Errorf("listen address %T is not *net.TCPAddr", listener.Addr())
	}
	page, err := probe.Open(browser, fmt.Sprintf("http://127.0.0.1:%d/", tcpAddr.Port), nil)
	if err != nil {
		return false, err
	}
	click := func(selector string) error {
		switch {
		case ios:
			return probe.Script(page, selector, "click")
		case keyboard:
			if focusErr := probe.Script(page, selector, "focus"); focusErr != nil {
				return focusErr
			}
			return page.Press("Enter")
		}
		return page.Click(selector)
	}
	got, err := steps(page, ios, click, call)
	label := page.Label()
	err = closeAfter(page, err)
	if err != nil {
		return false, err
	}
	if err = probe.Record(kit.ResultsDir("dialog"), browser+".json", ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}}.With(got...)); err != nil {
		return false, err
	}
	claims, err := claimsOf(got, ios)
	if err != nil {
		return false, err
	}
	suffix := ""
	if ios {
		suffix = " (clicked by script; no Escape)"
	} else if keyboard {
		suffix = " (by its keyboard: Return)"
	}
	fmt.Println(label + suffix)
	allHeld := true
	for _, entry := range claims {
		allHeld = allHeld && entry.ok
		mark := "ok  "
		if !entry.ok {
			mark = "FAIL"
		}
		fmt.Printf("%s %s\n", mark, entry.text)
	}
	if !allHeld {
		samples, _ := got.Get("samples").(ojson.Array)
		var first10 ojson.Array
		for _, sample := range samples {
			frames, _ := get(sample, "frames").(ojson.Array)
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
func steps(page probe.Page, ios bool, click func(string) error, call func(string) string) (ojson.Object, error) {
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
	if !ios {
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
	if !ios {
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
	if err := set("samples", "Promise.resolve(window.cuiSamples)"); err != nil {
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

func closeAfter(page probe.Page, err error) error {
	if cerr := page.Close(); err == nil {
		err = cerr
	}
	return err
}

func get(value ojson.Value, key string) ojson.Value {
	obj, ok := value.(ojson.Object)
	if !ok {
		return nil
	}
	return obj.Get(key)
}

func at(value ojson.Value, index int) ojson.Value {
	arr, ok := value.(ojson.Array)
	if !ok || index < 0 || index >= len(arr) {
		return nil
	}
	return arr[index]
}

// a number's value; NaN for anything else, so a comparison with what is not
// a number fails as JavaScript's with undefined does
func number(value ojson.Value) float64 {
	raw, ok := value.(ojson.Number)
	if !ok {
		return math.NaN()
	}
	parsed, err := strconv.ParseFloat(string(raw), 64)
	if err != nil {
		return math.NaN()
	}
	return parsed
}

func is(value ojson.Value, want string) bool {
	have, ok := value.(ojson.String)
	return ok && string(have) == want
}

func truthy(value ojson.Value) bool {
	switch value := value.(type) {
	case ojson.Bool:
		return bool(value)
	case ojson.Number:
		parsed := number(value)
		return parsed != 0 && !math.IsNaN(parsed)
	case ojson.String:
		return value != ""
	case ojson.Object, ojson.Array:
		return true
	}
	return false
}
