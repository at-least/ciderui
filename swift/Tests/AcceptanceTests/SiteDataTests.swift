import CiderSite
import Testing
import TypedHTML

struct DataCase: Sendable, CustomTestStringConvertible {
  let testDescription: String
  let node: any Flow
  let want: String
}

private func storage(value: String?, options: [OptionGroup.Option]) -> OptionGroup {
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
  DataCase(
    testDescription: "an option group of no options", node: storage(value: nil, options: []),
    want: ""),
  DataCase(
    testDescription: "an option of no value or title",
    node: storage(value: nil, options: [OptionGroup.Option(value: "", title: "")]),
    want:
      #"<input name="storage" type="radio" value="" id="storage-0" class="cui-option-input"><label for="storage-0" class="cui-option-label"><span class="cui-option-title"></span></label>"#
  ),
  DataCase(
    testDescription: "two options of one value",
    node: storage(
      value: nil,
      options: [
        OptionGroup.Option(value: "256", title: "256GB"),
        OptionGroup.Option(value: "256", title: "256GB"),
      ]),
    want: #"id="storage-1""#),
  DataCase(
    testDescription: "a value no option has",
    node: storage(value: "1TB", options: [OptionGroup.Option(value: "256", title: "256GB")]),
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

@Test func anInvalidTextFieldWritesNoErrorLine() {
  let got = TextField(id: "email", type: .email, label: "Email", validity: .invalid).render()
  #expect(
    got
      == #"<div class="cui-field"><input name="email" placeholder=" " type="email" id="email" class="cui-field-input" aria-invalid="true"><label for="email" class="cui-field-label">Email</label></div>"#,
    "got: \(got)")
}
