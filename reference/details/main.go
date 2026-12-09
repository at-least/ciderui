// Command details: BROWSER=safari|ios|chrome|chromium|firefox go run ./reference/details:
// MEASURED.md holds its claims and method. Once BROWSER names a browser it writes
// page.html and ring.html (page.go), then runs.
package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/pinned"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/probecmd"
)

func main() {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		os.Exit(probecmd.Finish(false, err))
	}
	repo, err := kit.FindRepo(".")
	if err != nil {
		os.Exit(probecmd.Finish(false, err))
	}
	held, err := run(repo, pinned.New(cacheDir, os.Environ(), http.DefaultClient), os.Getenv("BROWSER"))
	os.Exit(probecmd.Finish(held, err))
}

const item = ".cui-accordion-item:nth-child(2)"

// ring.html's: the first question in an answer, and the link beginning the
// example's first answer
var rings = []struct{ name, target string }{
	{"question", "#nested .cui-accordion-answer > .cui-accordion-item:first-child > .cui-accordion-title"},
	{"link", "#linked .cui-accordion-answer a"},
}

const read = "Promise.resolve((() => { const d = document.querySelector('" + item + "'); return { open: d.open, item: d.getBoundingClientRect().height, answer: d.querySelector('.cui-accordion-answer').getBoundingClientRect().height, chevron: getComputedStyle(d.querySelector('svg')).transform }; })())"

func quoted(text string) string {
	return string(ojson.Marshal(ojson.String(text)))
}

// on the simulator the question is clicked by script and nothing is pressed, so no ring is read
func said(drive probe.Drive) string {
	if tabKey(drive) == "" {
		return " (clicked by script; no Tab, no ring read)"
	}
	return ""
}

// tabKey is the key that moves the focus on drive; none on the simulator, where nothing is pressed and no ring
// is read
func tabKey(drive probe.Drive) string {
	switch drive {
	case probe.Simulator:
		return ""
	case probe.Safari:
		return "Alt+Tab"
	case probe.Playwright:
	}
	return "Tab"
}

// a side shown: at least a column of the screen's pixels the element's
// height in the accent, beside it
func ringSideShown(result ojson.Value, side string) bool {
	return ojson.Truthy(ojson.At(result, "focused")) && ojson.Truthy(ojson.At(result, "visible")) && ojson.Num(ojson.At(result, side)) >= ojson.Num(ojson.At(result, "height"))*ojson.Num(ojson.At(result, "scale"))
}

func claimsOf(got ojson.Object) []probecmd.Claim {
	closed, opening, opened := got.Get("closed"), got.Get("opening"), got.Get("opened")
	claims := []probecmd.Claim{
		{Text: "it opens with no script, its answer shown", OK: !ojson.Truthy(ojson.At(closed, "open")) && ojson.Truthy(ojson.At(opened, "open")) && ojson.Num(ojson.At(opened, "item")) > ojson.Num(ojson.At(closed, "item"))+30 && ojson.Num(ojson.At(opened, "answer")) > 30},
		{Text: "its chevron turned up", OK: ojson.Is(ojson.At(opened, "chevron"), "matrix(1, 0, 0, -1, 0, 0)")},
		{Text: "it opens at once (its full height 120ms on)", OK: ojson.Num(ojson.At(opening, "item")) == ojson.Num(ojson.At(opened, "item"))},
	}
	ringsGot, _ := got.Get("rings").(ojson.Object)
	for _, member := range ringsGot {
		name, width, _ := strings.Cut(member.Key, " at ")
		what, right := "link beginning an answer", ""
		if name == "question" {
			what, right = "question in an answer", ", and its right"
		}
		claims = append(claims, probecmd.Claim{
			Text: fmt.Sprintf("the %s, focused by the keyboard at %spx: its ring's left side shown%s", what, width, right),
			OK:   ringSideShown(member.Value, "left") && (name != "question" || ringSideShown(member.Value, "right")),
		})
	}
	return claims
}

// browserName is BROWSER's value
func run(repo kit.Repo, tools *pinned.Cache, browserName string) (bool, error) {
	browser, err := probe.Browser(browserName)
	if err != nil {
		return false, err
	}
	pageHTML, ringHTML, err := writePages(repo, tools)
	if err != nil {
		return false, err
	}
	server, origin, err := probe.ServeHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "text/html; charset=utf-8")
		if r.URL.RequestURI() == "/ring.html" {
			w.Write(ringHTML)
			return
		}
		w.Write(pageHTML)
	}))
	if err != nil {
		return false, err
	}
	defer server.Close()
	ringJS, err := os.ReadFile(filepath.Join(repo.ReferenceDir("details"), "ring.js"))
	if err != nil {
		return false, err
	}
	page, err := probe.Open(browser, origin+"/", &probe.Options{Safari: probe.FreshSafari})
	if err != nil {
		return false, err
	}
	drive := probe.DriveOf(browser)
	got, err := steps(page, drive, origin, string(ringJS))
	label := page.Label()
	err = probecmd.CloseAfter(err, page)
	if err != nil {
		return false, err
	}
	if err := probe.Record(repo.ResultsDir("details"), browser+".json", ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}}.With(got...)); err != nil {
		return false, err
	}
	fmt.Println(label + said(drive))
	lines, held := probecmd.Lines("", claimsOf(got))
	fmt.Print(lines)
	return held, nil
}

// origin serves ring.html; ringJS is ring.js's source
func steps(page probe.Page, drive probe.Drive, origin, ringJS string) (ojson.Object, error) {
	waited := ojson.Object{}
	// Safari matches :focus and delivers clicks only when the window is in
	// front, so what needs it waits up to 10s and names how long (null: never)
	front := func() (ojson.Value, error) {
		for i := range 40 {
			hasFocus, err := page.Run("Promise.resolve(document.hasFocus())")
			if err != nil {
				return nil, err
			}
			if ojson.Truthy(hasFocus) {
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
	if drive == probe.Simulator {
		err = drive.Click(page, item+" > summary")
	} else {
		// the question is clicked by the pointer in Safari too, as Chrome's is (MEASURED.md), where
		// that drive's Click would press it by its keyboard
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
	if tab := tabKey(drive); tab != "" {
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
					focused = ojson.Truthy(active)
				}
				if err := wait(300); err != nil {
					return nil, err
				}
				// read again, up to three times, if the window was behind as it was read
				var res ojson.Value = ojson.Object{{Key: "focused", Value: ojson.Bool(focused)}}
				for tries := 0; focused && tries < 3 && !ojson.Truthy(ojson.At(res, "hasFocus")); tries++ {
					ringWait, err := front()
					if err != nil {
						return nil, err
					}
					waited = waited.With(ojson.Member{Key: fmt.Sprintf("%s at %d, %d", ringCase.name, width, tries+1), Value: ringWait})
					shot, err := page.Shot()
					if err != nil {
						return nil, err
					}
					if res, err = page.Run("(async () => {\n" + ringJS + "\nreturn ring(" + quoted(ringCase.target) + ", " + quoted(shot) + ");\n})()"); err != nil {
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
