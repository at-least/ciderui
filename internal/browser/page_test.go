//go:build browser

package browser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/records"
)

// inImage is harness.InImage, which this package's tests cannot import: harness imports browser
func inImage(t *testing.T) bool {
	t.Helper()
	in, err := records.InImage(os.Getenv(records.ContainerEnv))
	if err != nil {
		t.Fatal(err)
	}
	return in
}

func TestOpenSitesPageReturnsAFileItsDirectoryLacks(t *testing.T) {
	const origin = "https://check.test/"
	page, err := Launch(t, inImage(t)).OpenSite(origin, t.TempDir(), defaultWidth, DefaultHeight)
	if err != nil {
		t.Fatalf("OpenSite(an empty directory): %v", err)
	}
	want := "browser: site index.html: "
	if err := page.Go(origin); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("Go(%s) of an empty directory = %v, want an error holding %q", origin, err, want)
	}
	if err := page.Close(); err != nil {
		t.Errorf("Close after Go gave the missing index.html = %v, want nil", err)
	}
}

func TestReadFailsForANameItDoesNotKnow(t *testing.T) {
	const origin = "https://check.test/"
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(`<p style="color: rgb(1, 2, 3)">text</p>`), 0o644); err != nil {
		t.Fatal(err)
	}
	page, err := Launch(t, inImage(t)).OpenSite(origin, dir, defaultWidth, DefaultHeight)
	if err != nil {
		t.Fatalf("OpenSite(a page with a paragraph): %v", err)
	}
	if err = page.Go(origin); err != nil {
		t.Fatalf("Go(%s): %v", origin, err)
	}
	for _, name := range []string{"colr", "box-bottom", ""} {
		_, err = page.Read("p", []string{"color", name})
		if err == nil || !strings.Contains(err.Error(), "unknown property "+name) {
			t.Errorf("Read(p, [color, %q]) = %v, want an error holding %q", name, err, "unknown property "+name)
		}
	}
	got, err := page.Read("p", []string{"color", "--not-set", "box-width", "focused"})
	if err != nil || got["color"] != "rgb(1, 2, 3)" || got["--not-set"] != "" || got["focused"] != "false" || !strings.HasSuffix(got["box-width"], "px") {
		t.Errorf("Read(p, [color, --not-set, box-width, focused]) = (%v, %v), want color rgb(1, 2, 3), an empty --not-set, focused false and a box-width in px", got, err)
	}
	if closeErr := page.Close(); closeErr != nil {
		t.Errorf("Close of the page = %v, want nil", closeErr)
	}
}
