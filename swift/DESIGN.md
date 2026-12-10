# swift-ciderui: decisions and their reasons

Numbered and cited across the repository; a new decision takes the next number, a withdrawn one keeps its number and
says what replaced it.

## What it is for

ciderui's component kit (the `ciderui` repository beside this one: apple.com's look as a Tailwind theme, its parts'
markup, its browser tests) rebuilt in Swift on TypedHTML (the `swift-typed-html` repository beside this one). Agents
write the sites; a person rarely reads this code. Its priorities are TypedHTML's, highest first: correctness (a part
writes the markup ciderui's stylesheets and browser tests were measured on); observability (a refusal names the site's
line); how fast an agent's mistake is reported, with its fix (at compile time, else where the part is written, else by
the page check); then performance.

ciderui's decisions are the look's reasons and the markup contract, cited here as "ciderui decision n"; its rule on
ids, `data-*` and ARIA (its DESIGN.md "The Go module", decisions 72–76, `.claude/rules/parts.md`) is this kit's too.

## Decisions

1. **Modules.** `CiderSite`, the site set (apple.com's parts, ciderui's `go/site`); `CiderIcons`, Lucide (decision
   12); `CiderConsole`, the console set, at a later stage. Each depends on TypedHTML alone, by the local path
   `../swift-typed-html` until TypedHTML is pushed, then by its URL and a version. `CiderSite` does not depend on
   `CiderIcons`: its own glyphs are ciderui's `go/internal/glyph`, and a page passes a Lucide icon where a part takes
   one.

2. **ciderui's examples are the contract.** For every example ciderui's Go tests render (`example.Check` in
   `go/site/*_test.go`), the Swift part given the same inputs writes that file's markup (decision 3). The examples are
   what ciderui's CSS and its browser tests in Chromium, Firefox and Safari measure, so equal markup inherits that
   verification. The tests read the files from the checkout beside this package (`../ciderui`), failing with a message
   that says so when it is absent; they were checked against ciderui commit `5639a1f8` (2026-12-10). The site set's
   27 examples are held; its other two, the footer's directory and the list, are written by ciderui's Zola theme alone,
   no Go part (ciderui decisions 47 and 76), and a test fails when a new example appears unheld.

3. **Equal is the same markup as the HTML parser reads it.** Each file is first normalized as ciderui's
   `internal/example.Trimmed` does (each line's leading and trailing whitespace dropped, the lines joined); ciderui's Go
   `example.Render` also turns thtml's `&#39;` and `&#34;` back, a quirk of thtml's escaping the files do not have,
   so nothing here does. Byte for byte, 16 of the 27 are equal; the other 11 differ only where TypedHTML writes the same
   markup otherwise, which no type of this kit can change: an element's `id` before its `class` (thtml writes global
   attributes in name order), `autofocus` after `class`, a bare boolean (`hidden` for thtml's `hidden="hidden"`),
   an `<svg>`'s `xmlns` and its `width` and `height` before its `viewBox`, and an SVG shape self-closed (`<path/>`).
   So the tests compare tokens: a start tag's attributes in name order, a boolean attribute bare whatever its value
   (common-microsyntaxes.html: the empty string or the name), `xmlns="http://www.w3.org/2000/svg"` on an `<svg>`
   dropped (the parser puts an `<svg>` in that namespace either way), a self-closed foreign element as its start and end
   tags, character references decoded. A test pins which 11 differ in bytes, so one that drifts further, or one that
   becomes equal, is seen.

4. **A part builds its element; what the page decides is a parameter.** ciderui's Go parts take the page's element and
   add the kit's classes to it (ciderui decision 72). A TypedHTML element is opaque outside TypedHTML (its storage is
   internal), so a part cannot add to one: it builds its element from its parameters, the page's attributes among them
   (`id`, `class`, `aria`, `hx` where a part takes them, as ciderui's parts keep them), and what the kit writes (its
   classes, the ids it derives, its `data-*`, its role, the ARIA it implies) is no parameter, so a page cannot write it.
   A page attribute a part does not take yet is added with the site that needs it (ciderui decision 69's measure), as
   a parameter, never as an element to decorate. A part named like a TypedHTML type takes its set's name before it, as
   the console's parts carry `Console`: `SiteDl`, `SiteFooter`, `SiteLink`, `SiteOption` (TypedHTML decision 14's rule
   for a name Foundation has).

5. **The element a choice decides is a type parameter.** A pill is a link or a button, a message a line or blocks.
   TypedHTML's page check walks a part through its `content`, one type: a `content` that is an `A` on one branch and a
   `Button` on another does not compile, and an `[any Phrasing]` is no node (an existential does not conform to its
   protocol). So `Btn<Element>` takes `action: BtnAction<Element>`, whose static members decide it: `.link(_:)` writes
   `<a href>`, `.button(disabled:)` and `.submit(disabled:)` a `<button>` of that type, inferred at the call
   (`Btn(label: "Buy", action: .link("#buy"))` is a `Btn<A>`); a disabled link does not compile, where ciderui's
   `Btn[thtml.A]` keeps a link's attributes apart by its generic too. `Message<Element>` takes `.line(_:)` (`<p>`) or
   `.blocks(_:)` (`<div>`) the same way.

6. **A part that writes siblings of different elements is a node the page check does not see inside.** A field is its
   `div`, then its help and error `<p>`s; the global nav its skip link, then its `<nav>`. TypedHTML has no fragment
   (its decision 8): a part's `content` is one type, and `Optional` and `Array` hold one, so no part can write a `Div`
   beside a `P` and be walked. `Field` and `GlobalNav` conform to `Flow` and write their pieces in their `render`, which
   TypedHTML's check treats as a node of a site's own, opaque; `SiteDl` too, for decision 16's third lack. The page
   check of a site's page therefore does not judge their insides, and a reference from outside to an id inside one is
   reported missing. The tests check each example's pieces (`pieces`, internal) in a whole `Document`, so the kit's own
   markup is checked; the remedy is TypedHTML's (decision 16).

7. **The kit's names are in one file.** Every class the site set writes and the ids it names by itself (`cui-` on both,
   ciderui's rule) are internal constants in `Sources/CiderSite/Kit.swift`, so a site cannot name one; the source rules
   (decision 13) refuse a string holding `cui-` in any other file of a library module. Two lists are vocabulary a page
   puts on its own elements, public: `TypeStyle`, the type ladder, a rung on any element (ciderui decision 72: its
   number is a size, not a heading's level), and `Scheme`, `cui-dark` and `cui-light` on any element (ciderui rule 11),
   which ciderui's Go module has no constant for: a Go site cannot write `cui-dark`, as thtml's analyzer refuses a `cui-`
   literal outside ciderui. Tests hold `TypeStyle` to type.css's `@utility` rungs in order and each class of `Kit` and
   `Scheme` to a selector of ciderui's stylesheets. What the kit cannot hold, unlike ciderui's analyzer: a site writing a
   `cui-` literal into a TypedHTML element of its own (`Div(class: ["cui-btn"])`), as a `Class`'s value is TypedHTML's
   alone to read; a source rule of the site's own would.

8. **A choice is a type, and the default writes nothing.** A variant is an enum of the values that write an attribute,
   `nil` the default the stylesheet draws without one: `BtnVariant?` (`.secondary`, `.secondaryNeutral`; nil the
   primary pill), `BtnSize?` (`.large`; nil medium), so there is one way to write the default; `.primary` and `.medium`
   are unavailable members saying so. `FieldType` is the three text fields apple.com draws. ciderui's `Error` and
   `Invalid`, where an error implies the invalid edge, are one `FieldValidity?`: `.invalid` or `.error(words)`. A
   global nav link is a page or a POST, `GlobalNavAction`. "One at least" is a first and the rest
   (`link:otherLinks:`, as TypedHTML's `DlGroup`). An accessible name and a label are required parameters.

9. **What no type holds traps where the part is written.** Each part's init ends with `fileID: StaticString =
   #fileID, line: UInt = #line` and traps there, not at render, through `precondition(_:_:file:line:)`, so the line
   starts with the site's place: words only code writes, empty (a pill's label, a field's label, the nav's words and
   accessible names, the footer's copyright, a page's `lang`), a URL the kit draws a link to, empty (the nav's home and
   links, a page's stylesheet), and a name a part makes ids from that is no id (decision 10). Data never traps (ciderui
   decision 74): a title, a term, a detail, a message, an option's value or title, how many items, a stored choice no
   option has, each renders whatever it is, empty in its element; a collection of none writes nothing but `SiteDl`,
   which writes its `<dl>` empty, its id kept. Each trap is an exit test asserting the line and the words.

10. **Ids extend the page's.** A field's input's id is its `name`, its lines' `<name>-prefix`, `<name>-help`,
    `<name>-error`; an option's radio `<name>-<place>` from 0, so two options of one value, or of none, still differ;
    the ids the kit names by itself start `cui-` (`cui-globalnav-menu`, as a page has one nav; `cui-globalnav-post-<n>`,
    the hidden form of the nav's nth link, counted from 1). A name a part makes ids from is held to an id's rule where the
    page gives it: not empty, no ASCII whitespace.

11. **The site's line in every element a part builds.** A part passes its call site to each element, `ARIA` and
    `DataAttribute` it makes, so a refusal of TypedHTML's page check inside a part names the line that wrote the part,
    not the kit's (`PageTests`).

12. **Lucide, generated, written through `Raw`.** `spec/lucide/` pins lucide-static 1.61.0's `icon-nodes.json`, copied
    from the tarball ciderui pins (its sha256 in `spec/lucide/versions`), with its license; `swift run generate` writes
    `Sources/CiderIcons/Lucide.generated.swift`, 1,903 icons (the package's other 268 files are aliases, left out as
    ciderui leaves them, ciderui decision 17), each `Lucide.<name>` in lowerCamelCase, a Swift keyword's in backquotes
    (`` Lucide.`repeat` ``), and a test holds the file to what the generator writes. The generator refuses a name a
    Swift identifier cannot carry, two names of one identifier, an element outside TypedHTML's SVG subset, and a value
    holding a quote, `<`, `>`, `&` or `#`. An `Icon` is 1em square, which TypedHTML's `SVG` cannot write (its `width`
    and `height` are numbers, and `attributes:` refuses a name it types), so an icon writes its markup through `Raw`,
    ciderui's `<svg>` around Lucide's own elements, its polylines, polygons and ellipses kept (thtml has none, so
    ciderui draws them as paths; TypedHTML has them). Until TypedHTML's `SVG` takes a length, an icon takes no class of
    the page's (ciderui decision 17's `inline`, a size or a stroke utility) and the page check does not see inside it;
    the field's alert glyph, 1.171em by 0.995em, is `Raw` for the same reason. Measured 2026-12-10 (Swift 6.4.2,
    macOS, release): a program writing one icon holds 1,833 of the 1,834 icons' `<path` strings, of the 395 KB of
    markup the file holds, as `static let`s or as computed `static var`s, with `-dead_strip` and
    `-no_exported_symbols` too, where ciderui measured an unused Go icon absent from a binary; why the linker keeps
    them was not found.

13. **A value never changes, and a part reads nothing but its inputs** (TypedHTML decision 35). Every public type is a
    struct or an enum and `Sendable` (`ExplicitSendable` an error for the library); `Tests/SourceRulesTests`, TypedHTML's
    copied, reads every file of the library modules and refuses a stored `var`, `@unchecked`, `nonisolated(unsafe)`, a
    public class, an impure name (a clock, randomness, the file system, the network, the environment; a declaration of
    the name, Lucide's `shuffle`, is not a use), a parameter defaulted to `.none` (TypedHTML decision 37), an import
    but TypedHTML (no Foundation), and decision 7's `cui-` outside Kit.swift. Its lexer now keeps a string literal's
    text, which decision 7's rule reads. Each rule is seen refusing a planted line.

14. **The page.** `Page(lang:title:stylesheet:head:children:)` is ciderui's `site.Page`: its `document` is a TypedHTML
    `Document` with the viewport, the title, the set's stylesheet and the page's own head after it. ciderui's Go module
    serves its stylesheets (ciderui decision 34); this package does not carry them yet, so the site passes the URL it
    serves `dist/site.css` at. ciderui's page runs its `CheckMarkup` on itself under `go test`; a Swift library cannot
    tell a test run without reading the environment (decision 13), so a site's test calls `document.check()`.

15. **Linux is proven by the gate** (TypedHTML decision 34): `scripts/linux.sh` cross-compiles `CiderSite` and
    `CiderIcons` for `x86_64` and `aarch64` with the Static Linux SDK, then runs the suite in `swift:6.4.2`, with this
    checkout and TypedHTML's copied in and ciderui's mounted read-only.

16. **What TypedHTML lacked**, each listed with its need, not added there (TypedHTML decision 38):
    - an `SVG` `width` and `height` as a length (`1em`): every Lucide icon and the field's alert glyph (decision 12);
    - a node holding siblings of different elements that the page check walks (`[any Flow]` as a part's content, or a
      fragment type, against its decision 8): `Field`, `GlobalNav` (decision 6);
    - a `dl`'s groups each in a `<div>` (its decision 22 leaves them out): `SiteDl`, whose rows dl.css lays out by
      `> div > dt`, splices them in through `Raw` around the `Dt`s and `Dd`s TypedHTML writes;
    - adding to an `ARIA` value: a part cannot add its `aria-describedby` and `aria-invalid` to the page's ARIA, so
      `Field` takes no `aria` and drops ciderui's `aria-autocomplete="none"` (totality's), which ciderui keeps;
    - reading a `Class`'s or a `URLValue`'s value: the kit compares a URL with `""` (both are `Equatable`), but cannot
      refuse a site's `cui-` class (decision 7);
    - a `Document` refusing an empty `lang` (WCAG 2, 3.1.1): `Page` traps it itself.
    Every element and attribute the site set writes TypedHTML has (`details`, `summary`, `dl`, `nav`, `popover`,
    `popovertarget`, `popovertargetaction`, a button's `form`, `autofocus`, …); none needed an addition.

## Built so far

The site set and Lucide: `CiderSite`'s 13 parts (ciderui's `go/site`, `Skip` internal as ciderui's skip link is the
global nav's) and `Page`; `CiderIcons`' 1,903 icons. Every example ciderui's Go tests render (27) is equal by
decision 3, 16 byte for byte. Each Go runtime check has its row in `docs/comparison.md`: 17 held at compile time (21
snippets in `Tests/CompileFail`), 15 by a trap where the part is written (16 exit tests), 1 by the page check, 1 gone.
Not built: the console set; the stylesheets and fonts ciderui's module serves; ciderui's `CheckMarkup` kit rules over a
site's own markup (its classes, the `data-*` and `aria-*` values they read), which the parts' own markup cannot break.
