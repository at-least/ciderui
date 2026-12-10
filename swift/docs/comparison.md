# ciderui's Go site set and the Swift parts

For agents. One row per runtime check of ciderui's `go/site` (each `need.*`, `attr.Dataset` panic and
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
