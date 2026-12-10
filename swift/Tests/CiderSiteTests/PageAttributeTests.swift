import Testing
import TypedHTML

@testable import CiderSite

// Decision 4: the page's attributes a part takes reach the element it builds, the page's classes after the kit's, as
// ciderui's `example.PagesClass` holds for each part that decorates the page's element.

struct ClassCase: Sendable, CustomTestStringConvertible {
  let testDescription: String
  let node: any Flow
  let want: String
}

private let pageClass: [Class] = ["page-class"]

@Test(arguments: [
  ClassCase(
    testDescription: "a link pill",
    node: PillButton(label: "Buy", action: .link("/buy"), class: pageClass),
    want: #"class="cui-btn page-class""#),
  ClassCase(
    testDescription: "a full-width button pill",
    node: PillButton(label: "Buy", action: .button(), fullWidth: true, class: pageClass),
    want: #"class="cui-btn cui-btn-full-width page-class""#),
  ClassCase(
    testDescription: "a field",
    node: TextField(id: "x", type: .text, label: "X", class: pageClass),
    want: #"class="cui-field-input page-class""#),
  ClassCase(
    testDescription: "an option group",
    node: OptionGroup(
      name: "x", value: nil, options: [OptionGroup.Option(value: "1", title: "One")],
      class: pageClass),
    want: #"class="cui-option-input page-class""#),
  ClassCase(
    testDescription: "a link",
    node: P(children: [TextLink(href: "/x", class: pageClass, children: ["x"])]),
    want: #"class="cui-link page-class""#),
  ClassCase(
    testDescription: "a message", node: Message(content: .blocks([]), class: pageClass),
    want: #"<div class="cui-message page-class" role="status"></div>"#),
  ClassCase(
    testDescription: "a dl", node: DescriptionList(items: [], class: pageClass),
    want: #"class="cui-dl page-class""#),
])
func thePagesClassFollowsTheKits(_ part: ClassCase) {
  let got = part.node.render()
  #expect(got.contains(part.want), "got: \(got)")
}

@Test func aPillKeepsThePagesIDARIAAndHtmx() {
  let pill = PillButton(
    label: "Save", action: .submit(), id: "save", aria: ARIA(expanded: false),
    hx: Hx(request: .post("/save")))
  #expect(
    pill.render()
      == #"<button type="submit" id="save" class="cui-btn" aria-expanded="false" hx-post="/save">Save</button>"#
  )
}

@Test func aFieldKeepsThePagesInputAttributes() {
  let field = TextField(
    id: "zip", type: .text, label: "ZIP Code", value: "10001", required: true,
    pattern: "[0-9]{5}",
    inputmode: .numeric, hx: Hx(request: .get("/zip")))
  #expect(
    field.render().contains(
      #"<input name="zip" pattern="[0-9]{5}" placeholder=" " required type="text" value="10001" id="zip" class="cui-field-input" inputmode="numeric" hx-get="/zip">"#
    ), "got: \(field.render())")
}

/// A serial number's field (totality's store page): no spelling help, and `autocorrect`, which TypedHTML does not type,
/// through `attributes:`.
@Test func aFieldKeepsThePagesSpellingAttributes() {
  let field = TextField(
    id: "sn", type: .text, label: "Serial Number", autocomplete: "off", required: true,
    spellcheck: false, autocapitalize: .off,
    attributes: [Attribute(name: "autocorrect", value: "off")])
  #expect(
    field.render().contains(
      #"<input autocomplete="off" name="sn" placeholder=" " required type="text" id="sn" class="cui-field-input" autocapitalize="off" spellcheck="false" autocorrect="off">"#
    ), "got: \(field.render())")
}

/// Decision 19: a field wires `aria-describedby` and `aria-invalid` to its lines, and takes no ARIA of the page's
/// (ciderui's TestFieldKeepsThePagesOtherARIA keeps `aria-autocomplete="none"`, WAI-ARIA's default, which TypedHTML
/// writes as absence, its decision 23: the one ARIA a consumer set on a field).
@Test func aTextFieldWiresItsLines() {
  let field = TextField(
    id: "invoice", type: .text, label: "Invoice", validity: .error("Too short."),
    help: "On the receipt.")
  #expect(
    field.render().contains(
      #"aria-describedby="invoice-help invoice-error" aria-invalid="true""#),
    "got: \(field.render())")
}

/// The vocabulary a page puts on its own elements is not the kit's own classes (decision 7), so a part takes it.
@Test func aPartTakesTheTypeLadderAndASchemeAsThePagesClass() {
  let pill = PillButton(
    label: "Buy", action: .link("/buy"), class: [Scheme.dark.class, TypeStyle.caption.class])
  #expect(pill.render().contains(#"class="cui-btn cui-dark cui-caption""#), "got: \(pill.render())")
}

@Test func anOptionOfAnEmptyDetailWritesNone() {
  let group = OptionGroup(
    name: "storage", value: nil,
    options: [OptionGroup.Option(value: "256", title: "256GB", detail: "")])
  #expect(!group.render().contains("cui-option-detail"))
}
