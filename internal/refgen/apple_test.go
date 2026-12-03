package refgen

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/reference"
)

const sampleAppleRecord = `{
 "url": "https://www.apple.com/",
 "finalUrl": "https://www.apple.com/",
 "browser": "chromium",
 "date": "2026-11-15T00:00:00.000Z",
 "widths": {
  "390": {
   "a": {
    "html": "<a>",
    "styles": {
     "color": ""
    },
    "keyframes": {},
    "box": {
     "width": 0.5,
     "height": 0,
     "top": 0,
     "left": 0
    },
    "animations": []
   },
   "b": null,
   "c": {
    "html": "<b>",
    "styles": {}
   }
  }
 }
}`

func TestPageJSONPreservesMissingEmptyAndZeroBox(t *testing.T) {
	page := reference.Page{
		Name:     "home",
		URL:      "https://www.apple.com/",
		FinalURL: "https://www.apple.com/",
		Browser:  "chromium",
		Date:     "2026-11-15T00:00:00.000Z",
		Widths: []reference.Width{
			{
				Width: 390,
				Probes: []reference.Probe{
					{
						Name:       "a",
						HTML:       "<a>",
						Styles:     []reference.Style{{Name: "color", Text: ""}},
						Keyframes:  []reference.Keyframes{},
						Box:        &reference.Box{Width: 0.5, Height: 0, At: &reference.Position{Top: 0, Left: 0}},
						Animations: []reference.Animation{},
					},
					{
						Name:    "b",
						Missing: true,
					},
					{
						Name:   "c",
						HTML:   "<b>",
						Styles: []reference.Style{},
					},
				},
			},
		},
	}

	got := string(ojson.Marshal(PageJSON(page)))
	if got != sampleAppleRecord {
		t.Errorf("PageJSON() =\n%s\nwant:\n%s", got, sampleAppleRecord)
	}
}

func TestWriteRecordWritesPageAndRegistry(t *testing.T) {
	dir := t.TempDir()
	parsed, err := ojson.Parse([]byte(sampleAppleRecord))
	if err != nil {
		t.Fatalf("parse sample apple record: %v", err)
	}

	if err = WriteRecord(dir, "home", parsed); err != nil {
		t.Fatalf("WriteRecord(home) failed: %v", err)
	}

	pageBytes, err := os.ReadFile(filepath.Join(dir, "home.go"))
	if err != nil {
		t.Fatalf("read written home.go: %v", err)
	}
	if !strings.Contains(string(pageBytes), "var Home = reference.Page{") {
		t.Errorf("home.go missing Home declaration:\n%s", pageBytes)
	}

	registryBytes, err := os.ReadFile(filepath.Join(dir, "pages.go"))
	if err != nil {
		t.Fatalf("read written pages.go: %v", err)
	}
	if !strings.Contains(string(registryBytes), `"home": Home,`) {
		t.Errorf("pages.go missing home registry entry:\n%s", registryBytes)
	}
}

func TestWriteRecordRejectsMalformedJSON(t *testing.T) {
	cases := []struct {
		name string
		from string
		to   string
		want string
	}{
		{
			name: "unknown key",
			from: `"html": "<b>"`,
			to:   `"html": "<b>", "seen": 1`,
			want: `unknown key "seen"`,
		},
		{
			name: "duplicate key",
			from: `"html": "<b>"`,
			to:   `"html": "<b>", "html": "<c>"`,
			want: `key "html" twice`,
		},
		{
			name: "missing required key",
			from: `"html": "<b>",`,
			to:   ``,
			want: `no "html"`,
		},
		{
			name: "box top without left",
			from: ",\n     \"left\": 0",
			to:   ``,
			want: `top without a left`,
		},
		{
			name: "animation direction without seen",
			from: `"animations": []`,
			to:   `"animations": [{"kind": "css", "what": "opacity", "on": "a", "duration": 100, "delay": 0, "direction": "normal", "easing": "ease", "from": "0", "to": "1"}]`,
			want: `a direction or a seen, not both`,
		},
	}

	for _, entry := range cases {
		t.Run(entry.name, func(t *testing.T) {
			raw := strings.Replace(sampleAppleRecord, entry.from, entry.to, 1)
			parsed, err := ojson.Parse([]byte(raw))
			if err != nil {
				t.Fatalf("parse malformed json: %v", err)
			}
			err = WriteRecord(t.TempDir(), "home", parsed)
			if err == nil || !strings.Contains(err.Error(), entry.want) {
				t.Errorf("WriteRecord(%s) = %v, want error containing %q", entry.name, err, entry.want)
			}
		})
	}
}

func TestWriteRecordRejectsInvalidRecordName(t *testing.T) {
	parsed, err := ojson.Parse([]byte(sampleAppleRecord))
	if err != nil {
		t.Fatalf("parse sample apple record: %v", err)
	}

	if err := WriteRecord(t.TempDir(), "pages", parsed); err == nil || !strings.Contains(err.Error(), "registry's name") {
		t.Errorf("WriteRecord(pages) = %v, want registry name error", err)
	}
	if err := WriteRecord(t.TempDir(), "123", parsed); err == nil || !strings.Contains(err.Error(), "starts with no letter") {
		t.Errorf("WriteRecord(123) = %v, want non-letter start error", err)
	}
}

func TestWriteRecordCollisionLeavesDirClean(t *testing.T) {
	dir := t.TempDir()
	parsed, err := ojson.Parse([]byte(sampleAppleRecord))
	if err != nil {
		t.Fatalf("parse sample apple record: %v", err)
	}

	if err = WriteRecord(dir, "foo-bar", parsed); err != nil {
		t.Fatalf("initial WriteRecord(foo-bar) failed: %v", err)
	}
	firstBytes, err := os.ReadFile(filepath.Join(dir, "foo-bar.go"))
	if err != nil {
		t.Fatalf("read foo-bar.go: %v", err)
	}
	pagesBefore, err := os.ReadFile(filepath.Join(dir, "pages.go"))
	if err != nil {
		t.Fatalf("read pages.go: %v", err)
	}

	err = WriteRecord(dir, "foo_bar", parsed)
	if err == nil || !strings.Contains(err.Error(), `both FooBar in Go`) {
		t.Fatalf("WriteRecord collision = %v, want FooBar collision error", err)
	}

	if _, statErr := os.Stat(filepath.Join(dir, "foo_bar.go")); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("stat foo_bar.go = %v, want os.ErrNotExist", statErr)
	}
	gotFirst, err := os.ReadFile(filepath.Join(dir, "foo-bar.go"))
	if err != nil {
		t.Fatalf("read foo-bar.go after collision: %v", err)
	}
	if string(gotFirst) != string(firstBytes) {
		t.Errorf("foo-bar.go changed on collision:\ngot:\n%s\nwant:\n%s", gotFirst, firstBytes)
	}
	pagesAfter, err := os.ReadFile(filepath.Join(dir, "pages.go"))
	if err != nil {
		t.Fatalf("read pages.go after collision: %v", err)
	}
	if string(pagesAfter) != string(pagesBefore) {
		t.Errorf("pages.go changed on collision:\ngot:\n%s\nwant:\n%s", pagesAfter, pagesBefore)
	}

	updatedRaw := strings.Replace(sampleAppleRecord, `"browser": "chromium"`, `"browser": "webkit"`, 1)
	updatedParsed, err := ojson.Parse([]byte(updatedRaw))
	if err != nil {
		t.Fatalf("parse updated apple record: %v", err)
	}
	if err = WriteRecord(dir, "foo-bar", updatedParsed); err != nil {
		t.Fatalf("overwrite existing record failed: %v", err)
	}
	gotUpdated, err := os.ReadFile(filepath.Join(dir, "foo-bar.go"))
	if err != nil {
		t.Fatalf("read updated foo-bar.go: %v", err)
	}
	if !strings.Contains(string(gotUpdated), `Browser:  "webkit"`) {
		t.Errorf("updated foo-bar.go missing webkit browser:\n%s", gotUpdated)
	}
}

func TestMergeRecordNames(t *testing.T) {
	cases := []struct {
		name  string
		files []string
		add   string
		want  []string
	}{
		{
			name:  "empty dir",
			files: nil,
			add:   "home",
			want:  []string{"home"},
		},
		{
			name:  "filters non-records and sorts",
			files: []string{"retail-dark.go", "pages.go", "home_test.go", "README.md", "apple.go"},
			add:   "home",
			want:  []string{"apple", "home", "retail-dark"},
		},
		{
			name:  "deduplicates existing record",
			files: []string{"home.go", "pages.go"},
			add:   "home",
			want:  []string{"home"},
		},
		{
			name:  "keeps colliding names for registry check",
			files: []string{"foo-bar.go", "pages.go"},
			add:   "foo_bar",
			want:  []string{"foo-bar", "foo_bar"},
		},
	}
	for _, entry := range cases {
		t.Run(entry.name, func(t *testing.T) {
			got := mergeRecordNames(entry.files, entry.add)
			if !slices.Equal(got, entry.want) {
				t.Errorf("mergeRecordNames(%v, %q) = %v, want %v", entry.files, entry.add, got, entry.want)
			}
		})
	}
}
