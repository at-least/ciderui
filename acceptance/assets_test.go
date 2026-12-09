package acceptance

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/at-least/ciderui"
)

func get(target, encoding string) *http.Response {
	request := httptest.NewRequest(http.MethodGet, target, nil)
	request.Header.Set("Accept-Encoding", encoding)
	recorder := httptest.NewRecorder()
	ciderui.Assets().ServeHTTP(recorder, request)
	return recorder.Result()
}

type set struct{ name, url, rule string }

func sets() []set {
	return []set{
		{"site", string(ciderui.SiteStylesheet()), ".cui-btn"},
		{"console", string(ciderui.ConsoleStylesheet()), ".cui-console-btn"},
	}
}

func TestAStylesheetsURLIsItsContentsHash(t *testing.T) {
	for _, sheet := range sets() {
		if !regexp.MustCompile(`^/ciderui/` + sheet.name + `\.[0-9a-f]{12}\.css$`).MatchString(sheet.url) {
			t.Errorf("the %s stylesheet's URL is %s, not /ciderui/%s.<12 hex>.css", sheet.name, sheet.url, sheet.name)
		}
		response := get(sheet.url, "")
		text, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != http.StatusOK || !bytes.Contains(text, []byte(sheet.rule)) {
			t.Fatalf("%s served %d with no %s", sheet.url, response.StatusCode, sheet.rule)
		}
		sum := sha256.Sum256(text)
		if !strings.HasSuffix(sheet.url, "."+hex.EncodeToString(sum[:6])+".css") {
			t.Errorf("%s is not the URL of the body it served (sha256 %s)", sheet.url, hex.EncodeToString(sum[:6]))
		}
	}
}

func TestAStylesheetIsCachedForeverAsCSS(t *testing.T) {
	for _, sheet := range sets() {
		header := get(sheet.url, "").Header
		for _, tc := range []struct{ name, want string }{
			{"Content-Type", "text/css; charset=utf-8"},
			{"Cache-Control", "public, max-age=31536000, immutable"},
			{"Vary", "Accept-Encoding"},
		} {
			if got := header.Get(tc.name); got != tc.want {
				t.Errorf("%s: %s is %q, want %q", sheet.url, tc.name, got, tc.want)
			}
		}
	}
}

func TestAStylesheetIsGzippedForABrowserThatAccepts(t *testing.T) {
	for _, sheet := range sets() {
		plain := get(sheet.url, "")
		if got := plain.Header.Get("Content-Encoding"); got != "" {
			t.Errorf("%s with no Accept-Encoding came as %s", sheet.url, got)
		}
		text, err := io.ReadAll(plain.Body)
		if err != nil {
			t.Fatal(err)
		}
		if got := get(sheet.url, "br").Header.Get("Content-Encoding"); got != "" {
			t.Errorf("%s for a browser that accepts br alone came as %s", sheet.url, got)
		}
		zipped := get(sheet.url, "br, gzip")
		if got := zipped.Header.Get("Content-Encoding"); got != "gzip" {
			t.Fatalf("%s for a browser that accepts gzip came as %q", sheet.url, got)
		}
		reader, err := gzip.NewReader(zipped.Body)
		if err != nil {
			t.Fatal(err)
		}
		unzipped, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("%s: the gzip body does not unzip: %v", sheet.url, err)
		}
		if !bytes.Equal(unzipped, text) {
			t.Errorf("%s: the gzip body unzips to another stylesheet", sheet.url)
		}
	}
}

func TestAssetsServesEveryFontAStylesheetNames(t *testing.T) {
	fontPattern := regexp.MustCompile(`url\("?(fonts/[^")]+)"?\)`)
	for _, sheet := range sets() {
		cssBody, err := io.ReadAll(get(sheet.url, "").Body)
		if err != nil {
			t.Fatal(err)
		}
		fonts := fontPattern.FindAllSubmatch(cssBody, -1)
		if len(fonts) == 0 {
			t.Fatalf("%s names no font", sheet.url)
		}
		for _, font := range fonts {
			response := get(ciderui.AssetsPath+string(font[1]), "")
			fontBody, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "font/woff2" || len(fontBody) == 0 {
				t.Errorf("%s: served %d as %q", font[1], response.StatusCode, response.Header.Get("Content-Type"))
			}
			if got := response.Header.Get("Cache-Control"); got != "public, max-age=86400" {
				t.Errorf("%s: Cache-Control is %q, want a day", font[1], got)
			}
		}
	}
}

func TestAssetsFindsNothingElse(t *testing.T) {
	for _, target := range []string{"/ciderui/", "/ciderui/site.css", "/ciderui/fonts/none.woff2", "/ciderui/fonts/../index.css", "/ciderui/index.css"} {
		response := get(target, "")
		got, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != http.StatusNotFound || string(got) != "404 page not found\n" {
			t.Errorf("%s served %d %q, want a 404 and nothing else", target, response.StatusCode, got)
		}
	}
}

func TestWriteCSSWritesUtilitiesAndWhatItImports(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "target", "ciderui")
	if err := ciderui.WriteCSS(dir); err != nil {
		t.Fatalf("WriteCSS into a dir not made yet: %v", err)
	}
	utilities, err := os.ReadFile(filepath.Join("..", "utilities.css"))
	if err != nil {
		t.Fatal(err)
	}
	files := []string{"utilities.css"}
	for _, match := range regexp.MustCompile(`@import "\./([^"]+)"`).FindAllStringSubmatch(string(utilities), -1) {
		files = append(files, match[1])
	}
	if len(files) < 2 {
		t.Fatalf("utilities.css imports %v", files[1:])
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(files) {
		t.Errorf("WriteCSS wrote %d files, want utilities.css and what it imports, %v", len(entries), files)
	}
	for _, file := range files {
		written, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatalf("WriteCSS wrote no %s: %v", file, err)
		}
		kit, err := os.ReadFile(filepath.Join("..", file))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(written, kit) {
			t.Errorf("the %s WriteCSS wrote differs from the kit's", file)
		}
	}
}

func TestWriteCSSErrorsNameTheDir(t *testing.T) {
	blocked := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(blocked, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(blocked, "under")
	err := ciderui.WriteCSS(dir)
	if err == nil || !strings.HasPrefix(err.Error(), "write "+dir+": ") {
		t.Errorf("WriteCSS under a file gave %v, want an error that begins \"write %s: \"", err, dir)
	}
	var cause *fs.PathError
	if !errors.As(err, &cause) {
		t.Errorf("WriteCSS under a file gave %v, want it to wrap the file system's error", err)
	}
}

func TestWriteCSSFailsOnAFileItCannotWrite(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "utilities.css"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := ciderui.WriteCSS(dir); err == nil {
		t.Error("WriteCSS over a directory named utilities.css reported no error")
	}
}
