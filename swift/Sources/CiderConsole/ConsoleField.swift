import CiderIcons
import CiderKit
import TypedHTML

/// A control under its label, and an error under it: an input, a textarea or a select, which its `control` decides
/// (decision 5). Its `id` is the page's, required, as the label's `for` names it, and the error line's id extends it
/// (`<id>-error`, by TypedHTML's `ID.extended(by:)`); the control's `name`, `disabled`, `required`, `class` and `hx`
/// are the page's, its `aria-describedby` and `aria-invalid`, which wire the error, the field's: it takes no `aria:`,
/// so a page's ARIA cannot set them (decision 19). A select is boxed, its chevron drawn after it.
public struct ConsoleField: FlowPart {
  public let content: [any Flow]

  /// `error`: the line under the control that says what is wrong, which marks it invalid; nil for a valid one.
  public init(
    label: Words, error: String? = nil, id: ID, control: Control, name: String? = nil,
    disabled: Bool = false, required: Bool = false, class: [Class] = [], hx: Hx? = nil,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    let label = site.text(of: label, named: "ConsoleField label")
    site.requirePageClasses(`class`, "ConsoleField")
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

  /// A field's control, which decides its element.
  public enum Control: Sendable {
    /// `<input>`: `type` nil is a text field, which writes no `type`.
    case input(
      type: InputKind? = nil, value: String? = nil, placeholder: String? = nil,
      autocomplete: String? = nil)
    /// `<textarea>`, `text` its value.
    case textarea(text: String = "", placeholder: String? = nil, rows: Int? = nil)
    /// `<select>` of the page's options.
    case select(options: [any SelectOption])
  }

  /// The text fields a console draws (a checkbox is `ConsoleCheckbox`).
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
