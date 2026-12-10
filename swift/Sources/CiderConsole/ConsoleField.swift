import CiderIcons
import CiderKit
import TypedHTML

/// A control under its label, and an error under it: an input, a textarea or a select, which its `control` decides
/// (decision 5). Its `id` is the page's, required, as the label's `for` names it, and the error line's id extends it
/// (`<id>-error`); the control's `name`, `disabled`, `required`, `class`, `aria` and `hx` are the page's, its
/// `aria-describedby` and `aria-invalid`, which wire the error, the field's, the page's other ARIA joined to them
/// (decision 4). A select is boxed, its chevron drawn after it.
public struct ConsoleField: FlowPart {
  public let content: [any Flow]

  /// `id`: a name the control's id is and the error line's extends, held to an id's rule. `error`: the line under the
  /// control that says what is wrong, which marks it invalid; nil for a valid one.
  public init(
    label: String, error: String? = nil, id: String, control: ConsoleControl, name: String? = nil,
    disabled: Bool = false, required: Bool = false, class: [Class] = [], aria: ARIA? = nil,
    hx: Hx? = nil, fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(label, "ConsoleField label", "the words the field's label shows")
    site.requireIDName(id, "ConsoleField id", "its control's id, which its error line's extends")
    site.requirePageClasses(`class`, "ConsoleField")
    let controlID: ID = "\(id)"
    let errorID: ID = "\(id)-error"
    // joined here, so a page's aria-describedby or aria-invalid traps on the line that wrote the field
    let joined =
      error == nil
      ? aria
      : ARIA(describedby: [errorID], invalid: .true, fileID: fileID, line: line).joined(
        with: aria, fileID: fileID, line: line)
    let classes = [Kit.fieldInput] + `class`
    let written: any Flow =
      switch control {
      case .input(let type, let value, let placeholder, let autocomplete):
        Input(
          autocomplete: autocomplete, disabled: disabled, name: name, placeholder: placeholder,
          required: required, type: type?.inputType, value: value, id: controlID, class: classes,
          aria: joined, hx: hx, fileID: fileID, line: line)
      case .textarea(let text, let placeholder, let rows):
        Textarea(
          disabled: disabled, name: name, placeholder: placeholder, required: required, rows: rows,
          id: controlID, class: classes, aria: joined, hx: hx, text: text, fileID: fileID,
          line: line)
      case .select(let options):
        Span(
          class: [Kit.select],
          children: [
            Select(
              disabled: disabled, name: name, required: required, id: controlID, class: classes,
              aria: joined, hx: hx, options: options, fileID: fileID, line: line),
            Lucide.chevronsUpDown(class: [Kit.selectChevron], fileID: fileID, line: line),
          ], fileID: fileID, line: line)
      }
    var inside: [any Flow] = [
      Label(
        for: controlID, class: [Kit.fieldLabel], children: [Text(label)], fileID: fileID,
        line: line),
      written,
    ]
    if let error {
      inside.append(
        P(id: errorID, class: [Kit.fieldError], children: [Text(error)], fileID: fileID, line: line)
      )
    }
    content = [Div(class: [Kit.field], children: inside, fileID: fileID, line: line)]
  }
}

/// A field's control, which decides its element.
public enum ConsoleControl: Sendable {
  /// `<input>`: `type` nil is a text field, which writes no `type`.
  case input(
    type: ConsoleInputType? = nil, value: String? = nil, placeholder: String? = nil,
    autocomplete: String? = nil)
  /// `<textarea>`, `text` its value.
  case textarea(text: String = "", placeholder: String? = nil, rows: Int? = nil)
  /// `<select>` of the page's options.
  case select(options: [any SelectOption])
}

/// The text fields a console draws (a checkbox is `ConsoleCheckbox`).
public enum ConsoleInputType: Sendable {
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
