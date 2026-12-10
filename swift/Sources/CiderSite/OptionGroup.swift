import CiderKit
import TypedHTML

/// apple.com's buy-page choice: one form field's radios drawn as tiles. It writes no element of its own, its options
/// being the page's to place. Each radio's `name`, `disabled`, `required` and `class` are the page's; its type, its id
/// (the name and its place, `<name>-0`, ciderui's id rule, by TypedHTML's `ID.extended(by:)`), its value and whether
/// it is checked are the group's.
public struct OptionGroup: FlowPart {
  public let content: [any Flow]

  /// `name`: the form's name for the value, which the radios' ids extend, so one token (TypedHTML's id rule, trapping
  /// here). `value`: the checked option's; nil checks none, the choice a required group leaves to the reader, and so
  /// does a stored value no option has.
  public init(
    name: String, value: String?, options: [Option], disabled: Bool = false,
    required: Bool = false, class: [Class] = [], fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requirePageClasses(`class`, "OptionGroup")
    let group: ID = "\(name)"
    content = options.enumerated().map { place, option in
      let id = group.extended(by: "-\(place)", fileID: fileID, line: line)
      var title: [any Phrasing] = [option.title]
      if let detail = option.detail, !detail.isEmpty {
        title.append(
          Span(class: [Kit.optionDetail], children: [detail], fileID: fileID, line: line))
      }
      return Div(
        class: [Kit.option],
        children: [
          Input(
            checked: option.value == value, disabled: disabled, name: name, required: required,
            type: .radio, value: option.value, id: id, class: [Kit.optionInput] + `class`,
            fileID: fileID, line: line),
          Label(
            for: id, class: [Kit.optionLabel],
            children: [
              Span(class: [Kit.optionTitle], children: title, fileID: fileID, line: line)
            ], fileID: fileID, line: line),
        ], fileID: fileID, line: line)
    }
  }

  /// One choice: the `value` the form sends, its `title` (written empty when empty), and a `detail` beside it, none
  /// when nil or empty.
  public struct Option: Sendable {
    let value: String
    let title: String
    let detail: String?

    public init(value: String, title: String, detail: String? = nil) {
      self.value = value
      self.title = title
      self.detail = detail
    }
  }
}
