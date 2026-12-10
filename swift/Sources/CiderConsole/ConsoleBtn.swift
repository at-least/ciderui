import CiderKit
import TypedHTML

/// App Store Connect's button, on a link or a button, which its `action` decides (decision 5). Its class, its
/// `data-variant`, `data-color` and `data-size` and its words are the part's; `id`, `class`, `aria`, `hx` and
/// `dataset` (a page's script's) are the page's.
public struct ConsoleBtn: PhrasingPart {
  public let content: [any Phrasing]

  /// `label`: the button's words; empty for the page's script to write, which only a button the script finds by its
  /// `id` may be (a confirmation's ok button, named by the action it confirms: ciderui decision 73). `icon`: the page's
  /// node (a Lucide icon, a sign-in's mark), set before the label. `variant` and `size` nil are the gray button at its
  /// medium height; `destructive` colors it as an action that removes.
  public init(
    label: String, action: ConsoleBtnAction, icon: (any Phrasing)? = nil,
    variant: ConsoleBtnVariant? = nil, size: ConsoleBtnSize? = nil, destructive: Bool = false,
    id: ID? = nil, class: [Class] = [], aria: ARIA? = nil, hx: Hx? = nil,
    dataset: [DataAttribute] = [], fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.require(
      !label.isEmpty || id != nil,
      "ConsoleBtn label is empty: give the words the button shows, or an id: by which the page's script writes them"
    )
    site.requirePageClasses(`class`, "ConsoleBtn")
    site.requirePageData(dataset, "ConsoleBtn", kits: ["color", "variant", "size"])
    var children: [any Phrasing] = icon.map { [$0] } ?? []
    children.append(Text(label))
    var kit: [DataAttribute] = []
    if destructive {
      kit.append(DataAttribute(name: "color", value: "error", fileID: fileID, line: line))
    }
    if let variant {
      kit.append(DataAttribute(name: "variant", value: variant.value, fileID: fileID, line: line))
    }
    if let size {
      kit.append(DataAttribute(name: "size", value: size.value, fileID: fileID, line: line))
    }
    let classes = [Kit.btn] + `class`
    switch action {
    case .link(let href):
      content = [
        A(
          href: href, id: id, class: classes, aria: aria, hx: hx, dataset: kit + dataset,
          children: children, fileID: fileID, line: line)
      ]
    case .button(let disabled), .submit(let disabled):
      content = [
        Button(
          disabled: disabled, type: action.buttonType, id: id, class: classes, aria: aria, hx: hx,
          dataset: kit + dataset, children: children, fileID: fileID, line: line)
      ]
    case .command(let command, let target, let disabled):
      content = [
        Button(
          command: command, commandfor: target, disabled: disabled, type: .button, id: id,
          class: classes, aria: aria, hx: hx, dataset: kit + dataset, children: children,
          fileID: fileID, line: line)
      ]
    }
  }
}

/// What a console button does, which decides its element (decision 5).
public enum ConsoleBtnAction: Sendable {
  /// A link to `href`, `<a>`: it navigates.
  case link(URLValue)
  /// `<button type="button">`: a script's or htmx's.
  case button(disabled: Bool = false)
  /// `<button type="submit">`: it submits its form, or closes a dialog's (`ConsoleDialog`'s actions).
  case submit(disabled: Bool = false)
  /// `<button type="button" command commandfor>`: it sends `command` to the element of id `for`, as `"show-modal"`
  /// opens a `ConsoleDialog` with no script.
  case command(String, for: ID, disabled: Bool = false)

  var buttonType: ButtonType {
    if case .submit = self { .submit } else { .button }
  }
}

/// The button's look: nil is the gray one, which writes no `data-variant`.
public enum ConsoleBtnVariant: Sendable {
  case filled
  case plain

  @available(*, unavailable, message: "the gray button is the default: leave variant out")
  public static var gray: ConsoleBtnVariant { .filled }

  var value: String {
    switch self {
    case .filled: "filled"
    case .plain: "plain"
    }
  }
}

/// The button's height: nil is the medium one, which writes no `data-size`.
public enum ConsoleBtnSize: Sendable {
  case small
  case large

  @available(*, unavailable, message: "the medium button is the default: leave size out")
  public static var medium: ConsoleBtnSize { .small }

  var value: String {
    switch self {
    case .small: "sm"
    case .large: "lg"
    }
  }
}
