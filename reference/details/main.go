// Command details: BROWSER=safari|ios|chrome|chromium|firefox go run ./reference/details:
// MEASURED.md holds its claims and method. It writes page.html and ring.html first
// (page.go), then runs.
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
	"strings"
	"sync"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/pinned"
	"github.com/at-least/ciderui/internal/probe"
)

func main() {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	pinned.Tools = pinned.New(cacheDir, os.Environ(), http.DefaultClient)
	pageHTML, ringHTML, err := writePages()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	allHeld, err := run(pageHTML, ringHTML)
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

const item = ".cui-accordion-item:nth-child(2)"

// ring.html's: the first question in an answer, and the link beginning the
// example's first answer
var rings = []struct{ name, target string }{
	{"question", "#nested .cui-accordion-answer > .cui-accordion-item:first-child > .cui-accordion-question"},
	{"link", "#linked .cui-accordion-answer a"},
}

const read = "Promise.resolve((() => { const d = document.querySelector('" + item + "'); return { open: d.open, item: d.getBoundingClientRect().height, answer: d.querySelector('.cui-accordion-answer').getBoundingClientRect().height, chevron: getComputedStyle(d.querySelector('svg')).transform }; })())"

func quoted(text string) string {
	return string(ojson.Marshal(ojson.String(text)))
}

type claim struct {
	text string
	ok   bool
}

// a side shown: at least a column of the screen's pixels the element's
// height in the accent, beside it
func ringSideShown(result ojson.Value, side string) bool {
	return truthy(get(result, "focused")) && truthy(get(result, "visible")) && number(get(result, side)) >= number(get(result, "height"))*number(get(result, "scale"))
}

func claimsOf(got ojson.Object) []claim {
	closed, opening, opened := got.Get("closed"), got.Get("opening"), got.Get("opened")
	claims := []claim{
		{"it opens with no script, its answer shown", !truthy(get(closed, "open")) && truthy(get(opened, "open")) && number(get(opened, "item")) > number(get(closed, "item"))+30 && number(get(opened, "answer")) > 30},
		{"its chevron turned up", is(get(opened, "chevron"), "matrix(1, 0, 0, -1, 0, 0)")},
		{"it opens at once (its full height 120ms on)", number(get(opening, "item")) == number(get(opened, "item"))},
	}
	ringsGot, _ := got.Get("rings").(ojson.Object)
	for _, member := range ringsGot {
		name, width, _ := strings.Cut(member.Key, " at ")
		what, right := "link beginning an answer", ""
		if name == "question" {
			what, right = "question in an answer", ", and its right"
		}
		claims = append(claims, claim{
			fmt.Sprintf("the %s, focused by the keyboard at %spx: its ring's left side shown%s", what, width, right),
			ringSideShown(member.Value, "left") && (name != "question" || ringSideShown(member.Value, "right")),
		})
	}
	return claims
}

func run(pageHTML, ringHTML []byte) (bool, error) {
	browser, err := probe.Browser(os.Getenv("BROWSER"))
	if err != nil {
		return false, err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return false, err
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "text/html; charset=utf-8")
		if r.URL.RequestURI() == "/ring.html" {
			w.Write(ringHTML)
			return
		}
		w.Write(pageHTML)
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
	tcpAddr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		return false, fmt.Errorf("listen address %T is not *net.TCPAddr", listener.Addr())
	}
	origin := fmt.Sprintf("http://127.0.0.1:%d", tcpAddr.Port)
	page, err := probe.Open(browser, origin+"/", nil)
	if err != nil {
		return false, err
	}
	got, err := steps(page, runTarget{browser: browser, origin: origin})
	label := page.Label()
	err = closeAfter(page, err)
	if err != nil {
		return false, err
	}
	if err := probe.Record(kit.ResultsDir("details"), browser+".json", ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}}.With(got...)); err != nil {
		return false, err
	}
	claims := claimsOf(got)
	fmt.Println(label)
	allHeld := true
	for _, entry := range claims {
		allHeld = allHeld && entry.ok
		mark := "ok  "
		if !entry.ok {
			mark = "FAIL"
		}
		fmt.Printf("%s %s\n", mark, entry.text)
	}
	return allHeld, nil
}

type runTarget struct {
	browser string
	origin  string
}

func steps(page probe.Page, target runTarget) (ojson.Object, error) {
	srcBytes, readErr := os.ReadFile(filepath.Join(kit.ReferenceDir("details"), "ring.js"))
	if readErr != nil {
		return nil, readErr
	}
	src := string(srcBytes)
	browser, origin := target.browser, target.origin
	waited := ojson.Object{}
	// Safari matches :focus and delivers clicks only when the window is in
	// front, so what needs it waits up to 10s and names how long (null: never)
	front := func() (ojson.Value, error) {
		for i := range 40 {
			hasFocus, err := page.Run("Promise.resolve(document.hasFocus())")
			if err != nil {
				return nil, err
			}
			if truthy(hasFocus) {
				return ojson.Float(float64(i * 250)), nil
			}
			if _, err := page.Run(probe.Wait(250)); err != nil {
				return nil, err
			}
		}
		return ojson.Null{}, nil
	}
	wait := func(ms int) error {
		_, err := page.Run(probe.Wait(ms))
		return err
	}
	closed, err := page.Run(read)
	if err != nil {
		return nil, err
	}
	clickWait, err := front()
	if err != nil {
		return nil, err
	}
	waited = waited.With(ojson.Member{Key: "click", Value: clickWait})
	if browser == "ios" {
		_, err = page.Run("Promise.resolve((document.querySelector('" + item + " > summary').click(), true))")
	} else {
		err = page.Click(item + " > summary")
	}
	if err != nil {
		return nil, err
	}
	if err = wait(120); err != nil {
		return nil, err
	}
	opening, err := page.Run(read)
	if err != nil {
		return nil, err
	}
	if err = wait(580); err != nil {
		return nil, err
	}
	opened, err := page.Run(read)
	if err != nil {
		return nil, err
	}
	var ringsGot ojson.Value
	if browser != "ios" {
		tab := "Tab"
		if browser == "safari" {
			tab = "Alt+Tab"
		}
		ringResults := ojson.Object{}
		for _, width := range []int{1200, 390} {
			if err := page.Size(width, 900); err != nil {
				return nil, err
			}
			for _, ringCase := range rings {
				if err := page.Go(origin + "/ring.html"); err != nil {
					return nil, err
				}
				if err := wait(300); err != nil {
					return nil, err
				}
				focused := false
				for i := 0; i < 12 && !focused; i++ {
					if err := page.Press(tab); err != nil {
						return nil, err
					}
					active, err := page.Run("Promise.resolve(document.activeElement === document.querySelector(" + quoted(ringCase.target) + "))")
					if err != nil {
						return nil, err
					}
					focused = truthy(active)
				}
				if err := wait(300); err != nil {
					return nil, err
				}
				// read again, up to three times, if the window was behind as it was read
				var res ojson.Value = ojson.Object{{Key: "focused", Value: ojson.Bool(focused)}}
				for tries := 0; focused && tries < 3 && !truthy(get(res, "hasFocus")); tries++ {
					ringWait, err := front()
					if err != nil {
						return nil, err
					}
					waited = waited.With(ojson.Member{Key: fmt.Sprintf("%s at %d, %d", ringCase.name, width, tries+1), Value: ringWait})
					shot, err := page.Shot()
					if err != nil {
						return nil, err
					}
					if res, err = page.Run("(async () => {\n" + src + "\nreturn ring(" + quoted(ringCase.target) + ", " + quoted(shot) + ");\n})()"); err != nil {
						return nil, err
					}
				}
				ringResults = ringResults.With(ojson.Member{Key: fmt.Sprintf("%s at %d", ringCase.name, width), Value: res})
			}
		}
		ringsGot = ringResults
	}
	return ojson.Object{{Key: "waited", Value: waited}, {Key: "closed", Value: closed}, {Key: "opening", Value: opening}, {Key: "opened", Value: opened}, {Key: "rings", Value: ringsGot}}, nil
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
