import CiderIcons
import CiderKit
import TypedHTML

/// What a list or a table shows when it has nothing (an empty chart is `ConsoleChart`'s `empty`).
public struct ConsoleEmpty: FlowPart {
  public let content: [any Flow]

  /// `detail` says what to do next.
  public init(
    size: ConsoleEmptySize, title: String, detail: String? = nil, fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(title, "ConsoleEmpty title", "the words that say there is nothing")
    var inside: [any Flow] = []
    if size == .large {
      inside.append(Lucide.inbox(class: [Kit.emptyIcon], fileID: fileID, line: line))
    }
    inside.append(P(class: [Kit.emptyTitle], children: [Text(title)], fileID: fileID, line: line))
    inside += site.optionalP(Kit.emptyDetail, detail)
    content = [
      Div(
        class: [Kit.empty],
        dataset: [DataAttribute(name: "size", value: size.value, fileID: fileID, line: line)],
        children: inside, fileID: fileID, line: line)
    ]
  }
}

/// Where the empty state stands, which sets its size.
public enum ConsoleEmptySize: Sendable {
  /// In a card: small, on its own gray inset.
  case small
  /// A whole page: large, on the page's ground, with an icon.
  case large

  var value: String {
    switch self {
    case .small: "sm"
    case .large: "lg"
    }
  }
}
