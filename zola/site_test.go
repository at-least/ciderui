// Package zola holds the Zola theme beside it to the kit: its components write the
// parts' examples, every page of its test site passes ciderui.CheckMarkup, and, in
// the test image, no page scrolls sideways.
package zola

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/at-least/ciderui"
	harness "github.com/at-least/ciderui/internal/harness"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/pinned"
)

// the checkout reaches the site's copy as a site's submodule of ciderui
// does, at themes/ciderui (theme = "ciderui/zola"), so the theme's static/ links
// (dist/site.css, fonts/) resolve as they do on a site
func tryBuildSite(t *testing.T, extra map[string]string) (publicDir, buildLog string, err error) {
	t.Helper()
	root := t.TempDir()
	if err = os.CopyFS(root, os.DirFS(filepath.Join(kit.Root, "zola/test/site"))); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(filepath.Join(root, "themes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(kit.Root, filepath.Join(root, "themes/ciderui")); err != nil {
		t.Fatal(err)
	}
	for path, content := range extra {
		if err = os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(root, path), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	publicDir = filepath.Join(root, "public")
	msg, err := pinned.Tools.RunZola("--root", root, "build", "--output-dir", publicDir)
	return publicDir, string(msg), err
}

func buildSite(t *testing.T, extra map[string]string) string {
	t.Helper()
	out, msg, err := tryBuildSite(t, extra)
	if err != nil {
		t.Fatalf("zola build: %v\n%s", err, msg)
	}
	return out
}

var redirect = regexp.MustCompile(`(?i)<meta http-equiv="refresh"`)

// Zola writes a redirect page for each alias, no page of the site
func pages(t *testing.T, out string) map[string]string {
	t.Helper()
	found := map[string]string{}
	err := filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".html" {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !redirect.Match(b) {
			rel, err := filepath.Rel(out, path)
			if err != nil {
				return err
			}
			found[rel] = string(b)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

var (
	title       = regexp.MustCompile(`<title>[^<]+</title>`)
	description = regexp.MustCompile(`<meta name="description" content="[^"]+">`)
	stylesheets = regexp.MustCompile(`<link rel="stylesheet" href="[^"]*/ciderui\.css\?h=[0-9a-f]+">\n<link rel="stylesheet" href="[^"]*/ciderui-zola\.css\?h=[0-9a-f]+">`)
	listing     = regexp.MustCompile(`(?s)<pre.*?</pre>|<code.*?</code>`)
	tag         = regexp.MustCompile(`<[^>]+>`)
	tera        = regexp.MustCompile(`\{\{|\{%|\{#|%\}|#\}`)
	markdown    = regexp.MustCompile(`\[\^[^\]]*\]|\]\([^)]*\)|\*\*[^*]+\*\*`)
	htmlTag     = regexp.MustCompile(`<html[^>]*>`)
)

// the test site holds every template (index, section with a heading,
// page, 404) and the footer's directory: fewer pages built means one of them went
const sitePages = 12

func TestEveryPageOfTheTestSiteIsWhole(t *testing.T) {
	found := pages(t, buildSite(t, nil))
	if len(found) != sitePages {
		t.Errorf("%d pages built, want %d", len(found), sitePages)
	}
	if strings.Contains(found["index.html"], "cz-header") {
		t.Error("index.html: writes a header when its title is empty")
	}
	for path, html := range found {
		body := html[strings.Index(html, "<body"):]
		text := tag.ReplaceAllString(listing.ReplaceAllString(body, ""), " ")
		for _, want := range []struct {
			ok   bool
			what string
		}{
			{title.MatchString(html), "a title"},
			{description.MatchString(html), "a description"},
			{stylesheets.MatchString(html), "dist/site.css, then the theme's stylesheet"},
			{htmlTag.MatchString(html) && !strings.Contains(htmlTag.FindString(html), "class"), "a light page: an <html> with nothing set on it"},
			{strings.Contains(html, `<html lang="en">`), "the site's language on <html>"},
			{strings.Contains(html, `<meta name="viewport" content="width=device-width, initial-scale=1">`), "a viewport of the device's width"},
			{!tera.MatchString(text), "no Tera showing"},
			{!markdown.MatchString(text), "no markdown showing"},
		} {
			if !want.ok {
				t.Errorf("%s: wants %s", path, want.what)
			}
		}
		for _, problem := range ciderui.CheckMarkup(html) {
			t.Errorf("%s: %s", path, problem)
		}
	}
}

func TestAPagesTitleIsItsOwnThenTheSitesAndTheHomePagesTheSitesAlone(t *testing.T) {
	found := pages(t, buildSite(t, nil))
	for path, want := range map[string]string{
		"index.html":               "<title>Cider</title>",
		"news/index.html":          "<title>News - Cider</title>",
		"writing/index.html":       "<title>Writing - Cider</title>",
		"products/book/index.html": "<title>Cider Book 13 - Cider</title>",
		"404.html":                 "<title>The page you’re looking for can’t be found. - Cider</title>",
	} {
		if got := title.FindString(found[path]); got != want {
			t.Errorf("%s: its title is %q, want %q", path, got, want)
		}
	}
}

func TestThe404LinksHomeInTheKitsLink(t *testing.T) {
	found := pages(t, buildSite(t, nil))
	const want = `<p><a class="cui-link" href="https://check.test">`
	if !strings.Contains(found["404.html"], want) {
		t.Errorf("404.html has no %s:\n%s", want, found["404.html"])
	}
}

func TestReadmesSetupIsTheTestSites(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join(kit.Root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	config, err := os.ReadFile(filepath.Join(kit.Root, "zola/test/site/config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"git submodule add https://github.com/at-least/ciderui themes/ciderui\n", "theme = \"ciderui/zola\"\n"} {
		if !strings.Contains(string(readme), line) {
			t.Errorf("README.md has no line %q", line)
		}
	}
	if !strings.Contains(string(config), "theme = \"ciderui/zola\"\n") {
		t.Errorf("zola/test/site/config.toml names another theme than README.md")
	}
}

func TestTheStylesheetsServedAreTheKitsAndTheThemes(t *testing.T) {
	out := buildSite(t, nil)
	for served, source := range map[string]string{
		"ciderui.css":                   "dist/site.css",
		"ciderui-zola.css":              "zola/static/ciderui-zola.css",
		"fonts/inter-roman-latin.woff2": "fonts/inter-roman-latin.woff2",
	} {
		got, err := os.ReadFile(filepath.Join(out, served))
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join(kit.Root, source))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			t.Errorf("the site's %s is not %s", served, source)
		}
	}
}

func TestHeadFeedsAndEmptyDescription(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(kit.Root, "zola/test/site/config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	config := strings.Replace(
		string(raw),
		"description = \"The pages ciderui-zola's checks build.\"\n",
		"description = \"\"\ngenerate_feeds = true\nfeed_filenames = [\"atom.xml\", \"rss.xml\"]\n",
		1,
	)
	if config == string(raw) {
		t.Fatal("zola/test/site/config.toml has no description line to replace")
	}
	const (
		canonical = `<link rel="canonical" href="https://check.test/custom/">`
		atom      = `<link rel="alternate" type="application/atom+xml" title="Cider" href="https://check.test/atom.xml">`
		rss       = `<link rel="alternate" type="application/rss+xml" title="Cider" href="https://check.test/rss.xml">`
	)
	found := pages(t, buildSite(t, map[string]string{
		"config.toml":         config,
		"templates/head.html": "{% extends \"page.html\" %}\n{% block head %}" + canonical + "{% endblock head %}\n",
		"content/custom.md":   "+++\ntitle = \"Custom\"\ndescription = \"\"\ntemplate = \"head.html\"\n+++\n\nCustom body.\n",
		"content/bare.md":     "+++\ntitle = \"Bare\"\ndescription = \"\"\n+++\n",
	}))
	custom, ok := found["custom/index.html"]
	if !ok {
		t.Fatal("custom/index.html was not built")
	}
	if strings.Contains(found["bare/index.html"], "cz-prose") {
		t.Error("bare/index.html: writes cz-prose when its content is empty")
	}
	sheetsLoc := stylesheets.FindStringIndex(custom)
	if len(sheetsLoc) == 0 {
		t.Fatal("custom/index.html lacks the theme's stylesheets")
	}
	headEnd := strings.Index(custom, "</head>")
	atomAt := strings.Index(custom, atom)
	rssAt := strings.Index(custom, rss)
	canonicalAt := strings.Index(custom, canonical)
	if atomAt <= sheetsLoc[1] || atomAt >= headEnd {
		t.Errorf("atom feed link at %d, want after stylesheets (%d) and before </head> (%d)", atomAt, sheetsLoc[1], headEnd)
	}
	if rssAt <= atomAt || rssAt >= headEnd {
		t.Errorf("rss feed link at %d, want after atom (%d) and before </head> (%d)", rssAt, atomAt, headEnd)
	}
	if canonicalAt <= rssAt || canonicalAt >= headEnd {
		t.Errorf("{%% block head %%} at %d, want after feeds (%d) and before </head> (%d)", canonicalAt, rssAt, headEnd)
	}
	for _, empty := range []string{"custom/index.html", "bare/index.html", "products/index.html", "404.html"} {
		html, ok := found[empty]
		if !ok {
			t.Fatalf("%s was not built", empty)
		}
		if strings.Contains(html, `<meta name="description"`) {
			t.Errorf("%s: writes a description meta tag when description is empty", empty)
		}
	}
	if !description.MatchString(found["index.html"]) {
		t.Error("index.html: lost its own description when config.description is empty")
	}
	for path, html := range found {
		if !strings.Contains(html, atom) || !strings.Contains(html, rss) {
			t.Errorf("%s: lacks atom or rss feed link", path)
		}
		for _, problem := range ciderui.CheckMarkup(html) {
			t.Errorf("%s: %s", path, problem)
		}
	}
}

// the site's description, not its section's: a page's template is not given its section
func TestAPageWithNoDescriptionTakesTheSites(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(kit.Root, "zola/test/site/content/writing.md"))
	if err != nil {
		t.Fatal(err)
	}
	const own = `description = "Every element the markdown writes, in the theme's look."`
	if !strings.Contains(string(raw), own) {
		t.Fatalf("zola/test/site/content/writing.md has no line %s", own)
	}
	found := pages(t, buildSite(t, map[string]string{
		"content/writing.md": strings.Replace(string(raw), own, `description = ""`, 1),
	}))
	got := description.FindString(found["writing/index.html"])
	const want = `<meta name="description" content="The pages ciderui-zola&#39;s checks build.">`
	if got != want {
		t.Errorf("writing/index.html: %s, want the site's description %s", got, want)
	}
}

func TestComponentsThrowExactWordKeyAndIndex(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(kit.Root, "zola/test/site/config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	base := string(raw)
	replaceConfig := func(old, replacement string) map[string]string {
		updated := strings.Replace(base, old, replacement, 1)
		if updated == base {
			t.Fatalf("zola/test/site/config.toml has no %q", old)
		}
		return map[string]string{"config.toml": updated}
	}
	appendWords := func(lines string) map[string]string {
		return map[string]string{"config.toml": base + "\n[extra.words]\n" + lines + "\n"}
	}
	templateCase := func(tera string) map[string]string {
		return map[string]string{
			"content/broken/_index.md": "+++\ntitle = \"Broken\"\ntemplate = \"broken.html\"\n+++\n",
			"templates/broken.html":    tera + "\n",
		}
	}
	for _, row := range []struct {
		extra map[string]string
		want  string
	}{
		{replaceConfig(`title = "Cider"`, `title = ""`), "ciderui-zola: the page's title needs the site's title (title in config.toml)"},
		{appendWords(`nav = ""`), "ciderui-zola: the global nav needs [extra.words] nav"},
		{appendWords(`skip = ""`), "ciderui-zola: the global nav needs [extra.words] skip"},
		{appendWords(`menu = ""`), "ciderui-zola: the global nav needs [extra.words] menu"},
		{appendWords(`close = ""`), "ciderui-zola: the global nav needs [extra.words] close"},
		{appendWords(`directory = ""`), "ciderui-zola: the footer needs [extra.words] directory when [extra] directory is set, and none without it"},
		{replaceConfig(`{ label = "Products", href = "/products/" }`, `{ label = "", href = "/products/" }`), "ciderui-zola: nav[1] needs label"},
		{replaceConfig(`{ label = "Products", href = "/products/" }`, `{ label = "Products", href = "" }`), "ciderui-zola: nav[1] needs href"},
		{replaceConfig(`{ title = "Account", links = [{ label = "Writing", href = "/writing/" }] }`, `{ title = "", links = [{ label = "Writing", href = "/writing/" }] }`), "ciderui-zola: directory[1] needs title"},
		{replaceConfig(`{ title = "Account", links = [{ label = "Writing", href = "/writing/" }] }`, `{ title = "Account", links = [] }`), "ciderui-zola: directory[1] needs links"},
		{replaceConfig(`links = [{ label = "Store", href = "/products/" }, { label = "News", href = "/news/" }]`, `links = [{ label = "Store", href = "/products/" }, { label = "", href = "/news/" }]`), "ciderui-zola: directory[0].links[1] needs label"},
		{replaceConfig(`links = [{ label = "Store", href = "/products/" }, { label = "News", href = "/news/" }]`, `links = [{ label = "Store", href = "/products/" }, { label = "News", href = "" }]`), "ciderui-zola: directory[0].links[1] needs href"},
		{templateCase(`{% <cui_list> %}{{ <cui_list_row title="" href="/x/" /> }}{% </cui_list> %}`), "ciderui-zola: cui_list_row needs a title"},
		{templateCase(`{% <cui_list> %}{{ <cui_list_row title="Row" href="" /> }}{% </cui_list> %}`), "ciderui-zola: cui_list_row needs an href"},
		{templateCase(`{{ <cui_globalnav wordmark="" home="/" links={` + nav + `} ` + words + ` /> }}`), "ciderui-zola: the global nav needs the site's title (title in config.toml)"},
		{appendWords(`date = ""`), "ciderui-zola: a page's date needs [extra.words] date"},
		{appendWords(`not_found = ""`), "ciderui-zola: the 404 needs [extra.words] not_found"},
		{appendWords(`not_found_link = ""`), "ciderui-zola: the 404 needs [extra.words] not_found_link"},
		{replaceConfig(`copyright = { label = "Copyright © 2026 Example Inc. All rights reserved.", href = "/writing/" }`, `copyright = { label = "", href = "" }`), "ciderui-zola: the footer's directory needs label in [extra] copyright"},
		{replaceConfig(`{ label = "Products", href = "/products/" }`, `{ text = "Products", href = "/products/" }`), "ciderui-zola: nav[1] needs label, not text"},
		{replaceConfig(`{ label = "News", href = "/news/" }] },`, `{ text = "News", href = "/news/" }] },`), "ciderui-zola: directory[0].links[1] needs label, not text"},
		{replaceConfig(`copyright = { label = "Copyright © 2026 Example Inc. All rights reserved.", href = "/writing/" }`, `copyright = { text = "Copyright © 2026 Example Inc. All rights reserved.", href = "/writing/" }`), "ciderui-zola: [extra] copyright needs label, not text"},
		{appendWords(`home = "Go to the home page"`), "ciderui-zola: [extra.words] needs not_found_link, not home"},
		{map[string]string{
			"content/quiet/_index.md":   "+++\ntitle = \"Quiet\"\ntemplate = \"quiet.html\"\n+++\n",
			"content/quiet/untitled.md": "+++\ntemplate = \"quiet.html\"\n+++\n\nA body.\n",
			"templates/quiet.html":      "{% extends \"base.html\" %}\n",
			"content/news/_index.md":    "+++\ntitle = \"News\"\n+++\n",
			"content/news/untitled.md":  "+++\ntemplate = \"quiet.html\"\n+++\n\nA body.\n",
		}, "ciderui-zola: news/untitled.md needs a title in its front matter"},
		{map[string]string{
			"content/quiet/_index.md":   "+++\ntitle = \"Quiet\"\ntemplate = \"quiet.html\"\n+++\n",
			"content/quiet/untitled.md": "+++\n+++\n\nA body.\n",
			"templates/quiet.html":      "{% extends \"base.html\" %}\n",
		}, "ciderui-zola: quiet/untitled.md needs a title in its front matter"},
		{map[string]string{
			"content/untitled/_index.md": "+++\n+++\n\nA body.\n",
		}, "ciderui-zola: untitled/_index.md needs a title in its front matter"},
		{map[string]string{
			"content/paged/_index.md": "+++\ntitle = \"Paged\"\npaginate_by = 1\n+++\n",
			"content/paged/one.md":    "+++\ntitle = \"One\"\n+++\n",
			"content/paged/two.md":    "+++\ntitle = \"Two\"\n+++\n",
		}, "ciderui-zola: no pager; remove paginate_by from paged/_index.md"},
	} {
		_, msg, err := tryBuildSite(t, row.extra)
		if err == nil {
			t.Errorf("%q: zola build succeeded", row.want)
			continue
		}
		// the whole message: one that only starts with the words names another setting
		if !strings.Contains(msg, "ERROR Reason: error: "+row.want+"\n") {
			t.Errorf("zola build failed with:\n%s\nwant the reason %q", msg, row.want)
		}
	}
}

func TestMain(m *testing.M) { os.Exit(harness.Main(m)) }
