@_spi(Raw) import TypedHTML

/// apple.com's text field: its `<input>` and floating `<label>` in a `div.cui-field`, then its help and its error
/// lines. The input's id is its `name`, and the lines' ids extend it (`<name>-help`, `<name>-error`, `<name>-prefix`,
/// ciderui's id rule), wired to the input by `aria-describedby`, which with `aria-invalid`, `placeholder` and `type`
/// is the field's; the rest of the input's attributes are the page's. It writes siblings of different elements, so it
/// is a node whose inside the page check does not see (decision 6).
public struct Field: Flow {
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
  let hx: Hx?
  let site: CallSite

  /// `validity`: nil for a valid field, `.invalid` for the red edge with no words (a value too short to judge),
  /// `.error(_:)` for the edge and the line under it. `help`: a line under the field that says what to write.
  /// `prefix`: a currency or a country code (`$`, `+1`).
  public init(
    name: String, type: FieldType, label: String, value: String? = nil, autocomplete: String? = nil,
    validity: FieldValidity? = nil, help: String? = nil, prefix: String? = nil,
    disabled: Bool = false,
    required: Bool = false, pattern: String? = nil, inputmode: Inputmode? = nil,
    class: [Class] = [],
    hx: Hx? = nil, fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireIDName(name, "Field")
    site.requireWords(label, "Field label", "the words the field's label shows")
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
  }

  public func render(into writer: inout HTMLWriter) {
    for piece in pieces {
      piece.render(into: &writer)
    }
  }

  /// What the field writes, in order: the field's `div`, then its help and its error lines.
  var pieces: [any Flow] {
    let id: ID = "\(name)"
    let prefixID: ID = "\(name)-prefix"
    let helpID: ID = "\(name)-help"
    let errorID: ID = "\(name)-error"
    var describedby: [ID] = []
    if prefix != nil {
      describedby.append(prefixID)
    }
    if help != nil {
      describedby.append(helpID)
    }
    var errorWords: String?
    if case .error(let words) = validity {
      describedby.append(errorID)
      errorWords = words
    }
    let aria =
      describedby.isEmpty && validity == nil
      ? nil
      : ARIA(
        describedby: describedby, invalid: validity == nil ? nil : .true, fileID: site.fileID,
        line: site.line)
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
          id: prefixID, class: [Kit.fieldPrefix], children: [Text(prefix)], fileID: site.fileID,
          line: site.line))
    }
    var pieces: [any Flow] = [
      Div(class: [Kit.field], children: field, fileID: site.fileID, line: site.line)
    ]
    if let help {
      pieces.append(
        P(
          id: helpID, class: [Kit.fieldHelp], children: [Text(help)], fileID: site.fileID,
          line: site.line))
    }
    if let errorWords {
      pieces.append(
        P(
          id: errorID, class: [Kit.fieldError], children: [Glyph.alert(site), Text(errorWords)],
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
