import CiderKit
import TypedHTML

/// apple.com's line above a page, its words in the ribbon's one paragraph.
public struct Ribbon: FlowPart {
  let children: [any Phrasing]
  let site: CallSite

  public init(children: [any Phrasing], fileID: StaticString = #fileID, line: UInt = #line) {
    self.children = children
    self.site = CallSite(fileID: fileID, line: line)
  }

  public var content: [any Flow] {
    [
      Div(
        class: [Kit.ribbon],
        children: [
          Div(
            class: [Kit.ribbonContent],
            children: [P(children: children, fileID: site.fileID, line: site.line)],
            fileID: site.fileID, line: site.line)
        ], fileID: site.fileID, line: site.line)
    ]
  }
}
