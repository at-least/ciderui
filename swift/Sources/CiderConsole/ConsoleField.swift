import CiderIcons
import CiderKit
import TypedHTML

public struct ConsoleField: FlowPart {
  public let content: [any Flow]

  public init(
    label: Words, error: String? = nil, id: ID, control: Control, name: FormName? = nil,
    disabled: Bool = false, required: Bool = false, class: [Class] = [], hx: Hx? = nil,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    CallSite(fileID: fileID, line: line).requirePageClasses(`class`, "ConsoleField")
    let error = error.map { (words: $0, id: id.extended(by: "-error", fileID: fileID, line: line)) }
    let aria = error.map {
      ARIA(describedby: [$0.id], invalid: .true, fileID: fileID, line: line)
    }
    let classes = [Kit.fieldInput] + `class`
    let written: any Flow =
      switch control {
      case .input(let type, let value, let placeholder, let autocomplete):
        Input(
          autocomplete: autocomplete, disabled: disabled, name: name, placeholder: placeholder,
          required: required, type: type?.inputType, value: value, id: id, class: classes,
          aria: aria, hx: hx, fileID: fileID, line: line)
      case .textarea(let text, let placeholder, let rows):
        Textarea(
          disabled: disabled, name: name, placeholder: placeholder, required: required, rows: rows,
          id: id, class: classes, aria: aria, hx: hx, text: text, fileID: fileID, line: line)
      case .select(let options):
        Span(
          class: [Kit.select],
          children: [
            Select(
              disabled: disabled, name: name, required: required, id: id, class: classes,
              aria: aria, hx: hx, options: options, fileID: fileID, line: line),
            Lucide.chevronsUpDown(class: [Kit.selectChevron], fileID: fileID, line: line),
          ], fileID: fileID, line: line)
      }
    var inside: [any Flow] = [
      Label(for: id, class: [Kit.fieldLabel], children: [label], fileID: fileID, line: line),
      written,
    ]
    if let error {
      inside.append(
        P(
          id: error.id, class: [Kit.fieldError], children: [error.words], fileID: fileID,
          line: line))
    }
    content = [Div(class: [Kit.field], children: inside, fileID: fileID, line: line)]
  }

  public enum Control: Sendable {
    case input(
      type: InputKind? = nil, value: String? = nil, placeholder: String? = nil,
      autocomplete: String? = nil)
    case textarea(text: String = "", placeholder: String? = nil, rows: Int? = nil)
    case select(options: [any SelectOption])
  }

  public enum InputKind: Sendable {
    case email
    case number
    case password
    case search
    case tel
    case url

    var inputType: InputType {
      switch self {
      case .email: .email
      case .number: .number
      case .password: .password
      case .search: .search
      case .tel: .tel
      case .url: .url
      }
    }
  }
}
