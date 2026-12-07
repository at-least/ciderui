package refgen

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/reference"
)

const sampleDigest = "[\n  0,\n  1,\n  2,\n  3,\n  4,\n  5,\n  6,\n  7,\n  8,\n  9,\n  10,\n  11,\n  12,\n  13,\n  14,\n  15,\n  16,\n  17,\n  18,\n  19,\n  20,\n  21,\n  22,\n  23,\n  24,\n  25,\n  26,\n  27,\n  28,\n  29,\n  30,\n  255\n ]"

var sampleSignedInProbesRecord = `{
 "path": "/apps/<app>/analytics/overview",
 "window": [
  1920,
  898,
  2
 ],
 "browser": "Chrome/154.0.0.0",
 "date": "2026-10-24T03:29:35.360Z",
 "probes": {
  "menu.item": {
   "html": "a {sc-FBvLw}",
   "styles": {
    "height": "36px",
    "color": "rgb(0, 0, 0)"
   },
   "box": {
    "width": 225.5,
    "height": 36
   }
  },
  "menu.label": {
   "html": "div",
   "styles": {}
  }
 },
 "probesDigest": ` + sampleDigest + `,
 "readerDigest": ` + sampleReaderDigest + `,
 "sha256": ` + sampleSHA256 + `
}`

// the three digests of a record differ from each other, so a swap shows
var (
	sampleReaderDigest = strings.Replace(sampleDigest, "\n  1,", "\n  7,", 1)
	sampleSHA256       = strings.Replace(sampleDigest, "\n  2,", "\n  8,", 1)
)

var sampleSignedInTokensRecord = strings.Replace(sampleSignedInProbesRecord, `"probes": {
  "menu.item": {
   "html": "a {sc-FBvLw}",
   "styles": {
    "height": "36px",
    "color": "rgb(0, 0, 0)"
   },
   "box": {
    "width": 225.5,
    "height": 36
   }
  },
  "menu.label": {
   "html": "div",
   "styles": {}
  }
 }`, `"tokens": {
  "--tb-b": "1px",
  "--tb-a": "solid"
 }`, 1)

func TestSignedInJSONRoundTrip(t *testing.T) {
	cases := []struct {
		name   string
		record string
	}{
		{name: "probes", record: sampleSignedInProbesRecord},
		{name: "tokens", record: sampleSignedInTokensRecord},
	}
	for _, entry := range cases {
		t.Run(entry.name, func(t *testing.T) {
			page := signedInPage(t, "hover-menu", entry.record)
			got := string(ojson.Marshal(SignedInJSON(page)))
			if got != entry.record {
				t.Errorf("SignedInJSON() =\n%s\nwant:\n%s", got, entry.record)
			}
		})
	}
}

// signedInPage is the record a signed-in site's page handed back, read
func signedInPage(t *testing.T, name, record string) reference.SignedInPage {
	t.Helper()
	page, err := SignedInFromJSON(name, parseRecord(t, record))
	if err != nil {
		t.Fatalf("SignedInFromJSON(%s) = %v, want no error", name, err)
	}
	return page
}

// a record is refused, naming the page, the probe, the key and the value's type, where a key is
// unknown, a value of another type or length, or probes and tokens are not one of them
func TestSignedInFromJSONRefusesAMalformedRecordNamingWhereItIs(t *testing.T) {
	cases := []struct {
		name   string
		record string
		want   string
	}{
		{
			name:   "an unknown key",
			record: strings.Replace(sampleSignedInProbesRecord, `"html": "div"`, `"html": "div", "seen": 1`, 1),
			want:   `hover-menu, menu.label: unknown key "seen"`,
		},
		{
			name:   "a style value that is no string",
			record: strings.Replace(sampleSignedInProbesRecord, `"height": "36px"`, `"height": 36`, 1),
			want:   `hover-menu, menu.item: ojson.Number, not a string`,
		},
		{
			name:   "a probe that is null",
			record: strings.Replace(sampleSignedInProbesRecord, `"menu.label": {`+"\n   \"html\": \"div\",\n   \"styles\": {}\n  }", `"menu.label": null`, 1),
			want:   `hover-menu, menu.label: ojson.Null, not an object`,
		},
		{
			name: "a box without its width",
			record: strings.Replace(sampleSignedInProbesRecord, `"width": 225.5,
`, ``, 1),
			want: `hover-menu, menu.item: no "width"`,
		},
		{
			name:   "a box whose width is no number",
			record: strings.Replace(sampleSignedInProbesRecord, `"width": 225.5`, `"width": "225.5"`, 1),
			want:   `hover-menu, menu.item: ojson.String, not a number`,
		},
		{
			name:   "a window of four values",
			record: strings.Replace(sampleSignedInProbesRecord, "  2\n ],", "  2,\n  3\n ],", 1),
			want:   `hover-menu: a window of 4 values`,
		},
		{
			name:   "probes and tokens both",
			record: strings.Replace(sampleSignedInProbesRecord, `"probes": {`, `"tokens": {}, "probes": {`, 1),
			want:   `hover-menu: probes or tokens, one of them`,
		},
		{
			name: "neither probes nor tokens",
			record: strings.Replace(sampleSignedInTokensRecord, `"tokens": {
  "--tb-b": "1px",
  "--tb-a": "solid"
 },`, ``, 1),
			want: `hover-menu: probes or tokens, one of them`,
		},
		{
			name:   "a digest of 31 bytes",
			record: strings.Replace(sampleSignedInProbesRecord, "  30,\n  255\n ]\n}", "  255\n ]\n}", 1),
			want:   `hover-menu: a digest of 31 bytes`,
		},
		{
			name: "a digest of 33 bytes",
			record: strings.Replace(sampleSignedInProbesRecord, `"probesDigest": [
  0,`, `"probesDigest": [
  0,
  0,`, 1),
			want: `hover-menu: a digest of 33 bytes`,
		},
		{
			name:   "a digest's negative byte",
			record: strings.Replace(sampleSignedInProbesRecord, "  0,\n  1,", "  -1,\n  1,", 1),
			want:   `hover-menu: a digest's byte -1`,
		},
		{
			name:   "a digest's byte above 255",
			record: strings.Replace(sampleSignedInProbesRecord, "  255\n ]\n}", "  256\n ]\n}", 1),
			want:   `hover-menu: a digest's byte 256`,
		},
	}
	for _, entry := range cases {
		t.Run(entry.name, func(t *testing.T) {
			_, err := SignedInFromJSON("hover-menu", parseRecord(t, entry.record))
			if err == nil || err.Error() != entry.want {
				t.Errorf("SignedInFromJSON(hover-menu) = %v, want the error %q", err, entry.want)
			}
		})
	}
}

const ascHeader = "// Code generated by go run ./reference/asc; DO NOT EDIT.\n\npackage results\n\nimport \"github.com/at-least/ciderui/internal/reference\"\n\n"

const (
	digestGo       = "[32]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 255}"
	readerDigestGo = "[32]byte{0, 7, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 255}"
	sha256Go       = "[32]byte{0, 1, 8, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 255}"
)

// the Go of sampleSignedInProbesRecord
const hoverMenuGo = ascHeader + "var HoverMenu = reference.SignedInPage{\n" + `	Name:    "hover-menu",
	Path:    "/apps/<app>/analytics/overview",
	Browser: "Chrome/154.0.0.0",
	Date:    "2026-10-24T03:29:35.360Z",
	Window:  reference.Window{Width: 1920, Height: 898, PixelRatio: 2},
	Probes: []reference.SignedInProbe{
		{
			Name: "menu.item",
			HTML: "a {sc-FBvLw}",
			Styles: []reference.Style{
				{Name: "height", Text: "36px"},
				{Name: "color", Text: "rgb(0, 0, 0)"},
			},
			Box: &reference.Box{Width: 225.5, Height: 36},
		},
		{
			Name:   "menu.label",
			HTML:   "div",
			Styles: []reference.Style{},
		},
	},
	ProbesDigest: ` + digestGo + `,
	ReaderDigest: ` + readerDigestGo + `,
	SHA256:       ` + sha256Go + `,
}
`

// the Go of sampleSignedInTokensRecord
const tokensGo = ascHeader + "var Tokens = reference.SignedInPage{\n" + `	Name:    "tokens",
	Path:    "/apps/<app>/analytics/overview",
	Browser: "Chrome/154.0.0.0",
	Date:    "2026-10-24T03:29:35.360Z",
	Window:  reference.Window{Width: 1920, Height: 898, PixelRatio: 2},
	Tokens: []reference.Token{
		{Name: "--tb-b", Value: "1px"},
		{Name: "--tb-a", Value: "solid"},
	},
	ProbesDigest: ` + digestGo + `,
	ReaderDigest: ` + readerDigestGo + `,
	SHA256:       ` + sha256Go + `,
}
`

const ascRegistry = ascHeader + "// Pages is every record by its name.\nvar Pages = map[string]reference.SignedInPage{\n\t\"hover-menu\": HoverMenu,\n\t\"tokens\":     Tokens,\n}\n"

// WriteSignedIn writes each page's Go, formatted, under its Go name with the header of its site,
// and pages.go holding every record the directory holds
func TestWriteSignedInWritesThePagesGoAndTheRegistry(t *testing.T) {
	dir := t.TempDir()
	for name, record := range map[string]string{"hover-menu": sampleSignedInProbesRecord, "tokens": sampleSignedInTokensRecord} {
		if err := WriteSignedIn(dir, "asc", signedInPage(t, name, record)); err != nil {
			t.Fatalf("WriteSignedIn(%s) = %v, want no error", name, err)
		}
	}
	for file, want := range map[string]string{"hover-menu.go": hoverMenuGo, "tokens.go": tokensGo, "pages.go": ascRegistry} {
		if got := fileIn(t, dir, file); got != want {
			t.Errorf("%s is\n%s\nwant\n%s", file, got, want)
		}
	}
}
