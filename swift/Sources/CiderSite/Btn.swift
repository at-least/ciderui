import CiderKit
import TypedHTML

/// apple.com's pill, on a link or a button, which its `action` decides (decision 5): `.link(_:)` writes `<a href>`,
/// `.button(disabled:)` and `.submit(disabled:)` a `<button>` of that type. Its classes, its `data-variant` and
/// `data-size` and its words are the part's; `id`, `class`, `aria` and `hx` are the page's.
public struct Btn: PhrasingPart {
  let label: String
  let action: BtnAction
  let icon: (any Phrasing)?
  let variant: BtnVariant?
  let size: BtnSize?
  let fullWidth: Bool
  let page: PageAttributes
  let site: CallSite

  /// `icon`: the page's node (Google's G, a spinner, `Lucide.check()`), set half an em before the label, centred on
  /// it, 1em square. `variant` and `size` nil are the primary pill at its medium height, which write no attribute.
  public init(
    label: String, action: BtnAction, icon: (any Phrasing)? = nil, variant: BtnVariant? = nil,
    size: BtnSize? = nil, fullWidth: Bool = false, id: ID? = nil, class: [Class] = [],
    aria: ARIA? = nil, hx: Hx? = nil, fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(label, "Btn label", "the words the button shows")
    site.requirePageClasses(`class`, "Btn")
    self.label = label
    self.action = action
    self.icon = icon
    self.variant = variant
    self.size = size
    self.fullWidth = fullWidth
    self.page = PageAttributes(id: id, class: `class`, aria: aria, hx: hx)
    self.site = site
  }

  public var content: [any Phrasing] {
    var children: [any Phrasing] = []
    if let icon {
      children.append(icon)
    }
    children.append(Text(label))
    var dataset: [DataAttribute] = []
    if let size {
      dataset.append(
        DataAttribute(name: "size", value: size.value, fileID: site.fileID, line: site.line))
    }
    if let variant {
      dataset.append(
        DataAttribute(name: "variant", value: variant.value, fileID: site.fileID, line: site.line))
    }
    let classes = (fullWidth ? [Kit.btn, Kit.btnFullWidth] : [Kit.btn]) + page.class
    switch action {
    case .link(let href):
      return [
        A(
          href: href, id: page.id, class: classes, aria: page.aria, hx: page.hx, dataset: dataset,
          children: children, fileID: site.fileID, line: site.line)
      ]
    case .button(let disabled), .submit(let disabled):
      return [
        Button(
          disabled: disabled, type: action.buttonType, id: page.id, class: classes,
          aria: page.aria, hx: page.hx, dataset: dataset, children: children, fileID: site.fileID,
          line: site.line)
      ]
    }
  }
}

/// What a pill does, which decides its element (decision 5).
public enum BtnAction: Sendable {
  /// A link to `href`, `<a>`: it navigates.
  case link(URLValue)
  /// `<button type="button">`: a script's or htmx's.
  case button(disabled: Bool = false)
  /// `<button type="submit">`: it submits its form.
  case submit(disabled: Bool = false)

  var buttonType: ButtonType {
    if case .submit = self { .submit } else { .button }
  }
}

/// The pill's look among apple.com's: nil is the primary one, which writes no `data-variant`.
public enum BtnVariant: Sendable {
  case secondary
  case secondaryNeutral

  @available(*, unavailable, message: "the primary pill is the default: leave variant out")
  public static var primary: BtnVariant { .secondary }

  var value: String {
    switch self {
    case .secondary: "secondary"
    case .secondaryNeutral: "secondary-neutral"
    }
  }
}

/// The pill's height among apple.com's: nil is the medium one, which writes no `data-size`.
public enum BtnSize: Sendable {
  case large

  @available(*, unavailable, message: "the medium pill is the default: leave size out")
  public static var medium: BtnSize { .large }

  var value: String {
    switch self {
    case .large: "lg"
    }
  }
}

/// The page's own attributes on an element a part builds: what ciderui's parts keep of the page's element.
struct PageAttributes: Sendable {
  let id: ID?
  let `class`: [Class]
  let aria: ARIA?
  let hx: Hx?
}
