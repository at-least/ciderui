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
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/records"
	"github.com/at-least/ciderui/internal/reference"
	"github.com/mxschmitt/playwright-go"
)

const recordCommand = records.ChromiumRecord + " ./test/pictures"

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
	// every face loaded before the first resize: one first asked for after a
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

func captureExample(page *browser.Page, item example) ([]shot, error) {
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
		picture, err := page.Page.Screenshot(playwright.PageScreenshotOptions{
			FullPage:   playwright.Bool(true),
			Animations: playwright.ScreenshotAnimationsDisabled,
			Caret:      playwright.ScreenshotCaretHide,
		})
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(picture)
		taken[widthIndex] = shot{hash: hex.EncodeToString(sum[:]), picture: picture}
	}
	return taken, nil
}

// captureTurn takes the pictures of the examples at a worker's turn, every workerCount-th from its own
// index, on a page per set: which example a page drew before another is the same in every run
func captureTurn(instance *browser.Browser, worker int, examples []example, shots [][]shot) (err error) {
	pages := map[string]*browser.Page{}
	defer func() {
		for _, page := range pages {
			err = errors.Join(err, page.Close())
		}
	}()
	for i := worker; i < len(examples); i += workerCount {
		item := examples[i]
		page := pages[item.part.Set]
		if page == nil {
			if page, err = openExamplePage(instance, item.part.Set); err != nil {
				return fmt.Errorf("%s/%s: %w", item.part.Name, item.file, err)
			}
			pages[item.part.Set] = page
		}
		if shots[i], err = captureExample(page, item); err != nil {
			return fmt.Errorf("%s/%s: %w", item.part.Name, item.file, err)
		}
	}
	return nil
}

func TestEveryExamplesPictureAtEachWidthIsItsRecord(t *testing.T) {
	recording, err := records.Recording(os.Getenv(records.UpdateEnv), recordCommand)
	if err != nil {
		t.Fatal(err)
	}
	goldenFile := filepath.Join(kit.Root, "test/pictures.json")
	golden := map[string]string{}
	// a recording reads the old record too, to show what it changes; with none yet every picture is new
	raw, err := os.ReadFile(goldenFile)
	if err != nil && (!recording || !errors.Is(err, os.ErrNotExist)) {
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
	// a worker writes an example's pictures at its index: pictures.json keeps the examples' order
	shots := make([][]shot, len(examples))
	workerErrs := make([]error, workerCount)
	pool := browser.NewPool(t, workerCount)
	var workers sync.WaitGroup
	for worker := range workerCount {
		workers.Go(func() {
			workerErrs[worker] = pool.Use(func(instance *browser.Browser) error {
				return captureTurn(instance, worker, examples, shots)
			})
		})
	}
	workers.Wait()
	if err := errors.Join(workerErrs...); err != nil {
		t.Fatal(err)
	}
	seen := make(ojson.Object, 0, len(examples)*len(reference.Widths))
	for i, item := range examples {
		for widthIndex, width := range reference.Widths {
			name := pictureKey(item, width)
			taken := shots[i][widthIndex]
			seen = append(seen, ojson.Member{Key: name, Value: ojson.String(taken.hash)})
			if !changed(golden[name], taken.hash) {
				continue
			}
			// a changed picture is kept for the reader
			saved := fmt.Sprintf("%s/%s-%s-%d.png", records.ChangedPicturesDir, item.part.Name, item.file, width)
			if err := os.MkdirAll(filepath.Join(kit.Root, records.ChangedPicturesDir), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(kit.Root, saved), taken.picture, 0o644); err != nil {
				t.Fatal(err)
			}
			if !recording {
				check.Hold(t, false, fmt.Sprintf("%spx: the picture changed, see %s (if meant: %s)", name, saved, recordCommand))
			} else {
				t.Logf("%spx: recorded anew, see %s", name, saved)
			}
		}
	}
	// a recording drops a name with no example from the record it writes: only a verifying run holds one
	if recording {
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
