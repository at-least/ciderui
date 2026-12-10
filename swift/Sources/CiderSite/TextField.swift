import CiderKit
import TypedHTML

/// apple.com's text field: its `<input>` and floating `<label>` in a `div.cui-field`, then its help and its error
/// lines. The input's id is its `name`, and the lines' ids extend it (`<name>-help`, `<name>-error`, `<name>-prefix`,
/// ciderui's id rule, by TypedHTML's `ID.extended(by:)`), wired to the input by `aria-describedby`, which with
/// `aria-invalid`, `placeholder` and `type` is the field's: the field takes no `aria:`, so a page's ARIA cannot set what
/// it wires (decision 19). The rest of the input's attributes are the page's.
public struct TextField: FlowPart {
  public let content: [any Flow]

  /// `name`: the form's name for the value and the input's id, so one token (TypedHTML's id rule, trapping here).
  /// `validity`: nil for a valid field, `.invalid` for the red edge with no words (a value too short to judge),
  /// `.error(_:)` for the edge and the line under it. `help`: a line under the field that says what to write.
  /// `prefix`: a currency or a country code (`$`, `+1`).
  public init(
    name: String, type: Kind, label: Words, value: String? = nil, autocomplete: String? = nil,
    validity: Validity? = nil, help: String? = nil, prefix: String? = nil,
    disabled: Bool = false, required: Bool = false, pattern: String? = nil,
    inputmode: Inputmode? = nil, class: [Class] = [], hx: Hx? = nil,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    let label = site.text(of: label, "TextField label")
    site.requirePageClasses(`class`, "TextField")
    let id: ID = "\(name)"
    let prefixID = prefix.map { _ in id.extended(by: "-prefix", fileID: fileID, line: line) }
    let helpID = help.map { _ in id.extended(by: "-help", fileID: fileID, line: line) }
    var errorID: ID?
    if case .error = validity {
      errorID = id.extended(by: "-error", fileID: fileID, line: line)
    }
    // placeholder " ": the label reads :placeholder-shown to tell the field empty
    let input = Input(
      autocomplete: autocomplete, disabled: disabled, name: name, pattern: pattern,
      placeholder: " ", required: required, type: type.inputType, value: value, id: id,
      class: [Kit.fieldInput] + `class`, inputmode: inputmode,
      aria: prefixID == nil && helpID == nil && validity == nil
        ? nil
        : ARIA(
          describedby: [prefixID, helpID, errorID].compactMap { $0 },
          invalid: validity == nil ? nil : .true, fileID: fileID, line: line),
      hx: hx, fileID: fileID, line: line)
    var field: [any Flow] = [
      input,
      Label(for: id, class: [Kit.fieldLabel], children: [label], fileID: fileID, line: line),
    ]
    if let prefix, let prefixID {
      field.append(
        Span(
          id: prefixID, class: [Kit.fieldPrefix], children: [prefix], fileID: fileID, line: line))
    }
    var pieces: [any Flow] = [
      Div(class: [Kit.field], children: field, fileID: fileID, line: line)
    ]
    if let help, let helpID {
      pieces.append(
        P(id: helpID, class: [Kit.fieldHelp], children: [help], fileID: fileID, line: line))
    }
    if case .error(let words) = validity, let errorID {
      pieces.append(
        P(
          id: errorID, class: [Kit.fieldError], children: [Glyph.alert(site), words],
          fileID: fileID, line: line))
    }
    content = pieces
  }

  /// The text fields apple.com draws.
  public enum Kind: Sendable {
    case text
    case email
    case tel

    var inputType: InputType {
      switch self {
      case .text: .text
      case .email: .email
      case .tel: .tel
      }
    }
  }

  /// A field that is not valid: its red edge alone, or with the words that say what went wrong, which imply the edge.
  public enum Validity: Equatable, Sendable {
    case invalid
    case error(String)
  }
}
