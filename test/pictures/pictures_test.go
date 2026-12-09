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
	"sync"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/harness"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/records"
	"github.com/at-least/ciderui/internal/reference"
)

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

func openExamplePage(repo kit.Repo, instance *browser.Browser, set string) (*browser.Page, error) {
	css, err := repo.Shipped(set)
	if err != nil {
		return nil, err
	}
	// every face loaded before the first resize: one first asked for after a
	// resize would be drawn in its fallback
	page, err := instance.Open(css, "", browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight})
	if err != nil {
		return nil, err
	}
	if _, err := page.Evaluate(`() => Promise.all([...document.fonts].map((face) => face.load()))`, nil); err != nil {
		return nil, errors.Join(err, page.Close())
	}
	return page, nil
}

func captureExample(repo kit.Repo, page *browser.Page, item example) ([]shot, error) {
	html, err := repo.FramedExampleHTML(item.part, item.file)
	if err != nil {
		return nil, err
	}
	if _, err := page.Evaluate(`(html) => { document.body.innerHTML = html; }`, html); err != nil {
		return nil, err
	}
	taken := make([]shot, len(reference.Widths))
	for widthIndex, width := range reference.Widths {
		if err := page.Resize(width); err != nil {
			return nil, err
		}
		picture, err := page.Screenshot()
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(picture)
		taken[widthIndex] = shot{hash: hex.EncodeToString(sum[:]), picture: picture}
	}
	return taken, nil
}

// every workerCount-th example from the worker's own index: a page draws the same examples in the same order
// in every run
func captureTurn(repo kit.Repo, instance *browser.Browser, worker int, examples []example, shots [][]shot) (err error) {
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
			if page, err = openExamplePage(repo, instance, item.part.Set); err != nil {
				return fmt.Errorf("%s/%s: %w", item.part.Name, item.file, err)
			}
			pages[item.part.Set] = page
		}
		if shots[i], err = captureExample(repo, page, item); err != nil {
			return fmt.Errorf("%s/%s: %w", item.part.Name, item.file, err)
		}
	}
	return nil
}

func TestEveryExamplesPictureAtEachWidthIsItsRecord(t *testing.T) {
	repo := harness.Repo(t)
	recording, err := records.Recording(os.Getenv(records.UpdateEnv), recordCommand)
	if err != nil {
		t.Fatal(err)
	}
	goldenFile := filepath.Join(repo.Root, "test/pictures.json")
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
	parts, err := repo.Parts()
	if err != nil {
		t.Fatal(err)
	}
	var examples []example
	for _, part := range parts {
		files, err := repo.ExampleFiles(part)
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
	pool := browser.NewPool(t, repo, workerCount, harness.InImage(t))
	var workers sync.WaitGroup
	for worker := range workerCount {
		workers.Go(func() {
			workerErrs[worker] = pool.Use(func(instance *browser.Browser) error {
				return captureTurn(repo, instance, worker, examples, shots)
			})
		})
	}
	workers.Wait()
	if err := errors.Join(workerErrs...); err != nil {
		t.Fatal(err)
	}
	taken := make([]picture, 0, len(examples)*len(reference.Widths))
	pngs := map[string][]byte{}
	for i, item := range examples {
		for widthIndex, width := range reference.Widths {
			name := pictureKey(item, width)
			file := fmt.Sprintf("%s/%s-%s-%d.png", records.ChangedPicturesDir, item.part.Name, item.file, width)
			taken = append(taken, picture{name: name, hash: shots[i][widthIndex].hash, file: file})
			pngs[name] = shots[i][widthIndex].picture
		}
	}
	plan := planRecord(recording, golden, taken)
	if len(plan.save) > 0 {
		if err := os.MkdirAll(filepath.Join(repo.Root, records.ChangedPicturesDir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range plan.save {
		if err := os.WriteFile(filepath.Join(repo.Root, p.file), pngs[p.name], 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if plan.record != nil {
		if err := os.WriteFile(goldenFile, plan.record, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, note := range plan.notes {
		t.Log(note)
	}
	for _, failure := range plan.failures {
		t.Error(failure)
	}
}
