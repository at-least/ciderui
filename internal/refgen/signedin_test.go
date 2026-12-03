package refgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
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
 "readerDigest": ` + sampleDigest + `,
 "sha256": ` + sampleDigest + `
}`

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
			parsed, err := ojson.Parse([]byte(entry.record))
			if err != nil {
				t.Fatalf("parse signed-in record: %v", err)
			}
			page, err := SignedInFromJSON("hover-menu", parsed)
			if err != nil {
				t.Fatalf("SignedInFromJSON failed: %v", err)
			}
			got := string(ojson.Marshal(SignedInJSON(page)))
			if got != entry.record {
				t.Errorf("SignedInJSON() =\n%s\nwant:\n%s", got, entry.record)
			}
		})
	}
}

func TestSignedInFromJSONRejectsMalformedRecord(t *testing.T) {
	cases := []struct {
		name string
		from string
		to   string
		want string
	}{
		{
			name: "unknown key",
			from: `"html": "div"`,
			to:   `"html": "div", "seen": 1`,
			want: `unknown key "seen"`,
		},
		{
			name: "non-string style value",
			from: `"height": "36px"`,
			to:   `"height": 36`,
			want: `not a string`,
		},
		{
			name: "both probes and tokens",
			from: `"probes": {`,
			to:   `"tokens": {}, "probes": {`,
			want: `probes or tokens`,
		},
		{
			name: "neither probes nor tokens",
			from: `"tokens": {
  "--tb-b": "1px",
  "--tb-a": "solid"
 },`,
			to:   ``,
			want: `probes or tokens`,
		},
		{
			name: "null probe value",
			from: `"menu.label": {
   "html": "div",
   "styles": {}
  }`,
			to:   `"menu.label": null`,
			want: `not an object`,
		},
		{
			name: "digest too short",
			from: "  30,\n  255\n ]\n}",
			to:   "  255\n ]\n}",
			want: `digest of 31 bytes`,
		},
		{
			name: "digest negative byte",
			from: "  0,\n  1,",
			to:   "  -1,\n  1,",
			want: `byte -1`,
		},
		{
			name: "digest byte above 255",
			from: "  255\n ]\n}",
			to:   "  256\n ]\n}",
			want: `byte 256`,
		},
		{
			name: "window wrong length",
			from: "  2\n ],",
			to:   "  2,\n  3\n ],",
			want: `window of 4 values`,
		},
	}

	for _, entry := range cases {
		t.Run(entry.name, func(t *testing.T) {
			base := sampleSignedInProbesRecord
			if entry.name == "neither probes nor tokens" {
				base = sampleSignedInTokensRecord
			}
			parsed, err := ojson.Parse([]byte(strings.Replace(base, entry.from, entry.to, 1)))
			if err != nil {
				t.Fatalf("parse malformed signed-in record: %v", err)
			}
			if _, err := SignedInFromJSON("hover-menu", parsed); err == nil || !strings.Contains(err.Error(), entry.want) {
				t.Errorf("SignedInFromJSON(%s) = %v, want error containing %q", entry.name, err, entry.want)
			}
		})
	}
}

func TestWriteSignedInWritesPageAndRegistry(t *testing.T) {
	dir := t.TempDir()
	probesParsed, err := ojson.Parse([]byte(sampleSignedInProbesRecord))
	if err != nil {
		t.Fatalf("parse probes record: %v", err)
	}
	probesPage, err := SignedInFromJSON("hover-menu", probesParsed)
	if err != nil {
		t.Fatalf("SignedInFromJSON(probes): %v", err)
	}
	if err = WriteSignedIn(dir, "asc", probesPage); err != nil {
		t.Fatalf("WriteSignedIn(hover-menu) failed: %v", err)
	}

	tokensParsed, err := ojson.Parse([]byte(sampleSignedInTokensRecord))
	if err != nil {
		t.Fatalf("parse tokens record: %v", err)
	}
	tokensPage, err := SignedInFromJSON("tokens", tokensParsed)
	if err != nil {
		t.Fatalf("SignedInFromJSON(tokens): %v", err)
	}
	if err = WriteSignedIn(dir, "asc", tokensPage); err != nil {
		t.Fatalf("WriteSignedIn(tokens) failed: %v", err)
	}

	pageBytes, err := os.ReadFile(filepath.Join(dir, "hover-menu.go"))
	if err != nil {
		t.Fatalf("read hover-menu.go: %v", err)
	}
	if !strings.Contains(string(pageBytes), "var HoverMenu = reference.SignedInPage{") {
		t.Errorf("hover-menu.go missing HoverMenu declaration:\n%s", pageBytes)
	}

	registryBytes, err := os.ReadFile(filepath.Join(dir, "pages.go"))
	if err != nil {
		t.Fatalf("read pages.go: %v", err)
	}
	registry := string(registryBytes)
	if !strings.Contains(registry, `"hover-menu": HoverMenu,`) || !strings.Contains(registry, `"tokens":     Tokens,`) {
		t.Errorf("pages.go missing written signed-in entries:\n%s", registry)
	}
}
