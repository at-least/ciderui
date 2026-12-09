//go:build browser

package zola

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/harness"
)

// the pages link their stylesheets to the test site's base_url:
// served at another origin a page was drawn unstyled, a code line running it
// 645px wide at 320px, so each page's two stylesheets are counted
var baseURL = regexp.MustCompile(`(?m)^base_url = "([^"]+)"`)

func siteOrigin(t *testing.T) string {
	t.Helper()
	repo := harness.Repo(t)
	config, err := os.ReadFile(filepath.Join(repo.Root, "zola/test/site/config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	found := baseURL.FindSubmatch(config)
	if len(found) == 0 {
		t.Fatal("zola/test/site/config.toml has no base_url line")
	}
	return string(found[1]) + "/"
}

type layout struct {
	Sheets int `json:"sheets"`
	Scroll int `json:"scroll"`
	First  int `json:"first"`
	Footer int `json:"footer"`
}

func TestNoPageScrollsSideways(t *testing.T) {
	repo := harness.Repo(t)
	out := buildSite(t, nil)
	origin := siteOrigin(t)
	var paths []string
	for path := range pages(t, out) {
		paths = append(paths, strings.TrimSuffix(filepath.ToSlash(path), "index.html"))
	}
	slices.Sort(paths)
	b := browser.Launch(t, repo, harness.InImage(t))
	for _, width := range []int{320, 390, 834, 1600} {
		page, err := b.OpenSite(origin, out, width, browser.DefaultHeight)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if closeErr := page.Close(); closeErr != nil {
				t.Error(closeErr)
			}
		})
		for _, path := range paths {
			if err := page.Go(origin + path); err != nil {
				t.Fatal(err)
			}
			v, err := page.Evaluate(`() => {
				const left = (el) => el && Math.round(el.getBoundingClientRect().left);
				const read = (sheet) => { try { return sheet.cssRules.length > 0; } catch { return false; } };
				return {
					sheets: [...document.styleSheets].filter(read).length,
					scroll: document.documentElement.scrollWidth,
					first: left(document.querySelector("main > *")),
					footer: left(document.querySelector(".cui-footer-copyright")),
				};
			}`, nil)
			if err != nil {
				t.Fatal(err)
			}
			var got layout
			if err := browser.Decode(v, &got); err != nil {
				t.Fatal(err)
			}
			if got.Sheets != 2 {
				t.Fatalf("/%s at %dpx: %d stylesheets read, want dist/site.css and the theme's", path, width, got.Sheets)
			}
			if got.Scroll > width {
				t.Errorf("/%s at %dpx scrolls %dpx wide", path, width, got.Scroll)
			}
			if got.First != got.Footer {
				t.Errorf("/%s at %dpx: its content starts at %dpx, the footer's text at %dpx", path, width, got.First, got.Footer)
			}
		}
	}
}

func TestTheThemeDrawsItsHeaderItsMeasureAndTheRoomOverItsListAsItsStylesheetSays(t *testing.T) {
	repo := harness.Repo(t)
	out := buildSite(t, nil)
	origin := siteOrigin(t)
	page, err := browser.Launch(t, repo, harness.InImage(t)).OpenSite(origin, out, 1600, browser.DefaultHeight)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := page.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	const secondary = "rgb(110, 110, 115)"
	shown := ""
	for _, tc := range []struct{ path, selector, prop, want string }{
		{"writing/", ".cz-title", "font-size", "48px"},
		{"writing/", ".cz-title", "line-height", "52px"},
		{"writing/", ".cz-description", "color", secondary},
		{"writing/", ".cz-description", "margin-top", "12px"},
		{"writing/", ".cz-date", "color", secondary},
		{"writing/", ".cz-prose", "max-width", "692px"},
		{"news/", ".cz-pages-heading", "margin-top", "52px"},
		{"news/", ".cz-pages-heading + .cui-list", "margin-top", "12px"},
	} {
		if tc.path != shown {
			if err := page.Go(origin + tc.path); err != nil {
				t.Fatal(err)
			}
			shown = tc.path
		}
		got, err := page.Read(tc.selector, []string{tc.prop}, browser.ReadOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if got[tc.prop] != tc.want {
			t.Errorf("/%s: %s draws its %s %s, want %s", tc.path, tc.selector, tc.prop, got[tc.prop], tc.want)
		}
	}
}
