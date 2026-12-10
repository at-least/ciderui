import CiderKit
import TypedHTML

/// apple.com's line above a page, its words in the ribbon's one paragraph.
public struct Ribbon: FlowPart {
  public let content: [any Flow]

  public init(children: [any Phrasing], fileID: StaticString = #fileID, line: UInt = #line) {
    content = [
      Div(
        class: [Kit.ribbon],
        children: [
          Div(
            class: [Kit.ribbonContent],
            children: [P(children: children, fileID: fileID, line: line)],
            fileID: fileID, line: line)
        ], fileID: fileID, line: line)
    ]
  }
}
