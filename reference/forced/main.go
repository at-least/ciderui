// Command forced: go run ./reference/forced: MEASURED.md holds its claims and method.
// It builds and writes page.html first (page.go), then serves the page it built in
// Playwright's Chromium and Firefox, whatever BROWSER names.
package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"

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
	page, err := writePage(repo, pinned.New(cacheDir, os.Environ(), http.DefaultClient))
	if err != nil {
		os.Exit(probecmd.Finish(false, err))
	}
	held, err := run(repo, page)
	os.Exit(probecmd.Finish(held, err))
}

type mode struct {
	name    string
	browser string
	options probe.Options
}

var modes = []mode{
	{name: "chromium", browser: "chromium", options: probe.Options{}},
	{name: "chromium-forced", browser: "chromium", options: probe.Options{ForcedColors: true}},
	{name: "chromium-forced-dark", browser: "chromium", options: probe.Options{ForcedColors: true, Dark: true}},
	{name: "firefox", browser: "firefox", options: probe.Options{}},
	{name: "firefox-forced", browser: "firefox", options: probe.Options{ForcedColors: true}},
}

// a PNG's pixels, decoded in an unforced Chromium page with no color
// conversion
const decodeFn = `async (b64) => {
  const bytes = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
  const bmp = await createImageBitmap(new Blob([bytes], { type: 'image/png' }), { colorSpaceConversion: 'none', premultiplyAlpha: 'none' });
  const c = new OffscreenCanvas(bmp.width, bmp.height);
  const g = c.getContext('2d');
  g.drawImage(bmp, 0, 0);
  return { w: bmp.width, h: bmp.height, d: Array.from(g.getImageData(0, 0, bmp.width, bmp.height).data) };
}`

type picture struct {
	Width  int   `json:"w"`
	Height int   `json:"h"`
	Data   []int `json:"d"`
}

func (pic picture) pixel(x, y int) string {
	offset := (y*pic.Width + x) * 4
	return fmt.Sprintf("rgb(%d,%d,%d)", pic.Data[offset], pic.Data[offset+1], pic.Data[offset+2])
}

type measurement struct {
	forced  bool
	browser string
	options [2]string
}

func (meas measurement) record(date ojson.String) ojson.Object {
	return ojson.Object{
		{Key: "date", Value: date},
		{Key: "forced", Value: ojson.Bool(meas.forced)},
		{Key: "browser", Value: ojson.String(meas.browser)},
		{Key: "options", Value: ojson.Array{ojson.String(meas.options[0]), ojson.String(meas.options[1])}},
	}
}

func evaluateClaims(wantForced bool, meas measurement) []probecmd.Claim {
	not := "not "
	if wantForced {
		not = ""
	}
	return []probecmd.Claim{
		{
			Text: fmt.Sprintf("forced colors %smatched (the control)", not),
			OK:   meas.forced == wantForced,
		},
		{
			Text: "the checked option drawn unlike the unchecked one (the control)",
			OK:   meas.options[0] != meas.options[1],
		},
	}
}

func formatReport(modeName, browserName string, claims []probecmd.Claim) (string, bool) {
	lines, held := probecmd.Lines("  ", claims)
	return modeName + ": " + browserName + "\n" + lines, held
}

func parseForcedAndBrowser(raw ojson.Value) (bool, string, error) {
	media, ok := raw.(ojson.Object)
	if !ok {
		return false, "", fmt.Errorf("the page gave %T", raw)
	}
	forced, ok := media.Get("forced").(ojson.Bool)
	if !ok {
		return false, "", errors.New("no forced-colors match")
	}
	browserName, ok := media.Get("browser").(ojson.String)
	if !ok {
		return false, "", errors.New("no browser in the user agent")
	}
	return bool(forced), string(browserName), nil
}

// pageHandler serves page at every path; a page not built is an error, never an empty page
func pageHandler(page []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if len(page) == 0 {
			http.Error(w, "no page built", http.StatusInternalServerError)
			return
		}
		w.Header().Set("content-type", "text/html; charset=utf-8")
		if _, err := w.Write(page); err != nil {
			fmt.Fprintln(os.Stderr, "forced: serve:", err)
		}
	})
}

func run(repo kit.Repo, pageHTML []byte) (pass bool, err error) {
	server, origin, err := probe.ServeHandler(pageHandler(pageHTML))
	if err != nil {
		return false, err
	}
	defer server.Close()
	reader, err := probe.Open("chromium", "about:blank", nil)
	if err != nil {
		return false, err
	}
	defer func() { err = probecmd.CloseAfter(err, reader) }()
	decode := func(png []byte) (picture, error) {
		raw, evalErr := reader.Playwright().Evaluate(decodeFn, base64.StdEncoding.EncodeToString(png))
		if evalErr != nil {
			return picture{}, evalErr
		}
		encoded, marshalErr := json.Marshal(raw)
		if marshalErr != nil {
			return picture{}, marshalErr
		}
		var pic picture
		return pic, json.Unmarshal(encoded, &pic)
	}

	pageURL := origin + "/"
	var measured []measurement
	for _, entry := range modes {
		opts := entry.options
		page, openErr := probe.Open(entry.browser, pageURL, &opts)
		if openErr != nil {
			return false, openErr
		}
		meas, readErr := read(page, decode)
		if readErr = probecmd.CloseAfter(readErr, page); readErr != nil {
			return false, readErr
		}
		measured = append(measured, meas)
	}
	date := probe.Date()
	pass = true
	for i, entry := range modes {
		if recErr := probe.Record(repo.ResultsDir("forced"), entry.name+".json", measured[i].record(date)); recErr != nil {
			return false, recErr
		}
		report, modePass := formatReport(entry.name, measured[i].browser, evaluateClaims(entry.options.ForcedColors, measured[i]))
		fmt.Print(report)
		pass = pass && modePass
	}
	return pass, nil
}

func read(page probe.Page, decode func([]byte) (picture, error)) (measurement, error) {
	if err := page.Size(1200, 900); err != nil {
		return measurement{}, err
	}
	if _, err := page.Run("document.fonts.ready"); err != nil {
		return measurement{}, err
	}
	shot := func(selector string, index int) (picture, error) {
		png, shotErr := page.Playwright().Locator(selector).Nth(index).Screenshot()
		if shotErr != nil {
			return picture{}, shotErr
		}
		return decode(png)
	}
	raw, err := page.Run(`Promise.resolve({
    forced: matchMedia('(forced-colors: active)').matches,
    browser: navigator.userAgent.match(/(Chrome|Firefox)\/[\d.]+/)[0],
  })`)
	if err != nil {
		return measurement{}, err
	}
	forced, browserName, err := parseForcedAndBrowser(raw)
	if err != nil {
		return measurement{}, err
	}
	// an option's edge: the pixel 1px in from its left side at its middle
	unchecked, err := shot("#opt .cui-option-label", 0)
	if err != nil {
		return measurement{}, err
	}
	checked, err := shot("#opt .cui-option-label", 1)
	if err != nil {
		return measurement{}, err
	}
	return measurement{
		forced:  forced,
		browser: browserName,
		options: [2]string{
			unchecked.pixel(1, unchecked.Height/2),
			checked.pixel(1, checked.Height/2),
		},
	}, nil
}
