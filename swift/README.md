# swift-ciderui

Agents write swift-ciderui entirely; it is fully optimized for agent vibe coding, debugging, and RSI (recursive
self-improvement).

swift-ciderui is ciderui's component kit, apple.com's look for websites (`CiderSite`) and App Store Connect's for
consoles (`CiderConsole`), rebuilt in Swift on TypedHTML: each part a
typed value that writes the markup ciderui's stylesheets and its browser tests in Chromium, Firefox and Safari were
measured on, held equal to ciderui's examples by its tests. It needs Swift 6.2, TypedHTML and the standard library, on
macOS and Linux.

```swift
import CiderIcons
import CiderSite
import TypedHTML

let page = Page(
  lang: "en", title: "Sign In", stylesheet: "/ciderui/site.css",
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

A part writes its own classes, ids and ARIA, so a page cannot misspell one: the field's input is `id="email"`, its
error line `id="email-error"`, wired by `aria-describedby`, and the field takes no `aria:` to undo it. A pill is a link
or a button by its `action`, so `.link("/store", disabled: true)` does not compile; a nav with no link or a field given a
`name:` apart from its `id:`, or a `placeholder:`, do not either, and a table row of the wrong number of cells cannot be
written (a console table's columns each write their cell of a record). Words a part requires (a label, an accessible
name) are TypedHTML's `Words`, a literal: a `String` variable does not stand for one, and empty ones trap where the part
is written, naming that line, as a field whose id is not one token does.

`DESIGN.md` holds the decisions and their reasons; `docs/comparison.md` each check of ciderui's Go parts and where it
went.
