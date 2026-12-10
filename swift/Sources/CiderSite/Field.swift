import CiderKit
import TypedHTML

/// apple.com's text field: its `<input>` and floating `<label>` in a `div.cui-field`, then its help and its error
/// lines. The input's id is its `name`, and the lines' ids extend it (`<name>-help`, `<name>-error`, `<name>-prefix`,
/// ciderui's id rule), wired to the input by `aria-describedby`, which with `aria-invalid`, `placeholder` and `type`
/// is the field's; the rest of the input's attributes are the page's, its other ARIA joined to the field's (decision 4).
public struct Field: FlowPart {
  let name: String
  let type: FieldType
  let label: String
  let value: String?
  let autocomplete: String?
  let validity: FieldValidity?
  let help: String?
  let prefix: String?
  let disabled: Bool
  let required: Bool
  let pattern: String?
  let inputmode: Inputmode?
  let `class`: [Class]
  let aria: ARIA?
  let hx: Hx?
  let site: CallSite

  /// `validity`: nil for a valid field, `.invalid` for the red edge with no words (a value too short to judge),
  /// `.error(_:)` for the edge and the line under it. `help`: a line under the field that says what to write.
  /// `prefix`: a currency or a country code (`$`, `+1`). `aria`: the page's own ARIA on the input
  /// (`aria-autocomplete`), joined to the field's `aria-describedby` and `aria-invalid`, trapping here when it sets one
  /// the field sets.
  public init(
    name: String, type: FieldType, label: String, value: String? = nil, autocomplete: String? = nil,
    validity: FieldValidity? = nil, help: String? = nil, prefix: String? = nil,
    disabled: Bool = false, required: Bool = false, pattern: String? = nil,
    inputmode: Inputmode? = nil, class: [Class] = [], aria: ARIA? = nil, hx: Hx? = nil,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireIDName(name, "Field name", "the name is its control's id too")
    site.requireWords(label, "Field label", "the words the field's label shows")
    site.requirePageClasses(`class`, "Field")
    self.name = name
    self.type = type
    self.label = label
    self.value = value
    self.autocomplete = autocomplete
    self.validity = validity
    self.help = help
    self.prefix = prefix
    self.disabled = disabled
    self.required = required
    self.pattern = pattern
    self.inputmode = inputmode
    self.class = `class`
    self.hx = hx
    self.site = site
    var describedby: [ID] = []
    if prefix != nil {
      describedby.append("\(name)-prefix")
    }
    if help != nil {
      describedby.append("\(name)-help")
    }
    if case .error = validity {
      describedby.append("\(name)-error")
    }
    // joined here, not when the field renders, so a page's aria-describedby traps on the line that wrote the field
    self.aria =
      describedby.isEmpty && validity == nil
      ? aria
      : ARIA(
        describedby: describedby, invalid: validity == nil ? nil : .true, fileID: fileID, line: line
      ).joined(with: aria, fileID: fileID, line: line)
  }

  /// The field's `div`, then its help and its error lines.
  public var content: [any Flow] {
    let id: ID = "\(name)"
    // placeholder " ": the label reads :placeholder-shown to tell the field empty
    let input = Input(
      autocomplete: autocomplete, disabled: disabled, name: name, pattern: pattern,
      placeholder: " ",
      required: required, type: type.inputType, value: value, id: id,
      class: [Kit.fieldInput] + `class`,
      inputmode: inputmode, aria: aria, hx: hx, fileID: site.fileID, line: site.line)
    var field: [any Flow] = [
      input,
      Label(
        for: id, class: [Kit.fieldLabel], children: [Text(label)], fileID: site.fileID,
        line: site.line),
    ]
    if let prefix {
      field.append(
        Span(
          id: "\(name)-prefix", class: [Kit.fieldPrefix], children: [Text(prefix)],
          fileID: site.fileID,
          line: site.line))
    }
    var pieces: [any Flow] = [
      Div(class: [Kit.field], children: field, fileID: site.fileID, line: site.line)
    ]
    if let help {
      pieces.append(
        P(
          id: "\(name)-help", class: [Kit.fieldHelp], children: [Text(help)], fileID: site.fileID,
          line: site.line))
    }
    if case .error(let words) = validity {
      pieces.append(
        P(
          id: "\(name)-error", class: [Kit.fieldError], children: [Glyph.alert(site), Text(words)],
          fileID: site.fileID, line: site.line))
    }
    return pieces
  }
}

/// The text fields apple.com draws.
public enum FieldType: Sendable {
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
public enum FieldValidity: Equatable, Sendable {
  case invalid
  case error(String)
}
