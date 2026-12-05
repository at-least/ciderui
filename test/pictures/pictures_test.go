//go:build browser

package pictures

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/check"
	"github.com/at-least/ciderui/internal/harness"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/reference"
	"github.com/mxschmitt/playwright-go"
)

// @invariant: a changed picture is written here for a reader to see, by a run that fails for it and by one
// that records it; scripts/docker empties it before each run and copies it back after
const failedDir = "test/pictures-failed"

const recordCommand = harness.ChromiumRecord + " ./test/pictures"

const workerCount = 4

type example struct {
	part kit.Part
	file string
}

type shot struct {
	hash    string
	picture []byte
}

func pictureKey(item example, width int) string {
	return fmt.Sprintf("%s/%s at %d", item.part.Name, item.file, width)
}

func openExamplePage(instance *browser.Browser, set string) (*browser.Page, error) {
	css, err := kit.Shipped(set)
	if err != nil {
		return nil, err
	}
	// @external: every face loaded before the first resize: one first asked for after a
	// resize would be drawn in its fallback
	page, err := instance.Open(css, "", browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight})
	if err != nil {
		return nil, err
	}
	if _, err := page.Page.Evaluate(`() => Promise.all([...document.fonts].map((face) => face.load()))`); err != nil {
		return nil, errors.Join(err, page.Close())
	}
	return page, nil
}

func captureExample(page *browser.Page, item example, golden map[string]string) ([]shot, error) {
	html, err := kit.FramedExampleHTML(item.part, item.file)
	if err != nil {
		return nil, err
	}
	if _, err := page.Page.Evaluate(`(html) => { document.body.innerHTML = html; }`, html); err != nil {
		return nil, err
	}
	taken := make([]shot, len(reference.Widths))
	for widthIndex, width := range reference.Widths {
		if err := page.Resize(width); err != nil {
			return nil, err
		}
		// @external: a changed picture is kept for the reader (under failedDir): the
		// check reads it after every worker is done, in the list's order
		picture, err := page.Page.Screenshot(playwright.PageScreenshotOptions{
			FullPage:   playwright.Bool(true),
			Animations: playwright.ScreenshotAnimationsDisabled,
			Caret:      playwright.ScreenshotCaretHide,
		})
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(picture)
		hash := hex.EncodeToString(sum[:])
		taken[widthIndex].hash = hash
		if keep, _ := judge(golden[pictureKey(item, width)], hash, false); keep {
			taken[widthIndex].picture = picture
		}
	}
	return taken, nil
}

// @invariant: a worker writes an example's pictures at its index: pictures.json keeps the examples' order
func TestPictures(t *testing.T) {
	update, err := harness.Recording(os.Getenv(harness.UpdateEnv), recordCommand)
	if err != nil {
		t.Fatal(err)
	}
	goldenFile := filepath.Join(kit.Root, "test/pictures.json")
	golden := map[string]string{}
	// @invariant: a recording reads the old record too, to show what it changes; with none yet every picture is new
	raw, err := os.ReadFile(goldenFile)
	if err != nil && (!update || !errors.Is(err, os.ErrNotExist)) {
		t.Fatal(err)
	}
	if err == nil {
		if err = json.Unmarshal(raw, &golden); err != nil {
			t.Fatal(err)
		}
	}
	parts, err := kit.Parts()
	if err != nil {
		t.Fatal(err)
	}
	var examples []example
	for _, part := range parts {
		files, err := kit.ExampleFiles(part)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			examples = append(examples, example{part: part, file: file})
		}
	}
	var (
		mu         sync.Mutex
		workerErrs []error
		shots      = make([][]shot, len(examples))
		errs       = make([]error, len(examples))
	)
	recordWorkerErr := func(err error) {
		mu.Lock()
		workerErrs = append(workerErrs, err)
		mu.Unlock()
	}
	jobs := make(chan int, len(examples))
	for i := range examples {
		jobs <- i
	}
	close(jobs)
	pool := browser.NewPool(t, workerCount)
	var workers sync.WaitGroup
	for range workerCount {
		workers.Add(1)
		go func() {
			defer workers.Done()
			instance, err := pool.Take()
			if err != nil {
				recordWorkerErr(err)
				return
			}
			pages := map[string]*browser.Page{}
			defer func() {
				for _, page := range pages {
					if closeErr := page.Close(); closeErr != nil {
						recordWorkerErr(closeErr)
					}
				}
				pool.Give(instance)
			}()
			for i := range jobs {
				item := examples[i]
				page := pages[item.part.Set]
				if page == nil {
					page, err = openExamplePage(instance, item.part.Set)
					if err != nil {
						errs[i] = err
						return
					}
					pages[item.part.Set] = page
				}
				taken, err := captureExample(page, item, golden)
				if err != nil {
					errs[i] = err
					return
				}
				shots[i] = taken
			}
		}()
	}
	workers.Wait()
	for _, err := range workerErrs {
		t.Fatal(err)
	}
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	seen := make(ojson.Object, 0, len(examples)*len(reference.Widths))
	for i, item := range examples {
		for widthIndex, width := range reference.Widths {
			name := pictureKey(item, width)
			seen = append(seen, ojson.Member{Key: name, Value: ojson.String(shots[i][widthIndex].hash)})
			saved := fmt.Sprintf("%s/%s-%s-%d.png", failedDir, item.part.Name, item.file, width)
			keep, fail := judge(golden[name], shots[i][widthIndex].hash, update)
			if !keep {
				continue
			}
			if err := os.MkdirAll(filepath.Join(kit.Root, failedDir), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(kit.Root, saved), shots[i][widthIndex].picture, 0o644); err != nil {
				t.Fatal(err)
			}
			if fail {
				check.Hold(t, false, fmt.Sprintf("%spx: the picture changed, see %s (if meant: %s)", name, saved, recordCommand))
			} else {
				t.Logf("%spx: recorded anew, see %s", name, saved)
			}
		}
	}
	// @invariant: a recording drops a name with no example from the record it writes: only a verifying run holds one
	if update {
		if err := os.WriteFile(goldenFile, append(ojson.Marshal(seen), '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	var unseen []string
	for name := range golden {
		if seen.Get(name) == nil {
			unseen = append(unseen, name)
		}
	}
	slices.Sort(unseen)
	check.Equal(t, "every name in pictures.json has an example", strings.Join(unseen, " "), "")
}
