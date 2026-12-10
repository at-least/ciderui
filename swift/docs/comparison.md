# ciderui's Go checks and where the Swift design catches them

For agents. ciderui's Go parts (`go/site`, `go/console`, at ciderui `5639a1f8`) check at run time what Go's types cannot
hold: each `need.*`, `attr.Dataset` and `panic` of a part, the document's, the `CheckMarkup` run and `ciderui check`'s
`cui-` rule. This file maps each to where the Swift design catches it, after the redesign from Go's shapes to Swift's
(DESIGN.md decisions 18–22), then compares what each language's API can say.

Where a check went:

- **compile**: the compiler refuses the wrong call; a `Tests/CompileFail` snippet holds the refusal (named in the row).
- **by construction**: the wrong state has no spelling, so there is nothing to refuse (no parameter, no list to
  miscount).
- **runtime**: the part's init traps on the site's line (decision 9); an exit test in
  `Tests/Cider{Site,Console}Tests/PreconditionTests.swift` holds each rule. "Words" is one rule (decision 18), "URL"
  one, "ID" and "lang" TypedHTML's own.
- **check()**: TypedHTML's page check, in a site's test.
- **gone**: no longer a check, with why.

## Counts

| | compile | by construction | runtime | check() | gone | total |
|---|---|---|---|---|---|---|
| site, before | 14 | 1 | 18 | 1 | 1 | 35 |
| site, after | 16 | 1 | 16 | 1 | 1 | 35 |
| console, before | 16 | 9 | 39 | 1 | 1 | 66 |
| console, after | 23 | 10 | 31 | 1 | 1 | 66 |
| both, before | 30 | 10 | 57 | 2 | 2 | 101 |
| both, after | 39 | 11 | 47 | 2 | 2 | 101 |

"Before" re-sorts the earlier table's rows into these five places: its "compile" rows held by no snippet ("no
parameter to misuse") are by construction.

The 47 runtime rows after, by rule: Words 27 (an empty literal; a `String` variable does not compile), URL 8, TypedHTML's
`ID` 4 (a name or id that is no one token), a page's class of the kit's 2, two items of one href 2, a button's script
data of its own name 2, TypedHTML's `LanguageTag` 2.

Trap sites, the calls in the library's parts that can trap on the site's line:

| | before | after |
|---|---|---|
| empty words | 27 `requireWords`, 1 `require` (a button of no label and no id) | 28 `text(of:)`, one rule and one message |
| empty URL | 8 | 8 |
| a page's class of the kit's | 16 | 16 |
| an id from a name | 4 `requireIDName` | 7 TypedHTML `ID.extended(by:)` (TypedHTML's rule, the kit's gone) |
| a page's `data-*` of the kit's | 2 `requirePageData` (rendered the dataset, searched its markup) | 1, `ConsoleButton.ScriptData`'s init, reading the name it is given |
| two items of one href | 2 | 2 |
| a row's cell count | 2 | 0 (by construction) |
| a page's ARIA set by the part too | 3 `ARIA.joined(with:)` | 0 (compile) |
| all | 65 | 55 of the kit's and 7 of TypedHTML's |

Distinct rules of the kit's that trap: 8 before (empty words, each field its own message; empty URL; kit class; id
name; page data; two hrefs; cell count; label or id), 5 after (Words, URL, kit class, two hrefs, script data).

The former exit tests (19 site, 39 console; now 9 and 14): each became one of

- an exit test of the same rule (site 9, console 13; the console's data one now `ScriptData`'s);
- deleted, the Words rule held by one exit test a set as no part reads `Words` but through `CallSite.text(of:_:)`
  (site 8: a field's label, the footer's copyright, the nav's five words, a nav link's label; console 18: the chart's
  label, scale and axis (5), the back's label, the disclosure's and the empty state's titles, a field's label, the
  sidebar's five words, an item's label, the tabs' label, a tab's label, a column's label); the site's `Btn` label test
  became that rule's test (counted above), the console's is new, `aButtonOfEmptyWordsTraps`;
- a compile-fail snippet (site 2: a field's own `describedby` and `invalid`, `text-field-aria`; console 8: a button of
  no label and no id, `console-button-without-label-or-id`; a dialog's `labelledby` and `describedby`,
  `console-dialog-aria`; a field's `describedby` and `invalid`, `console-field-aria`; a message's `data-state`,
  `console-message-dataset`; a row's cell count and a row written alone, `console-table-row` and
  `console-table-column-of-another-row`).

`aBtnKeepsAPageValueThatSpellsTheKitsAttribute` (not a trap) is deleted: it held the markup search that `ScriptData`
replaced.

## The site set's checks

| # | Go | Swift | Where |
|---|---|---|---|
| 1 | `need.Field("site.Btn", "a Label")` | `PillButton(label: Words)`; `""` traps; a `String` variable does not compile (`words-from-string`) | runtime (Words) |
| 2 | `need.Unset` `Btn[thtml.A]` `Element.Children` | no `children:`: the pill builds its `<a>` (`pill-link-children`) | compile |
| 3 | `need.Unset` `Btn[thtml.Button]` `Element.Children` | the same for its `<button>` (`pill-button-children`) | compile |
| 4 | `attr.Dataset("site.Btn", …)` on the page's `data-variant`, `data-size` | no `dataset:`; `PillButton.Variant?`, `.Size?` (`pill-dataset`, `pill-primary-variant`, `pill-medium-size`) | compile |
| 5 | `need.Unset("site.Dl", "Element", "Children")` | `DescriptionList(items:)` builds its rows (`description-list-children`) | compile |
| 6 | `need.Field("site.Field.Input", "a Name")` | `TextField(name:)` required; its id is the name, so `""` or whitespace traps in TypedHTML's `ID` rule where the input takes it | runtime (ID) |
| 7 | `need.Field("site.Field", "a Label")` | `label: Words` | runtime (Words) |
| 8 | `need.Unset` Field `Input.Type` | `type: TextField.Kind` (`text-field-type`) | compile |
| 9 | `need.Unset` Field `Input.ID` | no `id:` (`text-field-id`) | compile |
| 10 | `need.Unset` Field `Input.Placeholder` | no `placeholder:` (`text-field-placeholder`) | compile |
| 11 | `need.Unset` Field `Input.ARIA.Describedby` | no `aria:` (decision 19; `text-field-aria`) | compile |
| 12 | `need.Unset` Field `Input.ARIA.Invalid` | the same; `validity: TextField.Validity?` writes it (`text-field-error-and-invalid`) | compile |
| 13 | `need.Field("site.Footer", "a Copyright")` | `GlobalFooter(copyright: Words)` | runtime (Words) |
| 14 | `need.Field("site.GlobalNav", "a Home")` | `home: URLValue`; `""` traps | runtime (URL) |
| 15 | `need.Field("site.GlobalNav", "a Wordmark")` | `wordmark: Words` | runtime (Words) |
| 16 | `need.Some("site.GlobalNav", "Links")` | `link:` required, `otherLinks:` the rest (`globalnav-without-links`) | compile |
| 17 | `need.Field("site.GlobalNav", "an AriaLabel")` | `ariaLabel: Words` | runtime (Words) |
| 18 | `need.Field("site.GlobalNav", "a SkipLabel")` | `skipLabel: Words` | runtime (Words) |
| 19 | `need.Field("site.GlobalNav", "an OpenAriaLabel")` | `openAriaLabel: Words` | runtime (Words) |
| 20 | `need.Field("site.GlobalNav", "a CloseAriaLabel")` | `closeAriaLabel: Words` | runtime (Words) |
| 21 | `need.Field("site.GlobalNav.Links[i]", "a Label")` | `GlobalNav.Link(label: Words)`, trapping on the link's own line | runtime (Words) |
| 22 | `need.Field("site.GlobalNav.Links[i]", "an Href")` | `action: .link(_:)` or `.post(_:)`; `""` traps on the link's line | runtime (URL) |
| 23 | `need.Unset("site.Message", "Element", "Role")`, a line | no `role:`: `error:` decides it (`message-role`) | compile |
| 24 | the same, blocks | the same init, `.blocks(_:)` | compile |
| 25 | `attr.Dataset("site.Message", …)` on the page's `data-state` | no `dataset:` (`message-dataset`) | compile |
| 26 | `need.Field("site.OptionGroup.Input", "a Name")` | `OptionGroup(name:)`; the radios' ids extend it by `ID.extended(by:)`, trapping on the group's line | runtime (ID) |
| 27 | `need.Unset` OptionGroup `Input.Type` | no `type:` (`option-type`) | compile |
| 28 | `need.Unset` OptionGroup `Input.ID` | no `id:` (`option-id`) | compile |
| 29 | `need.Unset` OptionGroup `Input.Value` | a radio's value is its `OptionGroup.Option(value:)`; no parameter for the input's | by construction |
| 30 | `need.Unset` OptionGroup `Input.Checked` | no `checked:`: `value:` decides it (`option-checked`) | compile |
| 31 | `need.Field(document.Page Owner, "a Lang")` | `Page(lang: LanguageTag)`: a `String` does not compile (`page-lang-from-string`); `""` traps where `Document` takes it | runtime (lang) |
| 32 | `need.Field(…, "a Stylesheet")` | `stylesheet: URLValue`; `""` traps | runtime (URL) |
| 33 | `site.Page` and `example.Render` panic under `go test` on `thtml.CheckPage`'s refusals | a site's test calls `page.document.check()`; every example is checked as a fragment | check() |
| 34 | the same on `CheckMarkup`'s kit rules | gone for a site's own markup: no part sees an element the site builds; the parts' own cannot break them (`Kit` internal, `kit-class`; its classes held to ciderui's stylesheets) | gone |
| 35 | `ciderui check` refuses a `cui-` literal outside ciderui | a part's `class:` holding the kit's class (but `TypeStyle`'s, `Scheme`'s) traps | runtime (kit class) |

## The console set's checks

| # | Go | Swift | Where |
|---|---|---|---|
| 1 | `ConsoleBanner` panics on no color | `color: ConsoleColor`, not optional (`console-banner-neutral`) | compile |
| 2 | `ConsoleStatus` panics on no color | the same (`console-status-neutral`) | compile |
| 3 | `need.Unset` Checkbox `Input.Type` | no `type:` (`console-checkbox-type`) | compile |
| 4 | `ConsoleBtn` panics on no Label and no Element ID | `ConsoleButton(label: Words, …)`, or, for a script's words, the init with no `label:` and a required `id: ID` (`console-button-without-label-or-id`); `""` traps by the Words rule | compile |
| 5 | `need.Unset` Btn `thtml.A` `Element.Children` | no `children:` (`console-button-children`) | compile |
| 6 | `need.Unset` Btn `thtml.Button` `Element.Children` | the same | compile |
| 7 | `attr.Dataset` on the page's `data-variant`, `data-color`, `data-size`, a link | no `dataset:` (`console-button-dataset`); a script's data is `ConsoleButton.ScriptData`, whose init traps on its own line on `variant`, `color` or `size` (decision 20) | runtime (script data) |
| 8 | the same, a button | the same | runtime (script data) |
| 9 | `need.Field` Content.Back "an Href" | `ConsoleContent.Back(href:)`; `""` traps on the back's line | runtime (URL) |
| 10 | `need.Field` Content.Back "a Label" | `label: Words` (`console-back-without-label`) | runtime (Words) |
| 11 | `need.Field` Dialog `Element` "an ID" | `ConsoleDialog(id: ID)` required (`console-dialog-without-id`, `console-dialog-id-from-string`); `""` or whitespace traps in `ID.extended(by:)` | runtime (ID) |
| 12 | `need.Some` Dialog `Actions` | `action:` required (`console-dialog-without-action`) | compile |
| 13 | `need.Unset` Dialog `ARIA.Labelledby` | no `aria:` (decision 19; `console-dialog-aria`) | compile |
| 14 | `need.Unset` Dialog `ARIA.Describedby` | the same | compile |
| 15 | `need.Unset` Dialog `Element.Children` | no element: `children:` is the body the part writes | by construction |
| 16 | `need.Field` Chart "an AriaLabel" | `ariaLabel: Words` | runtime (Words) |
| 17 | `need.Field` Chart.Axis "a Start" | `ConsoleChart.Axis(start: Words, end: Words)` (`console-chart-without-axis`) | runtime (Words) |
| 18 | `need.Field` Chart.Axis "an End" | the same | runtime (Words) |
| 19 | `need.Unset` Chart `Plot.Children` | `ConsoleChart.Plot` has no children (`console-chart-plot-children`) | compile |
| 20 | `need.Field` Chart.Scale "a Peak" | `ConsoleChart.Scale(peak: Words, half: Words)` | runtime (Words) |
| 21 | `need.Field` Chart.Scale "a Half" | the same (`console-chart-scale-without-half`) | runtime (Words) |
| 22 | `need.Unset` Chart.Bars[i] `Mark.Children` | `ConsoleChart.Bar` has no children | by construction |
| 23 | `need.Unset` Chart.Bars[i] `Mark.Fill` | no `fill:` (`console-chart-bar-fill`) | compile |
| 24–30 | `need.Unset` Chart.Bars[i] `Mark.FillOpacity`, `Stroke`, `StrokeWidth`, `StrokeOpacity`, `Opacity`, `VectorEffect`, `Style` | no such parameter: the paint is console-chart.css's | by construction (7) |
| 31 | `need.Field` Disclosure "a Title" | `title: Words` | runtime (Words) |
| 32 | `need.Field` Field "a Label" | `label: Words` | runtime (Words) |
| 33 | `need.Field` Field.Control "an ID" | `ConsoleField(id: ID)` required; `""` traps in TypedHTML's `ID` rule; `control: ConsoleField.Control` (`console-field-without-control`) | runtime (ID) |
| 34 | `need.Unset` Field `Control.ARIA.Describedby` | no `aria:` (`console-field-aria`) | compile |
| 35 | `need.Unset` Field `Control.ARIA.Invalid` | the same; `error:` implies it (`console-field-invalid`) | compile |
| 36 | `need.Field` Empty "a Size" | `size: ConsoleEmptyState.Size` (`console-empty-state-without-size`) | compile |
| 37 | `need.Field` Empty "a Title" | `title: Words` | runtime (Words) |
| 38 | `need.Unset` Message `Element.Role`, blocks | no `role:` (`console-message-role`) | compile |
| 39 | the same, a line | the same | compile |
| 40 | `attr.Dataset` Message on the page's `data-state`, blocks | no `dataset:` (`console-message-dataset`) | compile |
| 41 | the same, a line | the same | compile |
| 42 | `need.Field` Sidebar "an AriaLabel" | `ariaLabel: Words` | runtime (Words) |
| 43 | `need.Field` Sidebar "a Home" | `home: URLValue`; `""` traps | runtime (URL) |
| 44 | `need.Field` Sidebar "a Wordmark" | `wordmark: Words` | runtime (Words) |
| 45 | `need.Field` Sidebar "a SkipLabel" | `skipLabel: Words` | runtime (Words) |
| 46 | `need.Field` Sidebar "an OpenAriaLabel" | `openAriaLabel: Words` | runtime (Words) |
| 47 | `need.Field` Sidebar "a CloseAriaLabel" | `closeAriaLabel: Words` | runtime (Words) |
| 48 | `need.Some` Sidebar `Sections` | `section:` required (`console-sidebar-without-section`) | compile |
| 49 | `need.Some` Sidebar.Sections[i] `Items` | `ConsoleSidebar.Section(item:)` required (`console-sidebar-section-without-item`) | compile |
| 50 | `need.Field` Sidebar item "an Href" | `ConsoleSidebar.Item(href:)`; `""` traps on the item's line | runtime (URL) |
| 51 | `need.Field` Sidebar item "a Label" | `label: Words` | runtime (Words) |
| 52 | `ConsoleSidebar` panics on two items of one href | traps naming both places (a keyed shape weighed, decision 17) | runtime (two hrefs) |
| 53 | `need.Some` Table `Columns` | `column:` required (`console-table-without-column`) | compile |
| 54 | `need.Unset` Table `Body.Children` | `ConsoleTableBody` has no rows (`console-table-body-children`) | compile |
| 55 | `need.Field` Table.Columns[i] "a Label" | `ConsoleTableColumn(label: Words)` | runtime (Words) |
| 56 | `ConsoleTable` panics on a row of another number of cells | each column writes its cell of a record (decision 21): no row holds cells to miscount (`console-table-row`, `console-table-column-of-another-row`) | by construction |
| 57 | `need.Field` Tabs "an AriaLabel" | `ariaLabel: Words` | runtime (Words) |
| 58 | `need.Some` Tabs `Tabs` | `tab:` required (`console-tabs-without-tab`) | compile |
| 59 | `need.Field` Tabs[i] "a Label" | `ConsoleTabs.Tab(label: Words)` | runtime (Words) |
| 60 | `need.Field` Tabs[i] "an Href" | `href: URLValue`; `""` traps on the tab's line | runtime (URL) |
| 61 | `ConsoleTabs` panics on two tabs of one href | traps naming both places | runtime (two hrefs) |
| 62 | `need.Field(document.Page Owner, "a Lang")` | `ConsolePage(lang: LanguageTag)` (`console-page-lang-from-string`); `""` traps | runtime (lang) |
| 63 | `need.Field(…, "a Stylesheet")` | `stylesheet: URLValue`; `""` traps | runtime (URL) |
| 64 | `ConsolePage` and `example.Render` panic under `go test` on `thtml.CheckPage`'s refusals | `page.document.check()`; every example checked as a fragment | check() |
| 65 | the same on `CheckMarkup`'s kit rules | gone, as the site set's row 34 (`console-kit-class`, `console-scheme-class`) | gone |
| 66 | `ciderui check` refuses a `cui-` literal outside ciderui | a part's `class:` (a plot's, a bar's, a table body's) holding the kit's class (but `ConsoleTypeStyle`'s) traps | runtime (kit class) |

## Each part's API

| Go | Swift |
|---|---|
| `site.Accordion{Items}`, `AccordionItem` | `Accordion(items:)`, `Accordion.Item(title:children:)` |
| `site.Btn[E]{Element, Label, Icon, Variant, Size, FullWidth}` | `PillButton(label:action:icon:variant:size:fullWidth:id:class:aria:hx:)`, `.Action`, `.Variant?`, `.Size?` |
| `site.Dl{Element, Items}`, `DlItem` | `DescriptionList(items:id:class:)`, `DescriptionList.Item(term:details:)` |
| `site.Field{Type, Input, Label, Error, Invalid, Help, Prefix}` | `TextField(name:type:label:value:autocomplete:validity:help:prefix:disabled:required:pattern:inputmode:class:hx:)`, `.Kind`, `.Validity` |
| `site.Footer{Copyright, Href}` | `GlobalFooter(copyright:href:)` |
| `site.GlobalNav{…}`, `GlobalNavLink` | `GlobalNav(wordmark:home:link:otherLinks:ariaLabel:skipLabel:openAriaLabel:closeAriaLabel:)`, `GlobalNav.Link(label:action:)`, `GlobalNav.Action` |
| `site.Link{Element}` | `TextLink(href:id:class:children:)` |
| `site.Message[E]{Element, Error}` | `Message(content:error:id:class:)`, `Message.Content` |
| `site.OptionGroup{Input, Value, Options}`, `Option` | `OptionGroup(name:value:options:disabled:required:class:)`, `OptionGroup.Option(value:title:detail:)` |
| `site.Prose`, `site.Ribbon` | `Prose(children:)`, `Ribbon(children:)` |
| `site.Page{Lang, Title, Head, Children}` | `Page(lang:title:stylesheet:head:children:)` |
| `site.Type…` | `TypeStyle`; none in Go: `Scheme` |
| `ConsoleBadge`, `ConsoleBanner`, `ConsoleStatus` | `ConsoleBadge(label:color:)`, `ConsoleBanner(color:title:body:actions:)`, `ConsoleStatus(label:detail:color:)` |
| `ConsoleBtn[E]{Element, Label, Icon, Variant, Size, Destructive}` | `ConsoleButton(label:action:icon:variant:size:destructive:id:class:aria:hx:scriptData:)` and `ConsoleButton(action:…id:…)` for a script's words; `.Action`, `.Variant?`, `.Size?`, `.ScriptData` |
| `ConsoleCard`, `ConsoleCode`, `ConsoleLink`, `ConsoleProse` | `ConsoleCard(title:actions:children:)`, `ConsoleCode(id:class:children:)`, `ConsoleLink(href:id:class:children:)`, `ConsoleProse(children:)` |
| `ConsoleChart{AriaLabel, Scale, Empty, Axis, Plot, Bars}` | `ConsoleChart(ariaLabel:scale:empty:axis:plot:bars:)`, `.Scale`, `.Axis`, `.Plot`, `.Bar` |
| `ConsoleCheckbox{Input, Label}` | `ConsoleCheckbox(label:name:value:checked:disabled:required:id:class:aria:hx:)` |
| `ConsoleContent{Sidebar, Back, Title, Detail, Children}` | `ConsoleContent(sidebar:back:title:detail:children:)`, `ConsoleContent.Back(href:label:)` |
| `ConsoleDialog{Element, Title, Children, Actions}` | `ConsoleDialog(id:title:children:action:otherActions:class:hx:)` |
| `ConsoleDisclosure`, `ConsoleDl`, `ConsoleEmpty` | `ConsoleDisclosure(title:children:)`, `ConsoleDescriptionList(items:)` and `.Item`, `ConsoleEmptyState(size:title:detail:)` and `.Size` |
| `ConsoleField[C]{Label, Error, Control}` | `ConsoleField(label:error:id:control:name:disabled:required:class:hx:)`, `.Control`, `.InputKind` |
| `ConsoleList{Rows}`, `ConsoleListRow` | `ConsoleList(rows:)`, `ConsoleList.Row(title:detail:children:)` |
| `ConsoleMessage[E]{Element, Error}` | `ConsoleMessage(content:error:id:class:)`, `.Content` |
| `ConsolePage{Lang, Head, Scheme, Content, Overlays}` | `ConsolePage(lang:stylesheet:head:scheme:content:overlays:)` |
| `ConsoleSection`, `ConsoleSidebar{…}`, `ConsoleMenuSection`, `ConsoleMenuItem` | `ConsoleSection(title:detail:children:)`, `ConsoleSidebar(ariaLabel:home:wordmark:skipLabel:openAriaLabel:closeAriaLabel:footer:section:otherSections:current:)`, `.Section(title:item:otherItems:)`, `.Item(href:label:icon:)` |
| `ConsoleTable{Columns, Rows, Body}`, `ConsoleTableCell` | `ConsoleTable<Row>(column:otherColumns:rows:body:)`, `.row(_:)`, `ConsoleTableColumn<Row>(label:figure:cell:)`, `ConsoleTableBody(id:class:hx:)`, `ConsoleTableCell(href:label:detail:)` |
| `ConsoleTabs{AriaLabel, Tabs, Current}`, `ConsoleTab` | `ConsoleTabs(ariaLabel:tab:otherTabs:current:)`, `ConsoleTabs.Tab(label:href:)` |
| `ConsoleType…` | `ConsoleTypeStyle` |

Every example ciderui's Go tests render is equal (27 site, 38 console; decision 3), none refused by the page check as a
fragment.

## What the Swift API says that the Go one cannot

- **Which text must not be empty, in the signature.** `Words` against `String` marks a label apart from data; Go's
  `string` is both, so each required field needs its own `need.Field` and its own test.
- **A choice as a sum type with payloads.** `PillButton.Action.link(_:)` / `.submit(disabled:)`, `Message.Content`,
  `ConsoleField.Control`, `TextField.Validity.error(_:)`: the element and what it needs are one value; Go spells
  them as a generic element (`Btn[E thtml.A | thtml.Button]`) plus fields that may contradict it, checked by
  `need.Unset`.
- **A required value with no zero value.** A missing `color:`, `size:`, `id:`, `action:` is a missing argument; in Go
  every field has a zero value, so "absent" is only detectable at run time.
- **"One at least" as a first and the rest** (`link:otherLinks:`), where Go needs `need.Some`.
- **Rows typed by the page's own record.** `ConsoleTable<Row>` with closures per column: the compiler ties each cell
  to its column; Go has no generic closures over a field list without losing the literal form.
- **No parameter for what the kit owns.** A Swift init lists exactly the page's attributes; Go takes the page's whole
  element and must refuse the fields it owns (`thtml:"owns=…"`, `need.Unset`, `attr.Dataset`).
- **Unavailable members that name the fix** (`.primary`, `.medium`, `Words(_:)`), where Go's analyzer or a panic
  would.
- **Literal-only values.** `ID`, `LanguageTag`, `Words` cannot be made from a `String` variable without saying so
  (`"\(x)"`).
- **The caller's line in every element** by default arguments, where Go reads it only from a panic's stack.

## What the Go API says that the Swift one cannot

- **A refusal of a literal at analysis time.** ciderui's analyzer refuses a `cui-` class literal or an owned field
  in the site's own code, in any element; Swift has no analyzer here, so a page's class of the kit's traps only when
  given to a part, and one on the site's own element (`Div(class: ["cui-btn"])`) goes unseen (DESIGN.md decision 7).
- **The page's whole element.** A Go part keeps any attribute the page sets on its element, without the kit adding a
  parameter; a Swift part takes only the attributes it lists, so a new need is a new parameter (decision 4): ARIA on
  a field or a dialog, a message's data (decisions 19 and 20).
- **Any key in a dataset.** Go's `thtml.Dataset` is a map a page fills; the Swift kit takes data only where a site
  needed it, through `ConsoleButton.ScriptData`.
- **Checks over the whole markup.** `CheckMarkup` reads the rendered page's classes and `data-*`/`aria-*` values
  against the stylesheets; TypedHTML's page check walks the typed tree and takes no kit rules (decision 16).
- **An empty string refused before run time where it is a literal**: neither does it, but Go's analyzer could; Swift
  would need a macro, which this package does not take (decision 18).
