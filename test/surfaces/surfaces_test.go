//go:build browser

// Every example on every surface, not listed cases: six times a site built on
// ciderui (crashcart) found a failing pair the cases had not listed.
package surfaces

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/check"
	harness "github.com/at-least/ciderui/internal/harness"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/pinned"
	"github.com/mxschmitt/playwright-go"
)

const workerCount = 4

// axe puts 1:1 contrast in incomplete rather than violations
var rules = []string{"color-contrast", "link-in-text-block"}

type surfaceCase struct {
	part    kit.Part
	file    string
	surface kit.Surface
}

func openSurfacePage(instance *browser.Browser, set, axeScript string) (*browser.Page, error) {
	css, err := kit.Shipped(set)
	if err != nil {
		return nil, err
	}
	page, err := instance.Open(css, "", browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight})
	if err != nil {
		return nil, err
	}
	// every face loaded before the first example is drawn, and the
	// page settled once: a later example swaps the body of a ready page
	if _, err := page.Page.Evaluate(`() => Promise.all([...document.fonts].map((face) => face.load()))`); err != nil {
		return nil, errors.Join(err, page.Close())
	}
	if err := page.Settle(); err != nil {
		return nil, errors.Join(err, page.Close())
	}
	if _, err := page.Page.AddScriptTag(playwright.PageAddScriptTagOptions{Content: playwright.String(axeScript)}); err != nil {
		return nil, errors.Join(err, page.Close())
	}
	return page, nil
}

func auditSurfaceCase(page *browser.Page, item surfaceCase, axeRules []string) ([]string, error) {
	example, err := kit.ExampleHTML(item.part, item.file)
	if err != nil {
		return nil, err
	}
	if _, err = page.Page.Evaluate(`(html) => { document.body.innerHTML = html; }`, item.surface.Open+string(example)+item.surface.Close); err != nil {
		return nil, err
	}
	if err = page.Settle(); err != nil {
		return nil, err
	}
	raw, err := page.Page.Evaluate(`async (rules) => {
  const r = await axe.run(document, { runOnly: { type: 'rule', values: rules }, resultTypes: ['violations'] });
  return r.violations.flatMap((v) => v.nodes.map((n) => v.id + ' ' + n.target.join(' ') + ': ' + n.failureSummary.replace(/\s+/g, ' ')));
}`, axeRules)
	if err != nil {
		return nil, err
	}
	var violations []string
	if err = browser.Decode(raw, &violations); err != nil {
		return nil, err
	}
	return violations, nil
}

// auditTurn audits the cases at a worker's turn, every workerCount-th from its own index, on a page per
// set: which case a page drew before another is the same in every run
func auditTurn(instance *browser.Browser, worker int, cases []surfaceCase, axeScript string, found [][]string) (err error) {
	pages := map[string]*browser.Page{}
	defer func() {
		for _, page := range pages {
			err = errors.Join(err, page.Close())
		}
	}()
	for i := worker; i < len(cases); i += workerCount {
		item := cases[i]
		where := fmt.Sprintf("%s/%s on the %s", item.part.Name, item.file, item.surface.Name)
		page := pages[item.part.Set]
		if page == nil {
			if page, err = openSurfacePage(instance, item.part.Set, axeScript); err != nil {
				return fmt.Errorf("%s: %w", where, err)
			}
			pages[item.part.Set] = page
		}
		if found[i], err = auditSurfaceCase(page, item, rules); err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
	}
	return nil
}

func TestEveryExamplesTextStandsItsContrastAndItsLinksStandOutOnEachSurfaceOfItsSet(t *testing.T) {
	axeDir, err := pinned.Tools.FetchAxe()
	if err != nil {
		t.Fatal(err)
	}
	axe, err := os.ReadFile(filepath.Join(axeDir, "axe.min.js"))
	if err != nil {
		t.Fatal(err)
	}
	parts, err := kit.Parts()
	if err != nil {
		t.Fatal(err)
	}
	var cases []surfaceCase
	for _, part := range parts {
		files, err := kit.ExampleFiles(part)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			for _, surface := range part.Surfaces {
				cases = append(cases, surfaceCase{part: part, file: file, surface: surface})
			}
		}
	}
	// a worker writes a case's findings at its index: the report keeps the cases' order
	found := make([][]string, len(cases))
	workerErrs := make([]error, workerCount)
	pool := browser.NewPool(t, workerCount)
	var workers sync.WaitGroup
	for worker := range workerCount {
		workers.Go(func() {
			workerErrs[worker] = pool.Use(func(instance *browser.Browser) error {
				return auditTurn(instance, worker, cases, string(axe), found)
			})
		})
	}
	workers.Wait()
	if err := errors.Join(workerErrs...); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no example on any surface was audited")
	}
	for i, item := range cases {
		check.Equal(t, fmt.Sprintf("%s/%s on the %s", item.part.Name, item.file, item.surface.Name), strings.Join(found[i], " | "), "")
	}
}

func TestMain(m *testing.M) { os.Exit(harness.Main(m)) }
