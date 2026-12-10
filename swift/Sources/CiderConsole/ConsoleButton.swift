import CiderKit
import TypedHTML

/// App Store Connect's button, on a link or a button, which its `action` decides (decision 5). Its class, its
/// `data-variant`, `data-color` and `data-size` and its words are the part's; `id`, `class`, `aria`, `hx` and
/// `scriptData` (a page's script's `data-*`, decision 20) are the page's, as the button writes no ARIA of its own
/// (decision 19).
public struct ConsoleButton: PhrasingPart {
  public let content: [any Phrasing]

  /// `label`: the button's words. `icon`: the page's node (a Lucide icon, a sign-in's mark), set before the label.
  /// `variant` and `size` nil are the gray button at its medium height; `destructive` colors it as an action that
  /// removes.
  public init(
    label: Words, action: Action, icon: (any Phrasing)? = nil, variant: Variant? = nil,
    size: Size? = nil, destructive: Bool = false, id: ID? = nil, class: [Class] = [],
    aria: ARIA? = nil, hx: Hx? = nil, scriptData: [ScriptData] = [],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    content = Self.content(
      label: label, action: action, icon: icon, variant: variant, size: size,
      destructive: destructive, id: id, class: `class`, aria: aria, hx: hx, scriptData: scriptData,
      site: CallSite(fileID: fileID, line: line))
  }

  /// A button whose words the page's script writes, finding it by its `id`, so the id is required (a confirmation's
  /// ok button, named by the action it confirms: ciderui decision 73). It is written empty.
  public init(
    action: Action, icon: (any Phrasing)? = nil, variant: Variant? = nil, size: Size? = nil,
    destructive: Bool = false, id: ID, class: [Class] = [], aria: ARIA? = nil, hx: Hx? = nil,
    scriptData: [ScriptData] = [], fileID: StaticString = #fileID, line: UInt = #line
  ) {
    content = Self.content(
      label: nil, action: action, icon: icon, variant: variant, size: size,
      destructive: destructive, id: id, class: `class`, aria: aria, hx: hx, scriptData: scriptData,
      site: CallSite(fileID: fileID, line: line))
  }

  private static func content(
    label: Words?, action: Action, icon: (any Phrasing)?, variant: Variant?, size: Size?,
    destructive: Bool, id: ID?, class: [Class], aria: ARIA?, hx: Hx?, scriptData: [ScriptData],
    site: CallSite
  ) -> [any Phrasing] {
    site.requirePageClasses(`class`, "ConsoleButton")
    let (fileID, line) = (site.fileID, site.line)
    let children: [any Phrasing] = [icon, label].compactMap { $0 }
    var dataset: [DataAttribute] = []
    if destructive {
      dataset.append(DataAttribute(name: OwnData.color, value: "error", fileID: fileID, line: line))
    }
    if let variant {
      dataset.append(
        DataAttribute(name: OwnData.variant, value: variant.value, fileID: fileID, line: line))
    }
    if let size {
      dataset.append(
        DataAttribute(name: OwnData.size, value: size.value, fileID: fileID, line: line))
    }
    dataset += scriptData.map(\.attribute)
    let classes = [Kit.btn] + `class`
    switch action {
    case .link(let href):
      return [
        A(
          href: href, id: id, class: classes, aria: aria, hx: hx, dataset: dataset,
          children: children, fileID: fileID, line: line)
      ]
    case .button(let disabled):
      return [
        Button(
          disabled: disabled, type: .button, id: id, class: classes, aria: aria, hx: hx,
          dataset: dataset, children: children, fileID: fileID, line: line)
      ]
    case .submit(let disabled, let value):
      return [
        Button(
          disabled: disabled, type: .submit, value: value, id: id, class: classes, aria: aria,
          hx: hx, dataset: dataset, children: children, fileID: fileID, line: line)
      ]
    case .command(let command, let target, let disabled):
      return [
        Button(
          command: command, commandfor: target, disabled: disabled, type: .button, id: id,
          class: classes, aria: aria, hx: hx, dataset: dataset, children: children,
          fileID: fileID, line: line)
      ]
    }
  }

  /// What a console button does, which decides its element (decision 5).
  public enum Action: Sendable {
    /// A link to `href`, `<a>`: it navigates.
    case link(URLValue)
    /// `<button type="button">`: a script's or htmx's.
    case button(disabled: Bool = false)
    /// `<button type="submit">`: it submits its form, or closes a dialog's (`ConsoleDialog`'s actions); `value` is
    /// what it submits, a dialog's `returnValue` (a confirmation's `"ok"`, `"cancel"`).
    case submit(disabled: Bool = false, value: String? = nil)
    /// `<button type="button" command commandfor>`: it sends `command` to the element of id `for`, as `"show-modal"`
    /// opens a `ConsoleDialog` with no script.
    case command(String, for: ID, disabled: Bool = false)
  }

  /// The button's look: nil is the gray one, which writes no `data-variant`.
  public enum Variant: Sendable {
    case filled
    case plain

    @available(*, unavailable, message: "the gray button is the default: leave variant out")
    public static var gray: Variant { .filled }

    var value: String {
      switch self {
      case .filled: "filled"
      case .plain: "plain"
      }
    }
  }

  /// The button's height: nil is the medium one, which writes no `data-size`.
  public enum Size: Sendable {
    case small
    case large

    @available(*, unavailable, message: "the medium button is the default: leave size out")
    public static var medium: Size { .small }

    var value: String {
      switch self {
      case .small: "sm"
      case .large: "lg"
      }
    }
  }

  /// The `data-*` names the button writes itself, which `ScriptData` refuses.
  enum OwnData {
    static let color: StaticString = "color"
    static let variant: StaticString = "variant"
    static let size: StaticString = "size"
    static let names = [color, variant, size].map(\.description)
  }

  /// One `data-*` attribute a page's script reads from the button (a confirmation's words: `data-confirm-action`),
  /// written after the button's own (decision 20). Its name is TypedHTML's `DataAttribute`'s, a literal without the
  /// prefix; one the button writes itself (`variant`, `color`, `size`) traps here, on this value's line, whether the
  /// button writes it this time or not, as a page's would draw the button otherwise.
  public struct ScriptData: Sendable {
    let attribute: DataAttribute

    public init(
      name: StaticString, value: String, fileID: StaticString = #fileID, line: UInt = #line
    ) {
      let text = name.description
      CallSite(fileID: fileID, line: line).require(
        !OwnData.names.contains(text),
        "ConsoleButton.ScriptData name \"\(text)\": data-\(text) is the button's own, set by variant:, destructive: or size:; give the page's script a name of its own"
      )
      attribute = DataAttribute(name: name, value: value, fileID: fileID, line: line)
    }
  }
}
