import CiderKit
import TypedHTML

public struct PillButton: PhrasingPart {
  public let content: [any Phrasing]

  public init(
    label: Words, action: Action, icon: (any Phrasing)? = nil, variant: Variant? = nil,
    size: Size? = nil, fullWidth: Bool = false, id: ID? = nil, class: [Class] = [],
    aria: ARIA? = nil, hx: Hx? = nil, fileID: StaticString = #fileID, line: UInt = #line
  ) {
    CallSite(fileID: fileID, line: line).requirePageClasses(`class`, "PillButton")
    let children: [any Phrasing] = (icon.map { [$0] } ?? []) + [label]
    var dataset: [DataAttribute] = []
    if let size {
      dataset.append(DataAttribute(name: "size", value: size.value, fileID: fileID, line: line))
    }
    if let variant {
      dataset.append(
        DataAttribute(name: "variant", value: variant.value, fileID: fileID, line: line))
    }
    let classes = (fullWidth ? [Kit.btn, Kit.btnFullWidth] : [Kit.btn]) + `class`
    switch action {
    case .link(let href):
      content = [
        A(
          href: href, id: id, class: classes, aria: aria, hx: hx, dataset: dataset,
          children: children, fileID: fileID, line: line)
      ]
    case .button(let disabled), .submit(let disabled):
      content = [
        Button(
          disabled: disabled, type: action.buttonType, id: id, class: classes, aria: aria, hx: hx,
          dataset: dataset, children: children, fileID: fileID, line: line)
      ]
    }
  }

  public enum Action: Sendable {
    case link(URLValue)
    case button(disabled: Bool = false)
    case submit(disabled: Bool = false)

    var buttonType: ButtonType {
      if case .submit = self { .submit } else { .button }
    }
  }

  public enum Variant: Sendable {
    case secondary
    case secondaryNeutral

    @available(*, unavailable, message: "the primary pill is the default: leave variant out")
    public static var primary: Variant { .secondary }

    var value: String {
      switch self {
      case .secondary: "secondary"
      case .secondaryNeutral: "secondary-neutral"
      }
    }
  }

  public enum Size: Sendable {
    case large

    @available(*, unavailable, message: "the medium pill is the default: leave size out")
    public static var medium: Size { .large }

    var value: String {
      switch self {
      case .large: "lg"
      }
    }
  }
}
