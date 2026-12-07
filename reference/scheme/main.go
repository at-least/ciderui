// Command scheme: BROWSER=safari|ios|chrome|chromium|firefox go run ./reference/scheme
// Does light-dark() follow the color-scheme a section sets, and back again inside it?
// Serves page.html on 127.0.0.1 (the browsers: internal/probe); the result is
// results/<browser>.json.
package main

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	id   string
	have []string
	want []string
	ok   bool
}

func (entry claim) line() string {
	if entry.ok {
		return fmt.Sprintf("ok   %s: %s", entry.id, strings.Join(entry.have, " on "))
	}
	return fmt.Sprintf("FAIL %s: %s (want %s)", entry.id, strings.Join(entry.have, " on "), strings.Join(entry.want, " on "))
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

func run() (bool, error) {
	browser, err := probe.Browser(os.Getenv("BROWSER"))
	if err != nil {
		return false, err
	}
	html, err := os.ReadFile(filepath.Join(kit.ReferenceDir("scheme"), "page.html"))
	if err != nil {
		return false, err
	}
	src, err := os.ReadFile(filepath.Join(kit.ReferenceDir("scheme"), "scheme.js"))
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
	tcpAddr, isTCP := listener.Addr().(*net.TCPAddr)
	if !isTCP {
		return false, fmt.Errorf("listen addr: %T", listener.Addr())
	}
	page, err := probe.Open(browser, fmt.Sprintf("http://127.0.0.1:%d/", tcpAddr.Port), nil)
	if err != nil {
		return false, err
	}
	value, err := page.Run("(async () => {\n" + string(src) + "\nreturn scheme();\n})()")
	label := page.Label()
	err = closeAfter(page, err)
	if err != nil {
		return false, err
	}
	result, ok := value.(ojson.Object)
	if !ok {
		return false, fmt.Errorf("scheme() gave %T", value)
	}
	if err := probe.Record(kit.ResultsDir("scheme"), browser+".json", ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}}.With(result...)); err != nil {
		return false, err
	}
	fmt.Printf("%s\n%s\n", label, result.Get("ua"))
	pass := true
	for _, entry := range claimsOf(result) {
		pass = pass && entry.ok
		fmt.Println(entry.line())
	}
	if !pass {
		fmt.Println("FAIL")
		return false, nil
	}
	fmt.Println("PASS")
	return true, nil
}

func closeAfter(page probe.Page, err error) error {
	if closeErr := page.Close(); err == nil {
		err = closeErr
	}
	return err
}
