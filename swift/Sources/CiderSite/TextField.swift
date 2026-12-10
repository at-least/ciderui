import CiderKit
import TypedHTML

/// apple.com's text field: its `<input>` and floating `<label>` in a `div.cui-field`, then its help and its error
/// lines. The input's id is the page's `id` and its name `FormName(id)` (decision 10); the lines' ids extend it
/// (`<id>-help`, `<id>-error`, `<id>-prefix`, ciderui's id rule, by TypedHTML's `ID.extended(by:)`), wired to the
/// input by `aria-describedby`, which with `aria-invalid`, `placeholder` and `type` is the field's: the field takes no
/// `aria:`, so a page's ARIA cannot set what it wires (decision 19). The rest of the input's attributes are the page's,
/// `attributes:` those TypedHTML does not type (`autocorrect`, decision 16).
public struct TextField: FlowPart {
  public let content: [any Flow]

  /// `validity`: nil for a valid field, `.invalid` for the red edge with no words (a value too short to judge),
  /// `.error(_:)` for the edge and the line under it. `help`: a line under the field that says what to write.
  /// `prefix`: a currency or a country code (`$`, `+1`).
  public init(
    id: ID, type: Kind, label: Words, value: String? = nil, autocomplete: String? = nil,
    validity: Validity? = nil, help: String? = nil, prefix: String? = nil,
    disabled: Bool = false, required: Bool = false, pattern: String? = nil,
    inputmode: Inputmode? = nil, spellcheck: Bool? = nil, autocapitalize: Autocapitalize? = nil,
    class: [Class] = [], hx: Hx? = nil, attributes: [Attribute] = [],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requirePageClasses(`class`, "TextField")
    let prefix = prefix.map {
      (words: $0, id: id.extended(by: "-prefix", fileID: fileID, line: line))
    }
    let help = help.map { (words: $0, id: id.extended(by: "-help", fileID: fileID, line: line)) }
    var error: (words: String, id: ID)?
    if case .error(let words) = validity {
      error = (words, id.extended(by: "-error", fileID: fileID, line: line))
    }
    // placeholder " ": the label reads :placeholder-shown to tell the field empty
    let input = Input(
      autocomplete: autocomplete, disabled: disabled, name: FormName(id), pattern: pattern,
      placeholder: " ", required: required, type: type.inputType, value: value, id: id,
      class: [Kit.fieldInput] + `class`, autocapitalize: autocapitalize, inputmode: inputmode,
      spellcheck: spellcheck,
      aria: prefix == nil && help == nil && validity == nil
        ? nil
        : ARIA(
          describedby: [prefix?.id, help?.id, error?.id].compactMap { $0 },
          invalid: validity == nil ? nil : .true, fileID: fileID, line: line),
      hx: hx, attributes: attributes, fileID: fileID, line: line)
    var field: [any Flow] = [
      input,
      Label(for: id, class: [Kit.fieldLabel], children: [label], fileID: fileID, line: line),
    ]
    if let prefix {
      field.append(
        Span(
          id: prefix.id, class: [Kit.fieldPrefix], children: [prefix.words], fileID: fileID,
          line: line))
    }
    var pieces: [any Flow] = [
      Div(class: [Kit.field], children: field, fileID: fileID, line: line)
    ]
    if let help {
      pieces.append(
        P(id: help.id, class: [Kit.fieldHelp], children: [help.words], fileID: fileID, line: line))
    }
    if let error {
      pieces.append(
        P(
          id: error.id, class: [Kit.fieldError], children: [Glyph.alert(site), error.words],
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
