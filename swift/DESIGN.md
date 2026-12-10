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

1. **Modules.** `CiderSite`, the site set (apple.com's parts, ciderui's `go/site`); `CiderConsole`, the console set (App
   Store Connect's, ciderui's `go/console`, decision 17); `CiderIcons`, Lucide (decision 12); `CiderKit`, what the sets
   share: `CallSite` and the trap rules both sets apply (decision 9), `package` access and no product, so the sets read
   it and a site cannot. TypedHTML is the one outside dependency, by the local path `../swift-typed-html` until
   TypedHTML is pushed, then by its URL and a version. `CiderSite` does not depend on `CiderIcons`: its own glyphs are
   ciderui's `go/internal/glyph`, and a page passes a Lucide icon where a part takes one. `CiderConsole` does, as
   ciderui's console draws Lucide's glyphs (a banner's, a checkbox's, the sidebar's buttons). The example tests' shared
   reading of ciderui's files and the equality of decision 3 are `Tests/ExampleSupport`, a target of the tests alone.

2. **ciderui's examples are the contract.** For every example ciderui's Go tests render (`example.Check` in
   `go/site/*_test.go`), the Swift part given the same inputs writes that file's markup (decision 3). The examples are
   what ciderui's CSS and its browser tests in Chromium, Firefox and Safari measure, so equal markup inherits that
   verification. The tests read the files from the checkout beside this package (`../ciderui`), failing with a message
   that says so when it is absent; they were checked against ciderui commit `5639a1f8` (2026-12-10). Each site example
   is held but the footer's directory and the list, which ciderui's Zola theme writes alone, no Go part (ciderui
   decisions 47 and 76). Each console example its Go tests render is held (the header's cut from the content's and the
   section's markup, as ciderui's test cuts them); the others (the menu, the page, the sidebar's open button, the skip
   link, the table's selected row and its table, whose cells are held, and the many tabs) are read by ciderui's browser
   tests alone. A test of each set fails when a new example appears unheld.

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
   through TypedHTML's `Class.name` (its decision 39). ARIA and `data-*` are not joined: a part that writes them takes
   none of the page's but a typed form a site needs (decisions 19 and 20), so the two cannot meet. A page attribute a
   part does not take yet is added with the site that needs it (ciderui decision 69's measure), as a parameter, never
   as an element to decorate. A part's name is decision 22's.

5. **The element a choice decides is an enum case, chosen at run time.** A pill is a link or a button, a message a
   line or blocks. A part's content is a list, `[any Flow]` or `[any Phrasing]` (TypedHTML decision 9), so a part
   returns the element its input decides: `PillButton` takes `action: PillButton.Action`, `.link(_:)` writing
   `<a href>`, `.button(disabled:)` and `.submit(disabled:)` a `<button>` of that type, so a disabled link does not
   compile, where ciderui's `Btn[thtml.A]` keeps a link's attributes apart by its generic; `Message` takes
   `content: Message.Content`, `.line(_:)` (`<p>`, phrasing) or `.blocks(_:)` (`<div>`, flow).

6. **A part that writes siblings is a part like any other.** A field is its `div`, then its help and error `<p>`s;
   the global nav its skip link, then its `<nav>`. Their content is a list of different elements, written in order and
   walked by TypedHTML's page check, so a reference from outside to an id inside one is found and the check judges
   their insides in a site's page as in the tests.

7. **The kit's names are in one file of each set.** Every class a set writes and the ids it names by itself (`cui-` on
   both, ciderui's rule) are internal constants in its `Kit.swift` (`Sources/CiderSite/`, `Sources/CiderConsole/`), so a
   site cannot name one; the source rules (decision 13) refuse a string holding `cui-` in any other file of a library
   module. Two lists are vocabulary a page puts on its own elements, public: `TypeStyle`, the type ladder, a rung on any
   element (ciderui decision 72: its number is a size, not a heading's level), and `Scheme`, `cui-dark` and `cui-light`
   on any element (ciderui rule 11), which ciderui's Go module has no constant for: a Go site cannot write `cui-dark`,
   as thtml's analyzer refuses a `cui-` literal outside ciderui. Tests hold `TypeStyle` to type.css's `@utility` rungs
   in order and each class of `Kit` and `Scheme` to a selector of ciderui's stylesheets. What the kit cannot hold,
   unlike ciderui's analyzer: a site writing a `cui-` literal into a TypedHTML element of its own
   (`Div(class: ["cui-btn"])`), which no part sees; a source rule of the site's own would. A `cui-` class given to a
   part traps (decision 4). The console's vocabulary is `ConsoleTypeStyle`, held to console-page.css's `@utility` rungs;
   its `ConsoleScheme` (`.light`) is the page's `scheme:` alone, its class internal, as ciderui's console writes it only
   on `<html>`.

8. **A choice is a type, and the default writes nothing.** A variant is an enum of the values that write an attribute,
   `nil` the default the stylesheet draws without one: `PillButton.Variant?` (`.secondary`, `.secondaryNeutral`; nil
   the primary pill), `PillButton.Size?` (`.large`; nil medium), so there is one way to write the default; `.primary`
   and `.medium` are unavailable members saying so. `TextField.Kind` is the three text fields apple.com draws.
   ciderui's `Error` and `Invalid`, where an error implies the invalid edge, are one `TextField.Validity?`: `.invalid`
   or `.error(words)`. A global nav link is a page or a POST, `GlobalNav.Action`. "One at least" is a first and the
   rest (`link:otherLinks:`, as TypedHTML's `DlGroup`). Words a part requires are `Words` (decision 18).

9. **What no type holds traps where the part is written.** Each part's init ends with
   `fileID: StaticString = #fileID, line: UInt = #line` (before a trailing closure: `ConsoleTableColumn`'s `cell`),
   builds its elements and traps there, not at render (TypedHTML's check of a page's `Class` among them), through
   `precondition(_:_:file:line:)`, so the line starts with the site's place. What still traps, each by one rule of the
   kit's: a URL the kit draws a link to, empty (the nav's home and links, a page's stylesheet, the console's back,
   sidebar items and tabs); a page's class of the kit's (decision 4); two sidebar items or two tabs of one href
   (decision 17); a page's script data of a button's own name (decision 20). TypedHTML's own traps on a value a part
   passes it (empty `Words`, decision 18; a page's `lang`; an `ID` a part writes or extends and a `FormName`, decision
   10) name the same line, as the part passes it its call site (decision 11). Data never traps (ciderui decision 74): a
   dialog's or a section's title, a term, a detail, a message, an option's value or title, how many items, a stored
   choice no option has, each a `String` that renders whatever it is, empty in its element; a collection of none writes
   nothing but `DescriptionList` and the console table's body, which write their element empty, its id kept. Each rule
   is an exit test asserting the line and the words; empty `Words` one test a set for the parts' `Words` (the element a
   part writes them in checks them, whichever part) and one each for a `String` written as `Words` (decision 16).

10. **Ids extend the page's, and a name is TypedHTML's `FormName`.** A text field's input's id is the page's `ID`
    (`TextField(id:)`) and its name `FormName(id)` (TypedHTML decision 43), so the page spells the one value its
    `Label(for:)` and references take; its lines' ids `<id>-prefix`, `<id>-help`, `<id>-error`. An option group's `name`
    is an `ID` too: its radios' name `FormName(name)`, their ids `<name>-<place>` from 0, so two options of one value,
    or of none, still differ. A console dialog's and field's ids are the page's `ID` (`ConsoleDialog(id:)`,
    `ConsoleField(id:)`), and their lines' `<id>-title`, `<id>-body`, `<id>-error`. Each is derived by TypedHTML's
    `ID.extended(by:)` (its decision 39), which traps on the part's line when the page's id is no id's one token, and a
    `FormName` traps there when empty or `isindex`, so the kit has no id or name rule of its own. The site set's two
    derive the name from the id, as each of ciderui's site examples writes one value as both; the console's take the
    page's `FormName` apart from the id: `ConsoleField(name:)` optional, as most of ciderui's console fields submit
    none, and `ConsoleCheckbox(name:)` required, as checkboxes of one name are many, each with no id (totality's album
    picker). The ids the kit names by itself start `cui-` (`cui-globalnav-menu`, as a page has one nav;
    `cui-globalnav-post-<n>`, the hidden form of the nav's nth link, counted from 1).

11. **The site's line in every element a part builds.** A part passes its call site to each element, `ARIA` and
    `DataAttribute` it makes, so a refusal of TypedHTML's page check inside a part names the line that wrote the part,
    not the kit's (`aRefusalInsideAPartNamesTheSitesLine`).

12. **Lucide, generated, typed.** `spec/lucide/` pins lucide-static 1.61.0's `icon-nodes.json`, copied from the tarball
    ciderui pins (its sha256 in `spec/lucide/versions`), with its license; `swift run generate` writes
    `Sources/CiderIcons/Lucide.generated.swift`, every icon of the package (its alias files left out as ciderui leaves
    them, ciderui decision 17), each a function `Lucide.<name>(class:)` in lowerCamelCase, a Swift keyword's in
    backquotes (`` Lucide.`repeat`() ``), and a test holds the file to what the generator writes. An icon is a TypedHTML
    `SVG`, 1em square (`SVGLength.em`), Lucide's own elements kept (polylines, polygons and ellipses, which ciderui
    draws as paths, thtml having none), so it takes a page's class (ciderui decision 17's `inline`, a size or a stroke
    utility), the page check sees inside it, and its elements name the line that wrote the icon. The generator writes
    each shape with TypedHTML's arguments in its init's order and refuses a name a Swift identifier cannot carry, two
    names of one identifier, an element outside TypedHTML's SVG subset, an attribute it does not type, and a value its
    type cannot take (a number not a plain decimal, a string holding a quote, a backslash or `#`, a paint but
    `currentColor` and `none`); Lucide's `.5` is written `0.5`, the same number; a `line`'s ends are TypedHTML's
    `SVGLength`, written `.number(_:)`. The field's alert glyph, 1.171em by 0.995em, is a typed `SVG` too. An icon is a
    function, not a `static let`, as a value could not take the page's class and the caller's line.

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
    writing the icon in `alpine:3`. So a site's release build passes
    `-Xswiftc -Xfrontend -Xswiftc -internalize-at-link`, and on Linux `-Xswiftc -Xfrontend -Xswiftc -function-sections`
    too, to carry only the icons it uses; the flags are a build's, not this package's (an unsafe-flags setting is
    refused in a package used by URL, and `-internalize-at-link` is safe only where the whole program is one link, as a
    site's executable is).

13. **A value never changes, and a part reads nothing but its inputs** (TypedHTML decision 35). Every public type is a
    struct or an enum and `Sendable` (the compiler's ExplicitSendable warning an error for the library);
    `Tests/SourceRulesTests`, TypedHTML's copied, reads every file of the library modules and refuses a stored `var`,
    `@unchecked`, `nonisolated(unsafe)`, a public class, an impure name (a clock, randomness, the file system, the
    network, the environment; a declaration of the name, Lucide's `shuffle`, is not a use), a parameter defaulted to
    `.none` (TypedHTML decision 37), an import but TypedHTML, CiderKit and CiderIcons (no Foundation), and decision 7's
    `cui-` outside Kit.swift. Its lexer now keeps a string literal's text, which decision 7's rule reads. Each rule is
    seen refusing a planted line.

14. **The page.** `Page(lang:title:stylesheet:head:children:)` is ciderui's `site.Page`: its `document` is a TypedHTML
    `Document` with the viewport, the title, the set's stylesheet and the page's own head after it, built in the init,
    so `lang`, a TypedHTML `LanguageTag`, is checked there and an empty or malformed tag traps on the page's line.
    ciderui's Go module serves its stylesheets (ciderui decision 34); this package does not carry them yet, so the site
    passes the URL it serves `dist/site.css` at. ciderui's page runs its `CheckMarkup` on itself under `go test`; a
    Swift library cannot tell a test run without reading the environment (decision 13), so a site's test calls
    `document.check()`.

15. **Linux is proven by the gate** (TypedHTML decision 34): `scripts/linux.sh` cross-compiles `CiderSite`,
    `CiderConsole` and `CiderIcons` for `x86_64` and `aarch64` with the Static Linux SDK, then runs the suite in
    `swift:6.4.2`, with this checkout and TypedHTML's copied in and ciderui's mounted read-only.

16. **What TypedHTML lacked**, each listed with its need, not added there (TypedHTML decision 38). Answered by TypedHTML
    b77092c (its decisions 9, 19, 20, 30 and 39), which this package adopted:
    - an `SVG` `width` and `height` as a length (`1em`): `SVGLength.em`; every Lucide icon and the field's alert glyph
      are typed (decision 12);
    - a node holding siblings of different elements that the page check walks: a part's content is a list, so
      `TextField` and `GlobalNav` are parts (decision 6), and `PillButton` and `Message` choose their element at run
      time with no type parameter (decision 5);
    - a `dl`'s groups each in a `<div>`: `Dl(groups: .divs([DlDiv]))`, which `DescriptionList` writes;
    - reading a `Class`'s value: `Class.name`, so a part refuses a page's `cui-` class (decision 4);
    - a `Document` refusing an empty `lang`: `LanguageTag` traps where `Document` takes it (decision 14).
    Answered by TypedHTML 7a5ff20 and 2d6764f (its decisions 30, 39 and 41), the console set's lacks, adopted here:
    - an SVG `preserveAspectRatio`: `SVG(preserveAspectRatio: .noAlignment)` writes the chart's plot;
    - a `Line`'s coordinate as a percentage: `SVGLength.percent`, so the chart's grid is typed `Line`s; Lucide's lines
      are `SVGLength.number` too (decision 12's generator);
    - extending an `ID`: `ID.extended(by:)`, so the console's dialog and field take the page's `ID` (decision 10);
    - text is a `String` (TypedHTML decision 41): every `Text(x)` is `x`.
    Answered by TypedHTML 02d883a (its decisions 39, 42, 43 and 44), adopted here:
    - a text that is never empty: TypedHTML's `Words`, which every part takes for the words it requires, so the kit's
      own and the one function that read it went (decision 18);
    - a form control's name from the page's id: `FormName(id)`, so `TextField` and `OptionGroup` take the page's `ID`
      (decision 10);
    - a rule of the kit's in the page check: answered no, as a rule over one part's arguments is that part's init's,
      which runs at every render and names the same line; the two-href rule is there already (decision 17).
    Still lacking, each worked around here:
    - reading a `DataAttribute`'s name: a part cannot tell a page's `data-*` from its own, so it takes none but a typed
      `ConsoleButton.ScriptData`, whose own init reads its name (decision 20);
    - reading the text of `Words`, or `Words` built of `Words`: `ConsoleTableColumn`'s label, which each stacked cell
      repeats in its `data-label`, and `ConsoleContent`'s title and `ConsoleSidebar`'s wordmark, which `ConsolePage`
      joins in its `<title>` ("Jobs - Acme", ciderui decision 57), are `String`s each part writes as `Words`
      (`"\(title)"`), so an empty one traps on the part's line, but a `String` variable compiles where the other words a
      part requires do not; with a public text (as `Class.name`) or an interpolation of `Words`, they become `Words`;
    - `autocorrect`, which TypedHTML does not type (its decision 24): `TextField` takes `attributes:`, TypedHTML's
      escape hatch for an attribute it has no parameter for, so totality's serial number field writes
      `autocorrect="off"` beside the typed `spellcheck:` and `autocapitalize:`.
    `Raw` is in no library file; the tests pass two prose examples' markdown and the console's header examples, cut from
    a part's markup, through it.

17. **The console set.** ciderui's `go/console`, each part a value as the site set's (decisions 4–11), and Swift's
    choice where Go checks at run time: a role's color is `ConsoleColor`, optional where neutral is one (a badge),
    required where it is not (a banner, a status: ciderui's panic on none does not compile); what a button does is
    `ConsoleButton.Action`, `.command(_:for:)` the `command`/`commandfor` that opens a dialog with no script; a button's
    words are `Words`, or, written by the page's script, none, by an init with no `label:` that requires the `id:` the
    script finds it by, so ciderui's panic on neither does not compile; a field's control is `ConsoleField.Control`
    (`.input`, `.textarea`, `.select`), so no element brings an id or a type the field writes; an empty state's size is
    `ConsoleEmptyState.Size`, required. "One at least" is a first and the rest (`action:`, `section:`, `item:`,
    `column:`, `tab:`). A table is columns over the page's records (decision 21). A sidebar item's icon is a Lucide
    function uncalled (`Lucide.bell`, `Lucide.Icon`), which the menu calls with its own class. The sidebar's id is the
    kit's (`cui-console-sidebar`), as a page has one; a dialog's and a field's ids are the page's (decision 10).
    `ConsoleContent` keeps its sidebar, from which `ConsolePage` writes the title ciderui decision 57 asks ("Jobs -
    Acme"). The chart's plot and bars are values a page describes (`ConsoleChart.Plot`, `ConsoleChart.Bar`: their
    geometry and classes, no paint), so ciderui's nine unset `Mark` fields are no parameters. Two sidebar items or two
    tabs of one href trap naming both places, as both would be marked current: a keyed shape was weighed and not taken,
    as the items are a site's records (the sidebar's projects), so no type the kit offers keeps their hrefs apart, an
    enum of tabs would move the request-to-tab match into every site, and marking the first of two would hide the
    duplicate; the page check takes no kit's rules (TypedHTML decision 44, decision 16).

18. **Words a part requires are TypedHTML's `Words`.** ciderui's Go checks each required string field by its own
    `need.Field`. In Swift the parameter's type says which text must not be empty: TypedHTML's `Words` (its decision
    42), made from a literal, interpolated or not, as its `ID` is, so a `String` variable does not stand for one
    (`words-from-string`) and a site that knows its text is never empty writes `"\(text)"`. Text a part writes whatever
    it is (ciderui decision 74's data: a term, a cell, a badge's label) stays `String`. A part hands its `Words` to the
    element that writes them, with its call site, so that element's init traps on the part's line, or on the line of the
    value that holds them (a `GlobalNav.Link`, a `ConsoleChart.Scale`), when they are empty or whitespace alone; the
    message is TypedHTML's, naming no parameter, as the line does. Three are `String`s written as `Words` until
    TypedHTML's can be read (decision 16). An empty literal is not refused at compile time: that needs a macro, which
    swift-syntax would bring (TypedHTML decisions 35 and 40).

19. **A part that wires ARIA takes none of the page's.** `TextField` sets `aria-describedby` and `aria-invalid`,
    `ConsoleField` the same, `ConsoleDialog` `aria-labelledby` and `aria-describedby`; none takes `aria:`, so a page's
    ARIA cannot set what it wires, and that does not compile (`text-field-aria`, `console-field-aria`,
    `console-dialog-aria`). The other properties were weighed: the one ARIA a consumer of ciderui sets on a field is
    totality's `aria-autocomplete="none"`, WAI-ARIA's default, which TypedHTML writes as absence (its decision 23), and
    none sets one on a dialog, so a property comes back as a parameter of its own with the site that needs it (decision
    4). ciderui's `TestFieldKeepsThePagesOtherARIA` and `TestDialogKeepsThePagesOtherARIA` are not ported. The parts
    that write no ARIA (`PillButton`, `ConsoleButton`, `ConsoleCheckbox`) take TypedHTML's whole `ARIA`, as nothing can
    conflict.

20. **A page's `data-*` on a part is its script's, typed.** A part that writes `data-*` takes no `dataset:` (a site
    pill, messages: `pill-dataset`, `message-dataset`, `console-message-dataset`, `console-button-dataset`). One need
    was found: totality's admin writes `data-confirm-action`, `-detail` and `-color` on its console buttons, which its
    script reads to fill the one confirmation dialog. So `ConsoleButton` takes `scriptData: [ConsoleButton.ScriptData]`,
    each `ScriptData(name:value:)` a TypedHTML `DataAttribute` whose name the kit reads (TypedHTML's is unreadable,
    decision 16) and refuses on that value's own line when it is one the button writes (`variant`, `color`, `size`),
    whether it writes it this time or not, as ciderui's `attr.Dataset` does; written after the button's own. A message's
    page data (ciderui's `TestMessageKeepsThePagesDataBesideItsState`, `data-form`) has no consumer: a script finds a
    message by its `id`.

21. **A table is columns over the page's records.** `ConsoleTable<Row>(column:otherColumns:rows:body:)` takes the
    records (`rows: [Row]`, any type) and its columns, each a `ConsoleTableColumn<Row>(label:figure:cell:)` whose `cell`
    closure writes its cell of a record, `nil` a cell of nothing (ciderui's `—` and `data-empty`). A row of another
    number of cells than columns, which ciderui panics on, has no spelling, and a column of another record type does not
    compile (`console-table-column-of-another-row`). `row(_:)` writes one record's row as the table does, for a swap. A
    cell's elements name its column's line; its `<tr>` the table's, or `row(_:)`'s caller's. The table keeps its columns
    (`@Sendable` closures) for `row(_:)`, not its records, so `Row` need not be `Sendable`. A closure returning
    `String?` maps `nil` to the empty cell (Swift converts the optional, seen in a test).

22. **Names follow the Swift API Design Guidelines.** Where Go's names abbreviated, prefixed to dodge a clash or named
    an adjective, a part takes the name its role reads by, and what belongs to one part is nested in it
    (`Accordion.Item`, `GlobalNav.Link`, `OptionGroup.Option`, `ConsoleSidebar.Section`, `ConsoleChart.Scale`), so a
    nested name may repeat a TypedHTML element's (`Link`, `Option`, `Section`) inside its part without clashing. The
    site set: ciderui's `site.Btn` is `PillButton` (apple.com's pill; `Button` is TypedHTML's element), `site.Field`
    `TextField` (it draws text fields alone), `site.Dl` `DescriptionList` (HTML's name for `dl`), `site.Footer`
    `GlobalFooter` (apple.com's global footer, the global nav's counterpart), `site.Link` `TextLink` (a link in running
    text). The console set keeps the set's name before each part (`ConsoleButton`), a test holding it over the module's
    public types: as the set's name, not a dodge, since without it six of its parts would clash with TypedHTML
    (`Button`, `Code`, `Dialog`, `Section`, `Table`, `Link`) and four with the site set's in a file importing both
    (`DescriptionList`, `Message`, `Page`, `Prose`), and one rule for the whole set is one an agent predicts; ciderui's
    abbreviations and adjectives are not kept (`ConsoleBtn` is `ConsoleButton`, `ConsoleDl` `ConsoleDescriptionList`,
    `ConsoleEmpty` `ConsoleEmptyState`). A generic part's own types stay beside it (`ConsoleTableColumn<Row>`,
    `ConsoleTableBody`, `ConsoleTableCell`), as a type nested in `ConsoleTable<Row>` would need its row type where
    nothing gives it (a cell built in a column's closure).

23. **`typedhtml-lint` in the gate** (TypedHTML decision 40): `scripts/gate.sh` runs
    `swift run typedhtml-lint Sources Tests`, so no body of the library or the tests builds over 100 elements.

24. **A document's names and counts are checked by a program.** `Tests/SourceRulesTests/DocTests.swift` reads DESIGN.md
    and docs/comparison.md. Each name in backquotes exists in the code it cites: a table's Go column in ciderui's Go
    beside this package, its other columns in this package's Swift (its sources, tests and manifest) or TypedHTML's
    library, prose in either; a function, an init or a case cited with labels has a declaration taking them in their
    order (those it leaves out defaulted or not); a span that is no name (a class, an attribute, markup, a path, a Go
    composite) is not read. docs/comparison.md's counts are its rows' tallies, and its trap sites the parts' calls of
    each rule. Decision 22's rule is a test too: every public type `CiderConsole` declares at file scope starts with the
    set's name. Each is seen failing on a planted name.

## Built so far

The site set, the console set and Lucide: `CiderSite`'s parts (ciderui's `go/site`, `Skip` internal as ciderui's
skip link is the global nav's) and `Page`; `CiderConsole`'s parts and `ConsolePage` (ciderui's `go/console`, its skip
link and icon buttons internal); `CiderIcons`' icons. Every example ciderui's Go tests render is equal by decision 3
(`empty/large` by its polyline's reading) and passes the page check as a fragment. The API was redesigned from Go's
shapes to Swift's (decisions 18–22): each Go runtime check has its row in `docs/comparison.md`, with the
`Tests/CompileFail` snippet that holds a refusal; the traps come from four rules of the kit's (an empty URL, a kit's
class, two items of one href, a button's own data name) and TypedHTML's `Words`, `ID`, `FormName` and `LanguageTag`.
`Raw` is in no library file. Not built: the stylesheets and fonts ciderui's module serves; ciderui's `CheckMarkup` kit
rules over a site's own markup (its classes, the `data-*` and `aria-*` values they read), which the parts' own markup
cannot break.
