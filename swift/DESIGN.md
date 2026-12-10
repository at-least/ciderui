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

1. **Modules.** `CiderSite`, the site set (apple.com's parts, ciderui's `go/site`); `CiderConsole`, the console set
   (App Store Connect's, ciderui's `go/console`, decision 17); `CiderIcons`, Lucide (decision 12); `CiderKit`, no
   product, what the sets share: `CallSite` and its traps (decision 9), `package` access, so the sets read it and a
   site cannot. TypedHTML is the one outside dependency, by the local path `../swift-typed-html` until TypedHTML is
   pushed, then by its URL and a version. `CiderSite` does not depend on `CiderIcons`: its own glyphs are ciderui's
   `go/internal/glyph`, and a page passes a Lucide icon where a part takes one. `CiderConsole` does, as ciderui's
   console draws Lucide's glyphs (a banner's, a checkbox's, the sidebar's buttons). The example tests' shared reading
   of ciderui's files and the equality of decision 3 are `Tests/ExampleSupport`, a target of the tests alone.

2. **ciderui's examples are the contract.** For every example ciderui's Go tests render (`example.Check` in
   `go/site/*_test.go`), the Swift part given the same inputs writes that file's markup (decision 3). The examples are
   what ciderui's CSS and its browser tests in Chromium, Firefox and Safari measure, so equal markup inherits that
   verification. The tests read the files from the checkout beside this package (`../ciderui`), failing with a message
   that says so when it is absent; they were checked against ciderui commit `5639a1f8` (2026-12-10). The site set's
   27 examples are held; its other two, the footer's directory and the list, are written by ciderui's Zola theme alone,
   no Go part (ciderui decisions 47 and 76). The console set's 38 its Go tests render are held (the header's three cut
   from the content's and the section's markup, as ciderui's test cuts them); its other seven (the menu, the page,
   the sidebar's open button, the skip link, the table's selected row and its table, whose cells are held, and the
   many tabs) are read by ciderui's browser tests alone. A test of each set fails when a new example
   appears unheld.

3. **Equal is the same markup as the HTML parser reads it.** Each file is first normalized as ciderui's
   `internal/example.Trimmed` does (each line's leading and trailing whitespace dropped, the lines joined); ciderui's Go
   `example.Render` also turns thtml's `&#39;` and `&#34;` back, a quirk of thtml's escaping the files do not have,
   so nothing here does. Byte for byte, 15 of the 27 are equal; the other 12 differ only where TypedHTML writes the same
   markup otherwise, which no type of this kit can change: an element's `id` before its `class` (thtml writes global
   attributes in name order), `autofocus` after `class`, a bare boolean (`hidden` for thtml's `hidden="hidden"`),
   an `<svg>`'s `xmlns` and its `width` and `height` before its `viewBox`, and an SVG shape self-closed (`<path/>`);
   since the icons are typed `SVG` (decision 12), btn/icon's Lucide check is the twelfth.
   So the tests compare tokens: a start tag's attributes in name order, a boolean attribute bare whatever its value
   (common-microsyntaxes.html: the empty string or the name), `xmlns="http://www.w3.org/2000/svg"` on an `<svg>`
   dropped (the parser puts an `<svg>` in that namespace either way), a self-closed foreign element as its start and end
   tags, character references decoded. A test pins which 12 differ in bytes, so one that drifts further, or one that
   becomes equal, is seen. TypedHTML's page check reads each example as what it is, a fragment of a page (its
   decision 33): ids written twice among its nodes are judged, a link to an id the page supplies (`#main`, `#buy`) is
   not; none of the 27 is refused (`eachExampleIsCheckedAsAFragment`). The console's 38 are held the same way: 23
   equal byte for byte, 15 by the same equivalences (`theConsoleExamplesWrittenOtherwiseByteForByte`), none refused by
   the check; `empty/large` is equal once Lucide's `<polyline>`, which CiderIcons keeps, is read as the path ciderui
   draws for it (decision 12), and a test of its own does that reading, so the shared normalization stays the parser's.

4. **A part builds its element; what the page decides is a parameter.** ciderui's Go parts take the page's element and
   add the kit's classes to it (ciderui decision 72). A TypedHTML element is opaque outside TypedHTML (its storage is
   internal), so a part cannot add to one: it builds its element from its parameters, the page's attributes among them
   (`id`, `class`, `aria`, `hx` where a part takes them, as ciderui's parts keep them), and what the kit writes (its
   classes, the ids it derives, its `data-*`, its role, the ARIA it implies) is no parameter, so a page cannot write it.
   Where the page and the kit share an attribute, the part joins them: classes the kit's first, then the page's, a
   page's class of the kit's own (`cui-`, but `TypeStyle`'s and `Scheme`'s) trapping where the part is written, read
   through TypedHTML's `Class.name` (its decision 39); ARIA by TypedHTML's `ARIA.joined(with:)`, which traps on the
   part's line when both set one (`Field`'s input).
   A page attribute a part does not take yet is added with the site that needs it (ciderui decision 69's measure), as
   a parameter, never as an element to decorate. A part named like a TypedHTML type takes its set's name before it, as
   the console's parts carry `Console`: `SiteDl`, `SiteFooter`, `SiteLink`, `SiteOption` (TypedHTML decision 14's rule
   for a name Foundation has).

5. **The element a choice decides is an enum case, chosen at run time.** A pill is a link or a button, a message a
   line or blocks. A part's content is a list, `[any Flow]` or `[any Phrasing]` (TypedHTML decision 9), so a part
   returns the element its input decides: `Btn` takes `action: BtnAction`, `.link(_:)` writing `<a href>`,
   `.button(disabled:)` and `.submit(disabled:)` a `<button>` of that type, so a disabled link does not compile, where
   ciderui's `Btn[thtml.A]` keeps a link's attributes apart by its generic; `Message` takes `content:
   MessageContent`, `.line(_:)` (`<p>`, phrasing) or `.blocks(_:)` (`<div>`, flow). Until TypedHTML b77092c a part's
   content was one type, so both were generic over their element (`Btn<A>`), the choice a static member that fixed the
   type parameter.

6. **A part that writes siblings is a part like any other.** A field is its `div`, then its help and error `<p>`s;
   the global nav its skip link, then its `<nav>`. Their content is a list of different elements, written in order and
   walked by TypedHTML's page check, so a reference from outside to an id inside one is found and the check judges
   their insides in a site's page as in the tests. Until TypedHTML b77092c a content was one type and TypedHTML has no
   fragment (its decision 8), so `Field`, `GlobalNav` and `SiteDl` were nodes of their own writing in a `render` the
   check did not see into, and the tests checked their pieces apart.

7. **The kit's names are in one file of each set.** Every class a set writes and the ids it names by itself (`cui-` on
   both, ciderui's rule) are internal constants in its `Kit.swift` (`Sources/CiderSite/`, `Sources/CiderConsole/`), so
   a site cannot name one; the source rules
   (decision 13) refuse a string holding `cui-` in any other file of a library module. Two lists are vocabulary a page
   puts on its own elements, public: `TypeStyle`, the type ladder, a rung on any element (ciderui decision 72: its
   number is a size, not a heading's level), and `Scheme`, `cui-dark` and `cui-light` on any element (ciderui rule 11),
   which ciderui's Go module has no constant for: a Go site cannot write `cui-dark`, as thtml's analyzer refuses a `cui-`
   literal outside ciderui. Tests hold `TypeStyle` to type.css's `@utility` rungs in order and each class of `Kit` and
   `Scheme` to a selector of ciderui's stylesheets. What the kit cannot hold, unlike ciderui's analyzer: a site writing a
   `cui-` literal into a TypedHTML element of its own (`Div(class: ["cui-btn"])`), which no part sees; a source rule of
   the site's own would. A `cui-` class given to a part traps (decision 4). The console's vocabulary is
   `ConsoleTypeStyle`, held to console-page.css's `@utility` rungs; its `ConsoleScheme` (`.light`) is the page's
   `scheme:` alone, its class internal, as ciderui's console writes it only on `<html>`.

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
   accessible names, the footer's copyright), a URL the kit draws a link to, empty (the nav's home and links, a page's
   stylesheet), a name a part makes ids from that is no id (decision 10), a page's class of the kit's and a page's ARIA
   setting what the part sets (decision 4); TypedHTML's own traps on a value a part passes it (a page's `lang`, an
   `ID`) name the same line, as the part passes it its call site (decision 11). Data never traps (ciderui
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

12. **Lucide, generated, typed.** `spec/lucide/` pins lucide-static 1.61.0's `icon-nodes.json`, copied from the
    tarball ciderui pins (its sha256 in `spec/lucide/versions`), with its license; `swift run generate` writes
    `Sources/CiderIcons/Lucide.generated.swift`, 1,903 icons (the package's other 268 files are aliases, left out as
    ciderui leaves them, ciderui decision 17), each a function `Lucide.<name>(class:)` in lowerCamelCase, a Swift
    keyword's in backquotes (`` Lucide.`repeat`() ``), and a test holds the file to what the generator writes. An icon
    is a TypedHTML `SVG`, 1em square (`SVGLength.em`), Lucide's own elements kept (polylines, polygons and ellipses,
    which ciderui draws as paths, thtml having none), so it takes a page's class (ciderui decision 17's `inline`, a size
    or a stroke utility), the page check sees inside it, and its elements name the line that wrote the icon. The
    generator writes each shape with TypedHTML's arguments in its init's order and refuses a name a Swift identifier
    cannot carry, two names of one identifier, an element outside TypedHTML's SVG subset, an attribute it does not
    type, and a value its type cannot take (a number not a plain decimal, a string holding a quote, a backslash or
    `#`, a paint but `currentColor` and `none`); Lucide's `.5` is written `0.5`, the same number. The field's alert
    glyph, 1.171em by 0.995em, is a typed `SVG` too. An icon is a function, not a `static let`, as a value could not
    take the page's class and the caller's line.

    Size, measured 2026-12-10 (Swift 6.4.2, release, a program printing `Lucide.check()`; an icon counted present when
    one of its paths unique to it and longer than 15 bytes, which a Swift string holds inline, is in the binary, 1,176
    icons): macOS, 4,362,544 bytes and all 1,176 present; with `-Xswiftc -Xfrontend -Xswiftc -internalize-at-link`,
    1,155,456 bytes and none. The cause: Swift compiles every public declaration `[no dead strip]` (`nm -m`
    CiderIcons.o: 1,909 of them; TypedHTML.o 2,032 of its 2,214 external symbols), and `ld -why_live` names that mark
    alone, so the `-dead_strip` SwiftPM already passes keeps them; `-internalize-at-link` drops the mark (TypedHTML's
    unused code goes too). The shape is not the cause: the `Raw` `static let`s of the commit before were 3,329,504 bytes
    with all present and 1,133,328 with none under the flag. On Linux (the Static Linux SDK 0.1.0, aarch64), 44,793,544
    bytes and all present, the flag alone the same; with `-Xswiftc -Xfrontend -Xswiftc -function-sections` as well
    (SwiftPM passes `--gc-sections`, which needs a section per function), 41,974,872 bytes and none, the program still
    writing the icon in `alpine:3`. So a site's release build passes `-Xswiftc -Xfrontend -Xswiftc
    -internalize-at-link`, and on Linux `-Xswiftc -Xfrontend -Xswiftc -function-sections` too, to carry only the icons
    it uses; the flags are a build's, not this package's (an `unsafeFlags` setting is refused in a package used by
    URL, and `-internalize-at-link` is safe only where the whole program is one link, as a site's executable is).

13. **A value never changes, and a part reads nothing but its inputs** (TypedHTML decision 35). Every public type is a
    struct or an enum and `Sendable` (`ExplicitSendable` an error for the library); `Tests/SourceRulesTests`, TypedHTML's
    copied, reads every file of the library modules and refuses a stored `var`, `@unchecked`, `nonisolated(unsafe)`, a
    public class, an impure name (a clock, randomness, the file system, the network, the environment; a declaration of
    the name, Lucide's `shuffle`, is not a use), a parameter defaulted to `.none` (TypedHTML decision 37), an import
    but TypedHTML, CiderKit and CiderIcons (no Foundation), and decision 7's `cui-` outside Kit.swift. Its lexer now keeps a string literal's
    text, which decision 7's rule reads. Each rule is seen refusing a planted line.

14. **The page.** `Page(lang:title:stylesheet:head:children:)` is ciderui's `site.Page`: its `document` is a TypedHTML
    `Document` with the viewport, the title, the set's stylesheet and the page's own head after it, built in the init,
    so `lang`, a TypedHTML `LanguageTag`, is checked there and an empty or malformed tag traps on the page's line. ciderui's Go module
    serves its stylesheets (ciderui decision 34); this package does not carry them yet, so the site passes the URL it
    serves `dist/site.css` at. ciderui's page runs its `CheckMarkup` on itself under `go test`; a Swift library cannot
    tell a test run without reading the environment (decision 13), so a site's test calls `document.check()`.

15. **Linux is proven by the gate** (TypedHTML decision 34): `scripts/linux.sh` cross-compiles `CiderSite`,
    `CiderConsole` and `CiderIcons` for `x86_64` and `aarch64` with the Static Linux SDK, then runs the suite in `swift:6.4.2`, with this
    checkout and TypedHTML's copied in and ciderui's mounted read-only.

16. **What TypedHTML lacked**, each listed with its need, not added there (TypedHTML decision 38), and each answered
    by TypedHTML b77092c (its decisions 9, 19, 20, 30 and 39), which this package adopted:
    - an `SVG` `width` and `height` as a length (`1em`): now `SVGLength.em`; every Lucide icon and the field's alert
      glyph are typed (decision 12), where they were `Raw`;
    - a node holding siblings of different elements that the page check walks: a part's content is now a list, so
      `Field` and `GlobalNav` are parts (decision 6), and `Btn` and `Message` choose their element at run time with no
      type parameter (decision 5);
    - a `dl`'s groups each in a `<div>`: `Dl(groups: .divs([DlDiv]))`, which `SiteDl` writes, where it spliced the
      `div`s in through `Raw`;
    - adding to an `ARIA` value: `ARIA.joined(with:)`, so `Field` takes the page's `aria` and keeps ciderui's
      totality's `aria-autocomplete`, as ciderui does (but its `none`, WAI-ARIA's default, which TypedHTML's ARIA writes
      as absence, its decision 23);
    - reading a `Class`'s value: `Class.name`, so a part refuses a page's `cui-` class (decision 4); a `URLValue` is
      still compared with `""` only;
    - a `Document` refusing an empty `lang`: `LanguageTag` traps where `Document` takes it, so `Page` dropped its own
      trap (decision 14).
    Every element and attribute the site set writes TypedHTML has (`details`, `summary`, `dl`, `nav`, `popover`,
    `popovertarget`, `popovertargetaction`, a button's `form`, `autofocus`, …); the tests pass two prose examples'
    markdown HTML through `Raw`, as a site passes its markdown's (ciderui decision 48). The console set found these,
    listed here, not added there:
    - an SVG `preserveAspectRatio`: `SVG` has none, and `attributes:` refuses a name with a capital, so the chart's
      plot is TypedHTML's `<svg>` rendered, its bars typed, and the attribute put after its tag name through `Raw`;
    - a `Line`'s coordinate as a percentage (`x2="100%"`): it takes a `Double`, so the chart's grid, two lines across a
      box of no viewBox, is one `Raw` constant in `Kit.swift`;
    - reading an `ID`'s value: a part cannot extend the page's id, so `ConsoleDialog` and `ConsoleField` take a
      `String` held to an id's rule, as `Field` and `OptionGroup` do (decision 10);
    - reading a `DataAttribute`'s name: a part refuses a page's `data-*` of the kit's (`ConsoleBtn`'s `data-variant`,
      `ConsoleMessage`'s `data-state`) by rendering the page's dataset and finding ` data-<name>="`, which a value
      cannot hold, its `"` escaped (`CallSite.requirePageData`).
    `Raw` is in two places of the library, both `ConsoleChart`'s, each with its reason: the grid and the plot's
    `preserveAspectRatio`. The bars are typed, each element naming the bar's line, but inside that `Raw` the page
    check does not walk them.

17. **The console set.** ciderui's `go/console`, each part a value as the site set's (decisions 4–11), and Swift's
    choice where Go checks at run time: a role's color is `ConsoleColor`, optional where neutral is one (a badge),
    required where it is not (a banner, a status: ciderui's panic on none does not compile); what a button does is
    `ConsoleBtnAction`, `.command(_:for:)` the `command`/`commandfor` that opens a dialog with no script; a field's
    control is `ConsoleControl` (`.input`, `.textarea`, `.select`), so no element brings an id or a type the field
    writes; an empty state's size is `ConsoleEmptySize`, required. "One at least" is a first and the rest (`action:`,
    `section:`, `item:`, `column:`, `tab:`); an accessible name is a required `String` that traps when empty. Two
    sidebar items or two tabs of one href trap naming both places, as both would be marked current. A table's rows are
    `ConsoleTableRow(cells:)`, `nil` a cell of nothing (ciderui's `—`, `data-empty`), and a row of another number of
    cells than columns traps on the row's own line; `row(_:)` writes one row as the table does, for a swap. A
    sidebar item's icon is a Lucide function uncalled (`Lucide.bell`, `Lucide.Icon`), which the menu calls with its
    own class. The sidebar's id is the kit's (`cui-console-sidebar`), as a page has one; a dialog's and a field's ids
    extend the page's name. `ConsoleContent` keeps its sidebar, from which `ConsolePage` writes the title ciderui
    decision 57 asks ("Jobs - Acme"). The chart's plot and bars are values a page describes (`ConsoleChartPlot`,
    `ConsoleChartBar`: their geometry and classes, no paint), so ciderui's nine unset `Mark` fields are no parameters.

## Built so far

The site set, the console set and Lucide: `CiderSite`'s 13 parts (ciderui's `go/site`, `Skip` internal as ciderui's
skip link is the global nav's) and `Page`; `CiderConsole`'s 23 parts and `ConsolePage` (ciderui's `go/console`, its
skip link and icon buttons internal); `CiderIcons`' 1,903 icons. Every example ciderui's Go tests render (27 site, 38
console) is equal by decision 3 (`empty/large` by its polyline's reading), 15 and 23 byte for byte, and passes the
page check as a fragment. Each Go runtime check has its row in `docs/comparison.md`: the site's 35, 15 held at compile
time, 18 by a trap, 1 by the page check, 1 gone; the console's 66, 25 at compile time, 39 by a trap, 1 by the page
check, 1 gone (49 snippets in `Tests/CompileFail`). Not built: the stylesheets and fonts ciderui's module serves;
ciderui's `CheckMarkup` kit rules over a site's own markup (its classes, the `data-*` and `aria-*` values they read),
which the parts' own markup cannot break.
