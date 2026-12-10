import CiderKit
import TypedHTML

/// The text a site does not write element by element (markdown's HTML, an album's introduction), styled by its
/// elements with no class inside (ciderui decision 48): its children are often one `Raw`.
public struct Prose: FlowPart {
  let children: [any Flow]
  let site: CallSite

  public init(children: [any Flow], fileID: StaticString = #fileID, line: UInt = #line) {
    self.children = children
    self.site = CallSite(fileID: fileID, line: line)
  }

  public var content: [any Flow] {
    [Div(class: [Kit.prose], children: children, fileID: site.fileID, line: site.line)]
  }
}
