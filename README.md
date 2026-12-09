# ciderui

AI agents wrote and maintain ciderui entirely, and the repository is made for them to work in: agent coding, debugging and recursive self-improvement. This README is the only file written for people; every other document, comment and line of code is written for the agents that read and change them. What is decided, and why, is in [DESIGN.md](DESIGN.md).

## What it is

apple.com's look for websites, as one dependency: a small contract of CSS variables (`--cui-*`) — the colors, the type, the focus ring, the shadows —, the type as classes, apple.com's parts as classes (`cui-btn`, `cui-globalnav`, `cui-field`, …), Inter where the system font is not SF, and a Go module that writes the parts' markup as [thtml](https://github.com/newlix/thtml) parts (one typed struct per element, so a part goes only where HTML lets its element go and every branch of it compiles to valid content), serves the stylesheets and fonts, and draws every [Lucide](https://lucide.dev) icon. It has no JavaScript: behavior comes from HTML's own elements. Its values are measured on Apple's own pages; where one departs, its test says why.

## How it fits together

```
apple.com, measured (reference/: each value's probe, page, browser, date)
        │
        ▼
tokens.css · theme.css · base.css · type.css · components/<set>/<part>/
        │
        │  the gate builds each set
        ▼
dist/site.css, dist/console.css — embedded in the Go module
        │  ciderui.Assets serves; site.Page, console.ConsolePage link;
        │  site.*, console.* write the markup; lucide.* the icons
        ▼
a site: its pages in Go, one dependency, no JavaScript of ciderui's
        │
        ▼
go run ./scripts/gate: every part, in headless Chromium, against reference/'s values
```

## Use it

```sh
go get -tool github.com/at-least/ciderui/go/cmd/ciderui
```

```go
mux.Handle(ciderui.AssetsPath, ciderui.Assets())

console.ConsolePage{Lang: "en", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: console.ConsoleContent{Sidebar: nil, Back: nil, Title: "Jobs", Detail: "", Children: body}, Overlays: nil}
```

```sh
go tool ciderui check ./...   # in your site's checks
```

That is the whole setup: the page links the stylesheet and the module serves it, with its fonts, and the check fails your build on a field you left out, where it would otherwise render a default nobody chose, and on what thtml's analyzer refuses (a child of the wrong kind, named before the compiler's error, or a field a part writes itself). Use `site.Page` for a store or a marketing page. A kit class is written by its part, never by hand: a link in running text is `site.Link{Element: thtml.A{…}}`, a page's own text takes the type ladder by its constants (`site.TypeHeadline`, `console.ConsoleTypeH2`), and a part that decorates your element (a button, a field's input) takes the element itself, keeping your attributes, htmx's included. Each part's markup is its examples, in the directory named as its class without `cui-`: `components/site/btn/examples/*.html`, `components/console/console-banner/examples/*.html`; from your site's checkout they are under `$(go list -m -f '{{.Dir}}' github.com/at-least/ciderui)/`. The Go literal that writes each example is beside the part's type: `go/site/btn_test.go`, `go/console/banner_test.go`. Under `go test`, every page `site.Page` or `console.ConsolePage` renders checks itself with `ciderui.CheckMarkup`; call it yourself on a fragment. A refused page served by `httptest.NewServer` comes back as EOF, the reason in the server's log.

### Your own utilities

A set's stylesheet ships the utilities its examples write and no other: any other utility a page writes needs a second stylesheet, which you add in `Head`. This builds it from the Go files of each package directory you name, not their tests, with the Tailwind the kit's own is built with; it needs no npm:

```sh
go tool ciderui css public/utilities.css ./pages ./layout
```

### A Zola site

The theme in `zola/` draws a [Zola](https://www.getzola.org) site (0.23.6 or later) in the same look: the global nav, the footer, its pages as a list, the markdown in apple.com's article type. It needs nothing but Zola. Add ciderui as a submodule and name the theme:

```sh
git submodule add https://github.com/at-least/ciderui themes/ciderui
```

```toml
theme = "ciderui/zola"

[extra]
nav = [{ label = "News", href = "/news/" }, { label = "Products", href = "/products/" }]
copyright = { label = "Copyright © 2026 Example Inc.", href = "/about/" }
```

| setting | what |
| --- | --- |
| `nav` | the global nav's links, `[{ label, href }]`, beside the site's `title`; `[]` for no global nav |
| `copyright` | the footer's line, a link when `href` is set; `label = ""` for no footer, unless `directory` is set: the build stops on a directory without one |
| `directory` | the footer's link columns, `[{ title, links = [{ label, href }] }]`, folded under their titles on a phone; `[]` for none |
| `words` | what the theme writes (Skip to Content, Menu, the date's format, …), in English; a site in another language sets the ones it changes. `zola/theme.toml` lists them all |

`index.html` is the home and `section.html` a section: its title, description and markdown, then its pages as rows (with `[extra] heading`, a heading over them). `page.html` is a page, and `404.html` a headline with a link home. A page or a section with no description of its own takes the site's `description` for its meta tag. An empty word, an empty `title` or a directory without a copyright stops the build and names the setting. A page, or a section other than the home, with no `title` in its front matter stops it and names its file. There is no pager, so the build stops on `paginate_by`.

## Developing

Go and Docker are the only tools to install. `go run ./scripts/gate`: it checks each part in headless Chromium against apple.com's measured values, takes a picture of every example at every width, and tests the Go module and the Zola theme. The checks on the host need the network (the pinned tools on a first run, and Go's vulnerability database on every run). The browser's tests run in one arm64 Docker image and read this tree alone. The probes of how a browser behaves (`reference/`'s local pages) run again apart from the gate, by `go run ./scripts/docker go test -count=1 -tags browser ./test/probes`; apple.com's pages are read again by hand, `go run ./reference/apple.com`. The parts' cases run once more in Safari, on the Mac itself, by `go run ./scripts/safari`.

## License

MIT (`LICENSE`). Inter, in `fonts/`, is the Inter Project Authors', under the SIL Open Font License 1.1 (`LICENSE-Inter`). Lucide's icons, in `go/lucide/lucide.go`, are Lucide Icons and Contributors', under the ISC License, those derived from Feather also Cole Bemis's, under the MIT License (`LICENSE-Lucide`).

## Apple

What ciderui takes from apple.com is measured on its pages and recorded in `reference/`; no Apple stylesheet, font, image or logo is in this repository. Apple's names appear where they say where a value was read. Apple, iPhone and Mac are trademarks of Apple Inc. ciderui is not affiliated with Apple, and Apple does not endorse it.
