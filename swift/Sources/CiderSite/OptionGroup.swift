import CiderKit
import TypedHTML

/// apple.com's buy-page choice: one form field's radios drawn as tiles. It writes no element of its own, its options
/// being the page's to place. Each radio's `name`, `disabled`, `required` and `class` are the page's; its type, its id
/// (the name and its place, `<name>-0`, ciderui's id rule), its value and whether it is checked are the group's.
public struct OptionGroup: FlowPart {
  let name: String
  let value: String?
  let options: [SiteOption]
  let disabled: Bool
  let required: Bool
  let `class`: [Class]
  let site: CallSite

  /// `value`: the checked option's; nil checks none, the choice a required group leaves to the reader, and so does a
  /// stored value no option has.
  public init(
    name: String, value: String?, options: [SiteOption], disabled: Bool = false,
    required: Bool = false,
    class: [Class] = [], fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireIDName(name, "OptionGroup name", "the name is its control's id too")
    site.requirePageClasses(`class`, "OptionGroup")
    self.name = name
    self.value = value
    self.options = options
    self.disabled = disabled
    self.required = required
    self.class = `class`
    self.site = site
  }

  public var content: [any Flow] {
    options.enumerated().map { place, option in
      let id: ID = "\(name)-\(place)"
      var title: [any Phrasing] = [Text(option.title)]
      if let detail = option.detail, !detail.isEmpty {
        title.append(
          Span(
            class: [Kit.optionDetail], children: [Text(detail)], fileID: site.fileID,
            line: site.line))
      }
      return Div(
        class: [Kit.option],
        children: [
          Input(
            checked: option.value == value, disabled: disabled, name: name, required: required,
            type: .radio, value: option.value, id: id, class: [Kit.optionInput] + `class`,
            fileID: site.fileID, line: site.line),
          Label(
            for: id, class: [Kit.optionLabel],
            children: [
              Span(class: [Kit.optionTitle], children: title, fileID: site.fileID, line: site.line)
            ], fileID: site.fileID, line: site.line),
        ], fileID: site.fileID, line: site.line)
    }
  }
}

/// One choice: the `value` the form sends, its `title` (written empty when empty), and a `detail` beside it, none when
/// nil or empty. Named for its set, as TypedHTML has `Option` (decision 4).
public struct SiteOption: Sendable {
  let value: String
  let title: String
  let detail: String?

  public init(value: String, title: String, detail: String? = nil) {
    self.value = value
    self.title = title
    self.detail = detail
  }
}
