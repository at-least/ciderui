import CiderKit
import TypedHTML

public struct OptionGroup: FlowPart {
  public let content: [any Flow]

  public init(
    name: ID, value: String?, options: [Option], disabled: Bool = false,
    required: Bool = false, class: [Class] = [], hx: Hx? = nil, fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.check(name, named: "OptionGroup name")
    site.check(FormName(name), named: "OptionGroup name")
    site.requirePageClasses(`class`, named: "OptionGroup class")
    content = options.enumerated().map { place, option in
      let id = name.extended(by: "-\(place)", fileID: fileID, line: line)
      var title: [any Phrasing] = [option.title]
      if let detail = option.detail, !detail.isEmpty {
        title.append(
          Span(class: [Kit.optionDetail], children: [detail], fileID: fileID, line: line))
      }
      return Div(
        class: [Kit.option],
        children: [
          Input(
            checked: option.value == value, disabled: disabled, name: FormName(name),
            required: required,
            type: .radio, value: option.value, id: id, class: [Kit.optionInput] + `class`, hx: hx,
            fileID: fileID, line: line),
          Label(
            for: id, class: [Kit.optionLabel],
            children: [
              Span(class: [Kit.optionTitle], children: title, fileID: fileID, line: line)
            ], fileID: fileID, line: line),
        ], fileID: fileID, line: line)
    }
  }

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
