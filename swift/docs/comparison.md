# ciderui's Go sets and the Swift parts

For agents. The site set, then the console set. One row per runtime check of ciderui's `go/site` (each `need.*`, `attr.Dataset` panic and
`ciderui.CheckMarkup` run, and `ciderui check`'s `cui-` rule, at ciderui `5639a1f8`) and what the Swift part does with
it: **compile** (the type or the missing parameter that refuses it, and the `Tests/CompileFail` snippet), **runtime**
(the trap where the part is written, DESIGN.md decision 9, and its exit test in
`Tests/CiderSiteTests/PreconditionTests.swift`), **check()** (TypedHTML's page check), or **gone** (why). Then each part's Swift API and the examples held equal (decision 3).

Counts: 35 checks; compile 15, runtime 18, check() 1, gone 1.

## The checks

| # | Go | Swift | How | Held by |
|---|---|---|---|---|
| 1 | `need.Field("site.Btn", "a Label")` | `Btn(label:)` required; `""` traps "Btn label is empty" | runtime | `aBtnOfNoLabelTraps`; `btn-without-label` |
| 2 | `need.Unset` `Btn[thtml.A]` `Element.Children` | no element or `children:` to set: the pill builds its `<a>` | compile | `btn-link-children` |
| 3 | `need.Unset` `Btn[thtml.Button]` `Element.Children` | the same for its `<button>` | compile | `btn-button-children` |
| 4 | `attr.Dataset("site.Btn", …)` panics on the page's `data-variant`, `data-size` | no `dataset:`; `variant:` `BtnVariant?`, `size:` `BtnSize?` | compile | `btn-dataset`, `btn-primary-variant`, `btn-medium-size` |
| 5 | `need.Unset("site.Dl", "Element", "Children")` | `SiteDl(items:)` builds its rows; no `groups:` | compile | `dl-children` |
| 6 | `need.Field("site.Field.Input", "a Name")` | `Field(name:)` required; `""` or whitespace traps (the name is the input's id) | runtime | `aFieldOfNoNameTraps`, `aFieldNameWithASpaceTraps` |
| 7 | `need.Field("site.Field", "a Label")` | `label:` required; `""` traps | runtime | `aFieldOfNoLabelTraps` |
| 8 | `need.Unset` Field `Input.Type` | `type: FieldType` (`.text`, `.email`, `.tel`), not an `InputType` | compile | `field-type` |
| 9 | `need.Unset` Field `Input.ID` | no `id:`: the id is the name | compile | `field-id` |
| 10 | `need.Unset` Field `Input.Placeholder` | no `placeholder:` (the field writes `" "`) | compile | `field-placeholder` |
| 11 | `need.Unset` Field `Input.ARIA.Describedby` | `aria:` joined to the field's by TypedHTML's `ARIA.joined(with:)` in the init: the page's `describedby` traps where the field sets one (a prefix, a help or an error line); with none, the page's stands | runtime | `aFieldGivenItsOwnDescribedbyTraps` |
| 12 | `need.Unset` Field `Input.ARIA.Invalid` | the same for `invalid`, set by `validity: FieldValidity?` (`.invalid`, `.error(_:)`, which implies it); a separate `invalid:` does not compile | runtime | `aFieldGivenItsOwnInvalidTraps`; `field-error-and-invalid` |
| 13 | `need.Field("site.Footer", "a Copyright")` | `SiteFooter(copyright:)` required; `""` traps | runtime | `aFooterOfNoCopyrightTraps` |
| 14 | `need.Field("site.GlobalNav", "a Home")` | `home:` required; `""` traps | runtime | `aGlobalNavOfNoHomeTraps` |
| 15 | `need.Field("site.GlobalNav", "a Wordmark")` | `wordmark:` required; `""` traps | runtime | `aGlobalNavOfNoWordmarkTraps` |
| 16 | `need.Some("site.GlobalNav", "Links")` | `link:` required, `otherLinks:` the rest | compile | `globalnav-without-links` |
| 17 | `need.Field("site.GlobalNav", "an AriaLabel")` | `ariaLabel:` required; `""` traps | runtime | `aGlobalNavOfNoAriaLabelTraps` |
| 18 | `need.Field("site.GlobalNav", "a SkipLabel")` | `skipLabel:` required; `""` traps | runtime | `aGlobalNavOfNoSkipLabelTraps` |
| 19 | `need.Field("site.GlobalNav", "an OpenAriaLabel")` | `openAriaLabel:` required; `""` traps | runtime | `aGlobalNavOfNoOpenAriaLabelTraps` |
| 20 | `need.Field("site.GlobalNav", "a CloseAriaLabel")` | `closeAriaLabel:` required; `""` traps | runtime | `aGlobalNavOfNoCloseAriaLabelTraps` |
| 21 | `need.Field("site.GlobalNav.Links[i]", "a Label")` | `GlobalNavLink(label:)` required; `""` traps at the link's own line | runtime | `aGlobalNavLinkOfNoLabelTraps` |
| 22 | `need.Field("site.GlobalNav.Links[i]", "an Href")` | `action: .link(_:)` or `.post(_:)` required; `""` traps | runtime | `aGlobalNavLinkOfNoURLTraps` |
| 23 | `need.Unset("site.Message", "Element", "Role")`, a line | no `role:`: `error:` decides it | compile | `message-role` |
| 24 | the same, blocks | the same init, `.blocks(_:)` | compile | `message-role` |
| 25 | `attr.Dataset("site.Message", …)` panics on the page's `data-state` | no `dataset:` | compile | `message-dataset` |
| 26 | `need.Field("site.OptionGroup.Input", "a Name")` | `OptionGroup(name:)` required; `""` or whitespace traps | runtime | `anOptionGroupOfNoNameTraps` |
| 27 | `need.Unset` OptionGroup `Input.Type` | no `type:` (radio) | compile | `option-type` |
| 28 | `need.Unset` OptionGroup `Input.ID` | no `id:` (`<name>-<place>`) | compile | `option-id` |
| 29 | `need.Unset` OptionGroup `Input.Value` | a radio's value is its `SiteOption(value:)`; the group's `value:` is the checked one's | compile | none: no parameter to misuse |
| 30 | `need.Unset` OptionGroup `Input.Checked` | no `checked:`: `value:` decides it | compile | `option-checked` |
| 31 | `need.Field(document.Page Owner, "a Lang")` | `Page(lang:)` required, a TypedHTML `LanguageTag`: a `String` variable does not compile; `""` or a malformed tag traps where `Document` takes it, on the page's line | runtime | `aPageOfNoLangTraps`; `page-lang-from-string` |
| 32 | `need.Field(…, "a Stylesheet")` | `stylesheet:` required (decision 14); `""` traps | runtime | `aPageOfNoStylesheetTraps` |
| 33 | `site.Page` and `example.Render` panic under `go test` on `thtml.CheckPage`'s refusals | a site's test calls `page.document.check()`; this kit's tests check every example as a fragment, every part walked | check() | `eachExampleIsCheckedAsAFragment`, `aPageWritesTheDocumentAroundItsParts` |
| 34 | the same on `CheckMarkup`'s kit rules: a `cui-` class the stylesheets lack, a `data-*` or `aria-*` value they do not read, a slot's color for the set's utility | gone for a site's own markup: Swift has no analyzer, and no part sees an element the site builds itself (decision 7). The parts' own markup cannot break them: `Kit` is internal (`kit-class`), its classes held to ciderui's stylesheets (`eachKitClassIsOneCiderUIsStylesheetsDefine`), the values enums | gone | — |
| 35 | `ciderui check` (thtml's analyzer) refuses a `cui-` literal outside ciderui, so a site's `Class: "cui-btn"` on a part | a part's `class:` holding a `cui-` class but `TypeStyle`'s and `Scheme`'s traps, read through `Class.name` (decision 4) | runtime | `aPartGivenAKitClassTraps`, `aPartTakesTheTypeLadderAndASchemeAsThePagesClass` |

ciderui's `TestFieldKeepsThePagesOtherARIA` (a field keeping the page's `aria-autocomplete="none"`) is
`aFieldKeepsThePagesOtherARIA`, with `list`: TypedHTML's ARIA writes `none`, WAI-ARIA's default, as absence (its
decision 23).

## The parts

Each held equal to the examples named, `Tests/CiderSiteTests/SiteExamples.swift` giving the inputs ciderui's Go test
gives.

| Go | Swift | Examples |
|---|---|---|
| `site.Accordion{Items}`, `AccordionItem{Title, Children}` | `Accordion(items:)`, `AccordionItem(title:children:)` | accordion/accordion |
| `site.Btn[E]{Element, Label, Icon, Variant, Size, FullWidth}` | `Btn(label:action:icon:variant:size:fullWidth:id:class:aria:hx:)`, `BtnAction` `.link(_:)`, `.button(disabled:)`, `.submit(disabled:)`, the element chosen at run time; `BtnVariant?`, `BtnSize?` | btn/default, full-width, full-width-button, icon, sizes, variants, disabled, dark |
| `site.Dl{Element, Items}`, `DlItem{Term, Details}` | `SiteDl(items:id:class:)`, `DlItem(term:details:)` | dl/dl |
| `site.Field{Type, Input, Label, Error, Invalid, Help, Prefix}` | `Field(name:type:label:value:autocomplete:validity:help:prefix:disabled:required:pattern:inputmode:class:aria:hx:)` | field/field, filled, error, disabled, prefix, help |
| `site.Footer{Copyright, Href}` | `SiteFooter(copyright:href:)` | footer/footer |
| `site.GlobalNav{…}`, `GlobalNavLink{Label, Href, Post}` | `GlobalNav(wordmark:home:link:otherLinks:ariaLabel:skipLabel:openAriaLabel:closeAriaLabel:)`, `GlobalNavLink(label:action:)`, `GlobalNavAction` `.link`, `.post` | globalnav/globalnav, post |
| `site.Link{Element}` | `SiteLink(href:id:class:children:)` | link/inline, ribbon/ribbon |
| `site.Message[E]{Element, Error}` | `Message(content:error:id:class:)`, `MessageContent` `.line(_:)` (`<p>`), `.blocks(_:)` (`<div>`) | message/message |
| `site.OptionGroup{Input, Value, Options}`, `Option{Value, Title, Detail}` | `OptionGroup(name:value:options:disabled:required:class:)`, `SiteOption(value:title:detail:)` | option/option, checked |
| `site.Prose{Children}` | `Prose(children:)` | prose/prose, code |
| `site.Ribbon{Children}` | `Ribbon(children:)` | ribbon/ribbon |
| the global nav's skip link (a `Btn` with `cui-skip`) | `Skip`, internal, written by `GlobalNav` | skip/skip |
| `site.Page{Lang, Title, Head, Children}` | `Page(lang:title:stylesheet:head:children:)`, `.document` | none (`PageTests`) |
| `site.Type…` constants | `TypeStyle`, `.class` | none (`theTypeLadderIsTypeCSS`) |
| none | `Scheme` `.dark`, `.light`, `.class` | btn/dark |
| `lucide.<Name>` | `Lucide.<name>(class:)`, a typed `SVG` (CiderIcons) | btn/icon |

27 of 27 examples equal; 15 byte for byte (`theExamplesWrittenOtherwiseByteForByte` names the 12 others); none
refused by the page check as a fragment.

# The console set

One row per runtime check of ciderui's `go/console` (each `need.*`, `attr.Dataset` and `panic`, the document's, the
`CheckMarkup` run and `ciderui check`'s rule, at ciderui `5639a1f8`), marked as above; the exit tests are in
`Tests/CiderConsoleTests/PreconditionTests.swift`, the snippets `Tests/CompileFail/console-*.swift`.

Counts: 66 checks; compile 25, runtime 39, check() 1, gone 1.

## The checks

| # | Go | Swift | How | Held by |
|---|---|---|---|---|
| 1 | `ConsoleBanner` panics on no color | `ConsoleBanner(color:)` a `ConsoleColor`, required, not optional: the neutral banner has no value | compile | `console-banner-neutral` |
| 2 | `ConsoleStatus` panics on no color | the same, `ConsoleStatus(color:)` | compile | `console-status-neutral` |
| 3 | `need.Unset` Checkbox `Input.Type` | no `type:` (checkbox) | compile | `console-checkbox-type` |
| 4 | `ConsoleBtn` panics on no Label and no Element ID | `label: ""` with no `id:` traps | runtime | `aBtnOfNoLabelAndNoIDTraps` |
| 5 | `need.Unset` Btn `thtml.A` `Element.Children` | no element or `children:`: `label:` and `icon:` are its content | compile | `console-btn-children` |
| 6 | `need.Unset` Btn `thtml.Button` `Element.Children` | the same for its `<button>`, `action:` `.button`, `.submit` or `.command` | compile | `console-btn-children` |
| 7 | `attr.Dataset` panics on the page's `data-variant`, `data-color`, `data-size`, a link | `variant:` `ConsoleBtnVariant?`, `size:` `ConsoleBtnSize?`, `destructive:` write them; the page's `dataset:` (a script's) giving `data-color`, `data-variant` or `data-size` traps, whether the button writes it or not, read from the dataset's markup as `DataAttribute.name` is not public (decision 16) | runtime | `aBtnGivenTheKitsDataAttributeTraps`; `console-btn-gray-variant`, `console-btn-medium-size` |
| 8 | the same, a button | the same init | runtime | `aBtnGivenTheKitsDataAttributeTraps` |
| 9 | `need.Field` Content.Back "an Href" | `ConsoleContentBack(href:)` required; `""` traps at the back's own line | runtime | `aBackOfNoHrefTraps` |
| 10 | `need.Field` Content.Back "a Label" | `label:` required; `""` traps | runtime | `aBackOfNoLabelTraps`; `console-back-without-label` |
| 11 | `need.Field` Dialog `Element` "an ID" | `ConsoleDialog(id:)` a `String` required, held to an id's rule (`""` or whitespace traps), as the part extends it and TypedHTML's `ID` is unreadable | runtime | `aDialogIDWithASpaceTraps`; `console-dialog-without-id` |
| 12 | `need.Some` Dialog `Actions` | `action:` required, `otherActions:` the rest | compile | `console-dialog-without-action` |
| 13 | `need.Unset` Dialog `ARIA.Labelledby` | `aria:` joined to the dialog's by `ARIA.joined(with:)`: the page's `labelledby` traps | runtime | `aDialogGivenItsOwnLabelledbyTraps` |
| 14 | `need.Unset` Dialog `ARIA.Describedby` | the same, where the dialog has a body; with none the page's stands | runtime | `aDialogOfABodyGivenItsOwnDescribedbyTraps` |
| 15 | `need.Unset` Dialog `Element.Children` | no element: `children:` is the body the part writes | compile | none: no parameter to misuse |
| 16 | `need.Field` Chart "an AriaLabel" | `ariaLabel:` required; `""` traps | runtime | `aChartOfNoAriaLabelTraps` |
| 17 | `need.Field` Chart.Axis "a Start" | `ConsoleChartAxis(start:end:)` required; `""` traps | runtime | `aChartAxisOfNoStartTraps`; `console-chart-without-axis` |
| 18 | `need.Field` Chart.Axis "an End" | the same | runtime | `aChartAxisOfNoEndTraps` |
| 19 | `need.Unset` Chart `Plot.Children` | `ConsoleChartPlot(viewBox:height:class:)` has no children: `bars:` are the chart's | compile | `console-chart-plot-children` |
| 20 | `need.Field` Chart.Scale "a Peak" | `ConsoleChartScale(peak:half:)`; `""` traps | runtime | `aChartScaleOfNoPeakTraps` |
| 21 | `need.Field` Chart.Scale "a Half" | the same | runtime | `aChartScaleOfNoHalfTraps`; `console-chart-scale-without-half` |
| 22 | `need.Unset` Chart.Bars[i] `Mark.Children` | `ConsoleChartBar(title:x:y:width:height:rx:class:)` has no `children:`: the paint is console-chart.css's | compile | none: no parameter to misuse |
| 23 | `need.Unset` Chart.Bars[i] `Mark.Fill` | `ConsoleChartBar(title:x:y:width:height:rx:class:)` has no `fill:`: the paint is console-chart.css's | compile | `console-chart-bar-fill` |
| 24 | `need.Unset` Chart.Bars[i] `Mark.FillOpacity` | `ConsoleChartBar(title:x:y:width:height:rx:class:)` has no `fillOpacity:`: the paint is console-chart.css's | compile | none: no parameter to misuse |
| 25 | `need.Unset` Chart.Bars[i] `Mark.Stroke` | `ConsoleChartBar(title:x:y:width:height:rx:class:)` has no `stroke:`: the paint is console-chart.css's | compile | none: no parameter to misuse |
| 26 | `need.Unset` Chart.Bars[i] `Mark.StrokeWidth` | `ConsoleChartBar(title:x:y:width:height:rx:class:)` has no `strokeWidth:`: the paint is console-chart.css's | compile | none: no parameter to misuse |
| 27 | `need.Unset` Chart.Bars[i] `Mark.StrokeOpacity` | `ConsoleChartBar(title:x:y:width:height:rx:class:)` has no `strokeOpacity:`: the paint is console-chart.css's | compile | none: no parameter to misuse |
| 28 | `need.Unset` Chart.Bars[i] `Mark.Opacity` | `ConsoleChartBar(title:x:y:width:height:rx:class:)` has no `opacity:`: the paint is console-chart.css's | compile | none: no parameter to misuse |
| 29 | `need.Unset` Chart.Bars[i] `Mark.VectorEffect` | `ConsoleChartBar(title:x:y:width:height:rx:class:)` has no `vectorEffect:`: the paint is console-chart.css's | compile | none: no parameter to misuse |
| 30 | `need.Unset` Chart.Bars[i] `Mark.Style` | `ConsoleChartBar(title:x:y:width:height:rx:class:)` has no `style:`: the paint is console-chart.css's | compile | none: no parameter to misuse |
| 31 | `need.Field` Disclosure "a Title" | `title:` required; `""` traps | runtime | `aDisclosureOfNoTitleTraps` |
| 32 | `need.Field` Field "a Label" | `label:` required; `""` traps | runtime | `aFieldOfNoLabelTraps` |
| 33 | `need.Field` Field.Control "an ID" | `id:` a `String` required, held to an id's rule; the control is `control: ConsoleControl` (`.input`, `.textarea`, `.select`), so no element brings an id of its own | runtime | `aFieldOfNoIDTraps`; `console-field-without-control` |
| 34 | `need.Unset` Field `Control.ARIA.Describedby` | `aria:` joined to the field's: the page's `describedby` traps where `error:` sets one | runtime | `aFieldOfAnErrorGivenItsOwnDescribedbyTraps` |
| 35 | `need.Unset` Field `Control.ARIA.Invalid` | the same for `invalid`, which `error:` implies; no `invalid:` | runtime | `aFieldOfAnErrorGivenItsOwnInvalidTraps`; `console-field-invalid` |
| 36 | `need.Field` Empty "a Size" | `size: ConsoleEmptySize` required | compile | `console-empty-without-size` |
| 37 | `need.Field` Empty "a Title" | `title:` required; `""` traps | runtime | `anEmptyStateOfNoTitleTraps` |
| 38 | `need.Unset` Message `Element.Role`, blocks | no `role:`: `error:` decides it | compile | `console-message-role` |
| 39 | the same, a line | the same init, `.line(_:)` | compile | `console-message-role` |
| 40 | `attr.Dataset` Message panics on the page's `data-state`, blocks | the page's `dataset:` giving `data-state` traps, error or not, read the same way | runtime | `aMessageGivenTheKitsDataStateTraps` |
| 41 | the same, a line | the same init | runtime | `aMessageGivenTheKitsDataStateTraps` |
| 42 | `need.Field` Sidebar "an AriaLabel" | `ariaLabel:` required; `""` traps | runtime | `aSidebarOfNoAriaLabelTraps` |
| 43 | `need.Field` Sidebar "a Home" | `home:` required; `""` traps | runtime | `aSidebarOfNoHomeTraps` |
| 44 | `need.Field` Sidebar "a Wordmark" | `wordmark:` required; `""` traps | runtime | `aSidebarOfNoWordmarkTraps` |
| 45 | `need.Field` Sidebar "a SkipLabel" | `skipLabel:` required; `""` traps | runtime | `aSidebarOfNoSkipLabelTraps` |
| 46 | `need.Field` Sidebar "an OpenAriaLabel" | `openAriaLabel:` required; `""` traps | runtime | `aSidebarOfNoOpenAriaLabelTraps` |
| 47 | `need.Field` Sidebar "a CloseAriaLabel" | `closeAriaLabel:` required; `""` traps | runtime | `aSidebarOfNoCloseAriaLabelTraps` |
| 48 | `need.Some` Sidebar `Sections` | `section:` required, `otherSections:` the rest | compile | `console-sidebar-without-section` |
| 49 | `need.Some` Sidebar.Sections[i] `Items` | `ConsoleMenuSection(item:)` required, `otherItems:` the rest | compile | `console-menu-section-without-item` |
| 50 | `need.Field` Sidebar item "an Href" | `ConsoleMenuItem(href:)` required; `""` traps at the item's own line | runtime | `aMenuItemOfNoHrefTraps` |
| 51 | `need.Field` Sidebar item "a Label" | `label:` required; `""` traps | runtime | `aMenuItemOfNoLabelTraps` |
| 52 | `ConsoleSidebar` panics on two items of one href (part.go) | traps naming the two items' places | runtime | `aSidebarOfTwoItemsOfOneHrefTraps` |
| 53 | `need.Some` Table `Columns` | `column:` required, `otherColumns:` the rest | compile | `console-table-without-column` |
| 54 | `need.Unset` Table `Body.Children` | `ConsoleTableBody(id:class:hx:)` has no rows: `rows:` are the table's | compile | `console-table-body-children` |
| 55 | `need.Field` Table.Columns[i] "a Label" | `ConsoleTableColumn(label:)`; `""` traps at the column's line | runtime | `aTableColumnOfNoLabelTraps` |
| 56 | `ConsoleTable` panics on a row of another number of cells | traps on the row's own line (`ConsoleTableRow(cells:)`), the table's or `row(_:)`'s | runtime | `aTableRowOfAnotherNumberOfCellsTraps`, `aRowWrittenAloneOfAnotherNumberOfCellsTraps` |
| 57 | `need.Field` Tabs "an AriaLabel" | `ariaLabel:` required; `""` traps | runtime | `tabsOfNoAriaLabelTraps` |
| 58 | `need.Some` Tabs `Tabs` | `tab:` required, `otherTabs:` the rest | compile | `console-tabs-without-tab` |
| 59 | `need.Field` Tabs[i] "a Label" | `ConsoleTab(label:href:)`; `""` traps at the tab's line | runtime | `aTabOfNoLabelTraps` |
| 60 | `need.Field` Tabs[i] "an Href" | the same | runtime | `aTabOfNoHrefTraps` |
| 61 | `ConsoleTabs` panics on two tabs of one href (part.go) | traps naming the two tabs' places | runtime | `tabsOfTwoTabsOfOneHrefTraps` |
| 62 | `need.Field(document.Page Owner, "a Lang")` | `ConsolePage(lang:)` a `LanguageTag`; `""` traps where `Document` takes it | runtime | `aPageOfNoLangTraps`; `console-page-lang-from-string` |
| 63 | `need.Field(…, "a Stylesheet")` (ciderui's own `ConsoleStylesheet()`) | `stylesheet:` the site's URL (decision 14); `""` traps | runtime | `aPageOfNoStylesheetTraps` |
| 64 | `ConsolePage` and `example.Render` panic under `go test` on `thtml.CheckPage`'s refusals | a site's test calls `page.document.check()`; every example is checked as a fragment | check() | `eachConsoleExampleIsCheckedAsAFragment`, `aConsolePageOfEveryKindOfReferencePassesThePageCheck` |
| 65 | the same on `CheckMarkup`'s kit rules | gone for a site's own markup, as row 34 of the site set; the parts' own: `Kit` internal (`console-kit-class`, `console-scheme-class`), its classes held to the console stylesheets | gone | `eachConsoleKitClassIsOneCiderUIsStylesheetsDefine` |
| 66 | `ciderui check` refuses a `cui-` literal outside ciderui | a part's `class:` (and a plot's, a bar's, a table body's) holding a `cui-` class but `ConsoleTypeStyle`'s traps | runtime | `aBtnGivenAKitClassTraps`, `aChartBarGivenAKitClassTraps`, `aConsolePartTakesTheTypeLadderAsThePagesClass` |

ciderui's `TestConsoleFieldKeepsThePagesOtherARIA` is `aConsoleFieldKeepsThePagesOtherARIA`, with `list`, as the
site's.

## The parts

Each held equal to the examples named, `Tests/CiderConsoleTests/ConsoleExamples.swift` giving the inputs ciderui's Go
test gives.

| Go | Swift | Examples |
|---|---|---|
| `ConsoleBadge{Label, Color}` | `ConsoleBadge(label:color:)`, `ConsoleColor?` (nil neutral) | badge/badges |
| `ConsoleBanner{Color, Title, Body, Actions}` | `ConsoleBanner(color:title:body:actions:)`, `ConsoleColor` required | banner/banner, colors |
| `ConsoleBtn[E]{Element, Label, Icon, Variant, Size, Destructive}` | `ConsoleBtn(label:action:icon:variant:size:destructive:id:class:aria:hx:dataset:)`, `ConsoleBtnAction` `.link`, `.button(disabled:)`, `.submit(disabled:)`, `.command(_:for:disabled:)`; `ConsoleBtnVariant?`, `ConsoleBtnSize?` | btn/variants, sizes, disabled, icon (the kit's icon button, as ciderui's test writes it) |
| `ConsoleCard{Title, Actions, Children}` | `ConsoleCard(title:actions:children:)` | card/list |
| `ConsoleChart{AriaLabel, Scale, Empty, Axis, Plot, Bars}` | `ConsoleChart(ariaLabel:scale:empty:axis:plot:bars:)`, `ConsoleChartScale`, `ConsoleChartAxis`, `ConsoleChartPlot`, `ConsoleChartBar` | chart/chart, empty |
| `ConsoleCheckbox{Input, Label}` | `ConsoleCheckbox(label:name:value:checked:disabled:required:id:class:aria:hx:)` | checkbox/checkbox |
| `ConsoleCode{Element}` | `ConsoleCode(id:class:children:)` | code/code |
| `ConsoleContent{Sidebar, Back, Title, Detail, Children}` | `ConsoleContent(sidebar:back:title:detail:children:)`, `ConsoleContentBack(href:label:)` | content/content, rhythm; header/page, back (the header cut from the content, as ciderui's `headerOf`) |
| `ConsoleDialog{Element, Title, Children, Actions}` | `ConsoleDialog(id:title:children:action:otherActions:class:aria:hx:)` | dialog/dialog |
| `ConsoleDisclosure{Title, Children}` | `ConsoleDisclosure(title:children:)` | disclosure/disclosure |
| `ConsoleDl{Items}` | `ConsoleDl(items:)`, `ConsoleDlItem(term:details:)` | dl/dl |
| `ConsoleEmpty{Size, Title, Detail}` | `ConsoleEmpty(size:title:detail:)`, `ConsoleEmptySize` | empty/small, large |
| `ConsoleField{Label, Error, Control}` | `ConsoleField(label:error:id:control:name:disabled:required:class:aria:hx:)`, `ConsoleControl` `.input(type:value:placeholder:autocomplete:)`, `.textarea(text:placeholder:rows:)`, `.select(options:)` | field/fields, select |
| `ConsoleLink{Element}` | `ConsoleLink(href:id:class:children:)` | link/link |
| `ConsoleList{Rows}`, `ConsoleListRow` | `ConsoleList(rows:)`, `ConsoleListRow(title:detail:children:)` | list/list, content |
| `ConsoleMessage[E]{Element, Error}` | `ConsoleMessage(content:error:id:class:dataset:)`, `ConsoleMessageContent` `.line`, `.blocks` | message/message |
| `ConsolePage{Lang, Head, Scheme, Content, Overlays}` | `ConsolePage(lang:stylesheet:head:scheme:content:overlays:)`, `ConsoleScheme?` (nil the system's) | none (`PageTests`) |
| `ConsoleProse{Children}` | `ConsoleProse(children:)` | prose/prose, code |
| `ConsoleSection{Title, Detail, Children}` | `ConsoleSection(title:detail:children:)` | section/section; header/section |
| `ConsoleSidebar{…}`, `ConsoleMenuSection`, `ConsoleMenuItem` | `ConsoleSidebar(ariaLabel:home:wordmark:skipLabel:openAriaLabel:closeAriaLabel:footer:section:otherSections:current:)`, `ConsoleMenuSection(title:item:otherItems:)`, `ConsoleMenuItem(href:label:icon:)`, the icon a `Lucide.Icon` uncalled | sidebar/sidebar |
| `ConsoleStatus{Label, Detail, Color}` | `ConsoleStatus(label:detail:color:)` | status/status, detail, colors |
| `ConsoleTable{Columns, Rows, Body}`, `ConsoleTableCell` | `ConsoleTable(column:otherColumns:rows:body:)`, `.row(_:)`, `ConsoleTableColumn(label:figure:)`, `ConsoleTableRow(cells:)` (nil a cell of nothing), `ConsoleTableBody(id:class:hx:)`, `ConsoleTableCell(href:label:detail:)` | table/stack; table/table's cells (`aTableCellIsTheTableExamplesCell`) |
| `ConsoleTabs{AriaLabel, Tabs, Current}`, `ConsoleTab` | `ConsoleTabs(ariaLabel:tab:otherTabs:current:)`, `ConsoleTab(label:href:)` | tabs/tabs |
| `ConsoleType…` constants | `ConsoleTypeStyle`, `.class` | page/type |

38 of 38 examples equal: 37 by decision 3's normalization, `empty/large` once Lucide's `<polyline>` is read as the
path ciderui draws (decision 12); 23 byte for byte (`theConsoleExamplesWrittenOtherwiseByteForByte` names the 15
others); none refused by the page check as a fragment. The seven examples no Go test renders are held by ciderui's
browser tests alone (`everyConsoleExampleIsHeld` lists them).
