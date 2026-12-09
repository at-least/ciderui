// Command scheme: BROWSER=safari|ios|chrome|chromium|firefox go run ./reference/scheme
// Does light-dark() follow the color-scheme a section sets, and back again inside it?
// Serves page.html on 127.0.0.1 (the browsers: internal/probe); the result is
// results/<browser>.json.
package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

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

type claim struct {
	id   string
	have []string
	want []string
	ok   bool
}

// printed is the line the claim prints: what the section has, and what a failed one wanted
func (entry claim) printed() probecmd.Claim {
	text := entry.id + ": " + strings.Join(entry.have, " on ")
	if !entry.ok {
		text += " (want " + strings.Join(entry.want, " on ") + ")"
	}
	return probecmd.Claim{Text: text, OK: entry.ok}
}

func claimsOf(result ojson.Object) []claim {
	light := []string{"rgb(29, 29, 31)", "rgb(255, 255, 255)"}
	dark := []string{"rgb(245, 245, 247)", "rgb(0, 0, 0)"}
	targets := []struct {
		id   string
		pair []string
	}{
		{id: "page", pair: light},
		{id: "dark", pair: dark},
		{id: "in-dark", pair: dark},
		{id: "back", pair: light},
	}
	got, _ := result.Get("got").(ojson.Object)
	claims := make([]claim, 0, len(targets))
	for _, target := range targets {
		var have []string
		if items, isArray := got.Get(target.id).(ojson.Array); isArray {
			have = make([]string, 0, len(items))
			for _, item := range items {
				color, _ := item.(ojson.String)
				have = append(have, string(color))
			}
		}
		claims = append(claims, claim{
			id:   target.id,
			have: have,
			want: target.pair,
			ok:   slices.Equal(have, target.pair),
		})
	}
	return claims
}

// browserName is BROWSER's value
func run(repo kit.Repo, browserName string) (bool, error) {
	browser, err := probe.Browser(browserName)
	if err != nil {
		return false, err
	}
	html, err := os.ReadFile(filepath.Join(repo.ReferenceDir("scheme"), "page.html"))
	if err != nil {
		return false, err
	}
	src, err := os.ReadFile(filepath.Join(repo.ReferenceDir("scheme"), "scheme.js"))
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
	page, err := probe.Open(browser, origin+"/", &probe.Options{Safari: probe.FreshSafari})
	if err != nil {
		return false, err
	}
	value, err := page.Run("(async () => {\n" + string(src) + "\nreturn scheme();\n})()")
	label := page.Label()
	err = probecmd.CloseAfter(err, page)
	if err != nil {
		return false, err
	}
	result, ok := value.(ojson.Object)
	if !ok {
		return false, fmt.Errorf("scheme() gave %T", value)
	}
	if err := probe.Record(repo.ResultsDir("scheme"), browser+".json", ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}}.With(result...)); err != nil {
		return false, err
	}
	fmt.Printf("%s\n%s\n", label, result.Get("ua"))
	var printed []probecmd.Claim
	for _, entry := range claimsOf(result) {
		printed = append(printed, entry.printed())
	}
	lines, held := probecmd.Lines("", printed)
	fmt.Print(lines)
	if !held {
		fmt.Println("FAIL")
		return false, nil
	}
	fmt.Println("PASS")
	return true, nil
}
