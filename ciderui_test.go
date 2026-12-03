package ciderui_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui"
)

func TestWriteCSSWritesUtilitiesAndTheme(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "nested", "css")
	if err := ciderui.WriteCSS(dir); err != nil {
		t.Fatalf("WriteCSS(%q) returned unexpected error: %v", dir, err)
	}

	utilities, err := os.ReadFile(filepath.Join(dir, "utilities.css"))
	if err != nil {
		t.Fatalf("reading written utilities.css: %v", err)
	}
	if !strings.Contains(string(utilities), "theme.css") {
		t.Errorf("written utilities.css does not import theme.css: got %q", string(utilities))
	}

	theme, err := os.ReadFile(filepath.Join(dir, "theme.css"))
	if err != nil {
		t.Fatalf("reading written theme.css: %v", err)
	}
	if len(theme) == 0 {
		t.Errorf("written theme.css is empty")
	}

	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatalf("creating blocking file: %v", err)
	}
	if err := ciderui.WriteCSS(blocker); err == nil {
		t.Errorf("WriteCSS(%q) = nil, want error when target path is a regular file", blocker)
	}
}

func TestStylesheetURLs(t *testing.T) {
	t.Parallel()

	siteURL := ciderui.SiteStylesheet()
	consoleURL := ciderui.ConsoleStylesheet()

	sitePattern := regexp.MustCompile(`^` + regexp.QuoteMeta(ciderui.AssetsPath) + `site\.[0-9a-f]{12}\.css$`)
	if !sitePattern.MatchString(siteURL) {
		t.Errorf("SiteStylesheet() = %q, want match %s", siteURL, sitePattern)
	}
	consolePattern := regexp.MustCompile(`^` + regexp.QuoteMeta(ciderui.AssetsPath) + `console\.[0-9a-f]{12}\.css$`)
	if !consolePattern.MatchString(consoleURL) {
		t.Errorf("ConsoleStylesheet() = %q, want match %s", consoleURL, consolePattern)
	}
	if siteURL == consoleURL {
		t.Errorf("SiteStylesheet() and ConsoleStylesheet() both returned %q, want distinct URLs", siteURL)
	}
}

func TestAssetsServesStylesheets(t *testing.T) {
	t.Parallel()

	handler := ciderui.Assets()
	for _, sheet := range []struct {
		name string
		url  string
	}{
		{name: "site", url: ciderui.SiteStylesheet()},
		{name: "console", url: ciderui.ConsoleStylesheet()},
	} {
		t.Run(sheet.name, func(t *testing.T) {
			t.Parallel()

			plainRec := httptest.NewRecorder()
			plainReq := httptest.NewRequest(http.MethodGet, sheet.url, nil)
			handler.ServeHTTP(plainRec, plainReq)

			if plainRec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want %d", sheet.url, plainRec.Code, http.StatusOK)
			}
			if got, want := plainRec.Header().Get("Content-Type"), "text/css; charset=utf-8"; got != want {
				t.Errorf("GET %s Content-Type = %q, want %q", sheet.url, got, want)
			}
			if got, want := plainRec.Header().Get("Cache-Control"), "public, max-age=31536000, immutable"; got != want {
				t.Errorf("GET %s Cache-Control = %q, want %q", sheet.url, got, want)
			}
			if got, want := plainRec.Header().Get("Vary"), "Accept-Encoding"; got != want {
				t.Errorf("GET %s Vary = %q, want %q", sheet.url, got, want)
			}
			if got := plainRec.Header().Get("Content-Encoding"); got != "" {
				t.Errorf("GET %s without gzip Content-Encoding = %q, want empty", sheet.url, got)
			}
			plainBody := plainRec.Body.Bytes()
			if len(plainBody) == 0 {
				t.Fatalf("GET %s body is empty", sheet.url)
			}

			gzipRec := httptest.NewRecorder()
			gzipReq := httptest.NewRequest(http.MethodGet, sheet.url, nil)
			gzipReq.Header.Set("Accept-Encoding", "br, gzip")
			handler.ServeHTTP(gzipRec, gzipReq)

			if gzipRec.Code != http.StatusOK {
				t.Fatalf("GET %s (gzip) status = %d, want %d", sheet.url, gzipRec.Code, http.StatusOK)
			}
			if got, want := gzipRec.Header().Get("Content-Encoding"), "gzip"; got != want {
				t.Errorf("GET %s (gzip) Content-Encoding = %q, want %q", sheet.url, got, want)
			}
			reader, err := gzip.NewReader(bytes.NewReader(gzipRec.Body.Bytes()))
			if err != nil {
				t.Fatalf("GET %s (gzip) body is not valid gzip: %v", sheet.url, err)
			}
			decoded, err := io.ReadAll(reader)
			if err != nil {
				t.Fatalf("reading gunzipped %s body: %v", sheet.url, err)
			}
			if err := reader.Close(); err != nil {
				t.Fatalf("closing gzip reader for %s: %v", sheet.url, err)
			}
			if !bytes.Equal(decoded, plainBody) {
				t.Errorf("GET %s (gzip) decoded body differs from plain body (%d bytes vs %d bytes)", sheet.url, len(decoded), len(plainBody))
			}
		})
	}
}

func TestAssetsServesFontsAndRejectsInvalidPaths(t *testing.T) {
	t.Parallel()

	handler := ciderui.Assets()

	fontPath := ciderui.AssetsPath + "fonts/inter-roman-latin.woff2"
	fontRec := httptest.NewRecorder()
	handler.ServeHTTP(fontRec, httptest.NewRequest(http.MethodGet, fontPath, nil))

	if fontRec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want %d", fontPath, fontRec.Code, http.StatusOK)
	}
	if got, want := fontRec.Header().Get("Cache-Control"), "public, max-age=86400"; got != want {
		t.Errorf("GET %s Cache-Control = %q, want %q", fontPath, got, want)
	}
	if fontRec.Body.Len() == 0 {
		t.Errorf("GET %s body is empty", fontPath)
	}

	for _, badPath := range []string{
		ciderui.AssetsPath + "unknown.css",
		ciderui.AssetsPath + "fonts/missing.woff2",
		ciderui.AssetsPath + "fonts/sub/inter-roman-latin.woff2",
		ciderui.AssetsPath + "fonts/../theme.css",
		"/other/path",
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, badPath, nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want %d", badPath, rec.Code, http.StatusNotFound)
		}
	}
}

func TestCheckMarkup(t *testing.T) {
	t.Parallel()

	cleanSitePage := `<!DOCTYPE html><html><head><link rel="stylesheet" href="` + ciderui.SiteStylesheet() + `"></head>` +
		`<body><button class="cui-btn">Save</button></body></html>`
	if got := ciderui.CheckMarkup(cleanSitePage); got != nil {
		t.Errorf("CheckMarkup(clean site page) = %q, want nil", got)
	}

	crossSetSitePage := `<!DOCTYPE html><html><head><link rel="stylesheet" href="` + ciderui.SiteStylesheet() + `"></head>` +
		`<body><div class="cui-console-badge">x</div></body></html>`
	wantCrossSet := []string{
		`class "cui-console-badge" on <div class="cui-console-badge">: a console class; this page links the site stylesheet`,
	}
	if got := ciderui.CheckMarkup(crossSetSitePage); !slices.Equal(got, wantCrossSet) {
		t.Errorf("CheckMarkup(site page with console class) = %q, want %q", got, wantCrossSet)
	}

	typoFragment := `<button class="cui-bnt">Save</button>`
	wantTypo := []string{
		`class "cui-bnt" on <button class="cui-bnt">: ciderui has no such class; did you mean cui-btn`,
	}
	if got := ciderui.CheckMarkup(typoFragment); !slices.Equal(got, wantTypo) {
		t.Errorf("CheckMarkup(typo fragment) = %q, want %q", got, wantTypo)
	}
}
