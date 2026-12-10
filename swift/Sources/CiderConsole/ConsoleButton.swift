import CiderKit
import TypedHTML

public struct ConsoleButton: PhrasingPart {
  public let content: [any Phrasing]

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

  public enum Action: Sendable {
    case link(URLValue)
    case button(disabled: Bool = false)
    case submit(disabled: Bool = false, value: String? = nil)
    case command(String, for: ID, disabled: Bool = false)
  }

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

  enum OwnData {
    static let color: StaticString = "color"
    static let variant: StaticString = "variant"
    static let size: StaticString = "size"
    static let names = [color, variant, size].map(\.description)
  }

  /// A name the button writes itself traps whether it writes it this time or not, as a page's would draw the button.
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
