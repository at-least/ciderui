import CiderKit
import TypedHTML

/// A block on the card's ground, its header (a title and actions, each none when empty) above its children.
public struct ConsoleCard: FlowPart {
  public let content: [any Flow]

  /// `title`: the header's words, or a link (an order's code that opens it). `actions`: the header's controls at its
  /// end (a plain `ConsoleButton`, "See All").
  public init(
    title: [any Phrasing] = [], actions: [any Phrasing] = [], children: [any Flow] = [],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    var blocks: [any Flow] = []
    if !title.isEmpty || !actions.isEmpty {
      var head: [any Flow] = []
      if !title.isEmpty {
        head.append(P(class: [Kit.cardTitle], children: title, fileID: fileID, line: line))
      }
      head += actions.map { $0 as any Flow }
      blocks.append(Div(class: [Kit.cardHeader], children: head, fileID: fileID, line: line))
    }
    content = [Div(class: [Kit.card], children: blocks + children, fileID: fileID, line: line)]
  }
}
