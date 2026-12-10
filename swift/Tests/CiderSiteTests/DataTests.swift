import Testing
import TypedHTML

@testable import CiderSite

// ciderui decision 74, data never traps a page: a value a site reads from its records (a record's words, how many
// there are, a stored choice) renders whatever it is, empty included.

struct DataCase: Sendable, CustomTestStringConvertible {
  let testDescription: String
  let node: any Flow
  /// What the markup holds; "" for markup of nothing.
  let want: String
}

private func storage(_ value: String?, _ options: [OptionGroup.Option]) -> OptionGroup {
  OptionGroup(name: "storage", value: value, options: options)
}

@Test(arguments: [
  DataCase(
    testDescription: "a dl of no items", node: DescriptionList(items: [], id: "facts"),
    want: #"<dl id="facts" class="cui-dl"></dl>"#),
  DataCase(
    testDescription: "a dl item of no term",
    node: DescriptionList(items: [DescriptionList.Item(term: "", details: ["v"])]),
    want: #"<dl class="cui-dl"><div><dt></dt><dd>v</dd></div></dl>"#),
  DataCase(testDescription: "an accordion of no items", node: Accordion(items: []), want: ""),
  DataCase(
    testDescription: "an accordion item of no title",
    node: Accordion(items: [Accordion.Item(title: "", children: [])]),
    want: #"<summary class="cui-accordion-title"><svg"#),
  DataCase(testDescription: "an option group of no options", node: storage(nil, []), want: ""),
  DataCase(
    testDescription: "an option of no value or title",
    node: storage(nil, [OptionGroup.Option(value: "", title: "")]),
    want:
      #"<input name="storage" type="radio" value="" id="storage-0" class="cui-option-input"><label for="storage-0" class="cui-option-label"><span class="cui-option-title"></span></label>"#
  ),
  DataCase(
    testDescription: "two options of one value",
    node: storage(
      nil,
      [
        OptionGroup.Option(value: "256", title: "256GB"),
        OptionGroup.Option(value: "256", title: "256GB"),
      ]),
    want: #"id="storage-1""#),
  DataCase(
    testDescription: "a value no option has",
    node: storage("1TB", [OptionGroup.Option(value: "256", title: "256GB")]),
    want: #"<input name="storage" type="radio" value="256""#),
  DataCase(
    testDescription: "an empty message, for a script to fill", node: Message(content: .line([])),
    want: #"<p class="cui-message" role="status"></p>"#),
])
func dataRendersWhateverItIs(_ data: DataCase) {
  let got = data.node.render()
  if data.want.isEmpty {
    #expect(got == "")
  } else {
    #expect(got.contains(data.want), "got: \(got)")
  }
}

@Test func aPageOfNoTitleWritesItEmpty() {
  let page = Page(lang: "en", title: "", stylesheet: "/site.css", children: [])
  #expect(page.document.render().contains("<title></title>"))
}

/// `.invalid` is the red edge alone: `aria-invalid` and no error line, so no `aria-describedby` naming one.
@Test func anInvalidTextFieldWritesNoErrorLine() {
  let got = TextField(name: "email", type: .email, label: "Email", validity: .invalid).render()
  #expect(
    got
      == #"<div class="cui-field"><input name="email" placeholder=" " type="email" id="email" class="cui-field-input" aria-invalid="true"><label for="email" class="cui-field-label">Email</label></div>"#,
    "got: \(got)")
}
