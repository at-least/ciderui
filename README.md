# ciderui

Agents write ciderui entirely, and it is fully optimized for agent vibe coding, debugging, and RSI (recursive self-improvement). This README is the only file written for people; every other document, comment and line of code is written for the agents that read and change them. What is decided, and why, is in [DESIGN.md](DESIGN.md).

## What it is

apple.com's look for websites, as one dependency: a small contract of CSS variables (`--cui-*`) — the colors, the type, the focus ring, the shadows —, the type as classes, apple.com's parts as classes (`cui-btn`, `cui-globalnav`, `cui-field`, …), Inter where the system font is not SF, and a Go module that writes the parts' markup as [thtml](https://github.com/newlix/thtml) parts (one typed struct per element, so a part goes only where HTML lets its element go and every branch of it compiles to valid content), serves the stylesheets and fonts, and draws every [Lucide](https://lucide.dev) icon; and a Swift package that writes the same markup, each part a typed value on TypedHTML, held equal to the same examples. It has no JavaScript: behavior comes from HTML's own elements. Its values are measured on Apple's own pages; where one departs, its test says why.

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
a site: its pages in Go, or in Swift (swift/: CiderSite, CiderConsole, CiderIcons), no JavaScript of ciderui's
        │
        ▼
go run ./scripts/gate: every part, in headless Chromium, against reference/'s values
swift/scripts/gate.sh: the Swift parts against the same examples, on the Mac and in Linux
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

### In Swift

The package is this repository (`Package.swift` at its root, its sources in `swift/`): `CiderSite` for apple.com's look, `CiderConsole` for the console's, `CiderIcons` for Lucide, `CiderFonts` for the faces the stylesheets name, on [TypedHTML](https://github.com/newlix/swift-typed-html), with Swift 6.2 and the standard library alone, on macOS and Linux. TypedHTML is taken by its local path while the two are developed together, so a site takes both checkouts side by side: `.package(path: "../ciderui")` in its manifest, a target's product `.product(name: "CiderSite", package: "ciderui")`. A target that builds pages takes `plugins: [.plugin(name: "CiderLint", package: "ciderui")]` too, and its build fails on a `cui-` class or a theme slot's utility (`text-(--cui-c-text)`) in its sources, each error naming the part, the style or the utility to write instead.

```swift
import CiderIcons
import CiderSite
import TypedHTML

let page = Page(
  lang: "en", title: "Sign In",
  children: [
    GlobalNav(
      wordmark: "Cider", home: "/", link: GlobalNav.Link(label: "Store", action: .link("/store")),
      ariaLabel: "Global", skipLabel: "Skip to Content", openAriaLabel: "Menu",
      closeAriaLabel: "Close"),
    Main(
      id: "main", tabindex: -1,
      children: [
        Form(
          action: "/sign-in", method: .post,
          children: [
            TextField(
              id: "email", type: .email, label: "Email", autocomplete: "email",
              validity: .error("Please enter a valid email address.")),
            PillButton(label: "Continue", action: .submit(), icon: Lucide.arrowRight()),
          ])
      ]),
  ])

let html = page.document.render()
```

A part writes its own classes, ids and ARIA, so a page cannot misspell one: the field's input is `id="email"`, its error line `id="email-error"`, wired by `aria-describedby`, and the field takes no `aria:` to undo it. A pill is a link or a button by its `action`, so `.link("/store", disabled: true)` does not compile; a nav with no link, or a field given a `name:` apart from its `id:`, does not either. Words a part requires (a label, an accessible name) are TypedHTML's `Words`, a literal, and empty ones trap where the part is written, naming that line. A site's test calls `page.document.check()`. The page links its set's stylesheet itself; the site serves it, `SiteStylesheet.text` (or `ConsoleStylesheet.text`) at its `path`, which changes with it, as `text/css; charset=utf-8` with `Cache-Control: public, max-age=31536000, immutable`, and each of `CiderFonts`'s `Font.all`, the faces the stylesheets name, its `bytes` at its `path` as `font/woff2` with `Cache-Control: public, max-age=86400` (its name carries no hash).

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

Go, Node.js 24 or later (then `npm install`), Docker, and on the Mac Xcode with the swift.org 6.4.2 toolchain and its Static Linux SDK are the tools to install. Two gates, while the Go kit lasts. `npm run gate` checks the TypeScript, tests the Swift package on the Mac and in Linux (`swift/scripts/gate.sh`), and checks each part in headless Chromium and WebKit against apple.com's measured values, in Playwright's image; `npm run pw -- components/<set>/<name>` runs one part's. At integration the same checks run in Firefox (`CIDERUI_FIREFOX=1`) and in Safari on the Mac and the iOS simulator (`npm run safari`, `npm run safari -- --ios`), on an unlocked screen. `go run ./scripts/gate` tests the Go module and the Zola theme. Before a push that changes the CSS or an example, `npm run pictures` takes a picture of every example at every width at what the push changes and at HEAD, and fails unless the last commit's message names, in `Pictures-changed:` lines, exactly the pictures that changed. The checks on the host need the network (the pinned tools on a first run, and Go's and npm's vulnerability databases on every run). The browser's tests run in one arm64 Docker image and read this tree alone. The probes of how a browser behaves (`reference/`'s local pages) run again apart from the gate, by `go run ./scripts/docker go test -count=1 -tags browser ./test/probes`; apple.com's pages are read again by hand, `node reference/apple.com/probe.ts <page>` in Playwright's image.

## License

MIT (`LICENSE`). Inter, in `fonts/`, is the Inter Project Authors', under the SIL Open Font License 1.1 (`LICENSE-Inter`). Lucide's icons, in `go/lucide/lucide.go`, are Lucide Icons and Contributors', under the ISC License, those derived from Feather also Cole Bemis's, under the MIT License (`LICENSE-Lucide`).

## Apple

What ciderui takes from apple.com is measured on its pages and recorded in `reference/`; no Apple stylesheet, font, image or logo is in this repository. Apple's names appear where they say where a value was read. Apple, iPhone and Mac are trademarks of Apple Inc. ciderui is not affiliated with Apple, and Apple does not endorse it.
