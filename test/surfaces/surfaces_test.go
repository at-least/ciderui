//go:build browser

// @trap: Every example on every surface, not listed cases: six times a site built on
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
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/pinned"
	"github.com/mxschmitt/playwright-go"
)

const workerCount = 4

// @invariant: layout contrast rules run here; DOM rules already ran on the host (test/axe).
// @trap: axe puts 1:1 contrast in incomplete rather than violations, so mutation checks must use a low non-1:1 ratio.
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
	// @external: every face loaded before the first example is drawn, and the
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
	example, err := os.ReadFile(filepath.Join(kit.Root, item.part.Dir, "examples", item.file))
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

// @invariant: four workers swap body on reused per-set pages (with axe loaded once) and write findings by index to preserve order.
func TestSurfaces(t *testing.T) {
	axeDir, err := pinned.Axe()
	if err != nil {
		t.Fatal(err)
	}
	axe, err := os.ReadFile(filepath.Join(axeDir, "axe.min.js"))
	if err != nil {
		t.Fatal(err)
	}
	axeScript := string(axe)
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
			for _, surface := range kit.Surfaces[part.Set] {
				cases = append(cases, surfaceCase{part: part, file: file, surface: surface})
			}
		}
	}
	jobs := make(chan int, len(cases))
	for i := range cases {
		jobs <- i
	}
	close(jobs)
	found := make([][]string, len(cases))
	errs := make([]error, len(cases))
	workerErrs := make([]error, workerCount)
	pool := browser.NewPool(t, workerCount)
	var workers sync.WaitGroup
	for workerIndex := range workerCount {
		workers.Add(1)
		go func() {
			defer workers.Done()
			instance, takeErr := pool.Take()
			if takeErr != nil {
				workerErrs[workerIndex] = takeErr
				return
			}
			pages := map[string]*browser.Page{}
			defer func() {
				for _, page := range pages {
					if closeErr := page.Close(); closeErr != nil {
						workerErrs[workerIndex] = errors.Join(workerErrs[workerIndex], closeErr)
					}
				}
				pool.Give(instance)
			}()
			for i := range jobs {
				item := cases[i]
				page := pages[item.part.Set]
				if page == nil {
					opened, openErr := openSurfacePage(instance, item.part.Set, axeScript)
					if openErr != nil {
						errs[i] = openErr
						return
					}
					pages[item.part.Set] = opened
					page = opened
				}
				violations, auditErr := auditSurfaceCase(page, item, rules)
				if auditErr != nil {
					errs[i] = auditErr
					return
				}
				found[i] = violations
			}
		}()
	}
	workers.Wait()
	for _, err := range workerErrs {
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	for i, item := range cases {
		check.Equal(t, fmt.Sprintf("%s/%s on the %s", item.part.Name, item.file, item.surface.Name), strings.Join(found[i], " | "), "")
	}
}
