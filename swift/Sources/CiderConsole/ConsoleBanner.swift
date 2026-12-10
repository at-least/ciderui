import CiderIcons
import CiderKit
import TypedHTML

/// A notice across the top of a page's content: its color's icon, its title, its body and its actions. Of no title,
/// body or actions it writes nothing (ciderui decision 74). `.error` makes it `role="alert"`, announced when it
/// appears; the other colors `role="status"`.
public struct ConsoleBanner: FlowPart {
  public let content: [any Flow]

  public init(
    color: ConsoleColor, title: String? = nil, body: [any Flow] = [], actions: [any Phrasing] = [],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    guard !(title ?? "").isEmpty || !body.isEmpty || !actions.isEmpty else {
      content = []
      return
    }
    var words = site.optionalP(Kit.bannerTitle, title)
    if !body.isEmpty {
      words.append(Div(class: [Kit.bannerBody], children: body, fileID: fileID, line: line))
    }
    if !actions.isEmpty {
      words.append(P(class: [Kit.bannerActions], children: actions, fileID: fileID, line: line))
    }
    // one glyph per color, so a reader learns it once: SF Symbols' info.circle, checkmark.circle,
    // exclamationmark.triangle and exclamationmark.circle in Lucide
    let icon: Lucide.Icon =
      switch color {
      case .info: Lucide.info
      case .success: Lucide.circleCheck
      case .warning: Lucide.triangleAlert
      case .error: Lucide.circleAlert
      }
    content = [
      Div(
        class: [Kit.banner], role: color == .error ? .alert : .status,
        dataset: [DataAttribute(name: "color", value: color.value, fileID: fileID, line: line)],
        children: [
          icon([Kit.bannerIcon], fileID, line), Div(children: words, fileID: fileID, line: line),
        ], fileID: fileID, line: line)
    ]
  }
}
