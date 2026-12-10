import CiderKit
import TypedHTML

/// The text a site does not write element by element (markdown's HTML, an album's introduction), styled by its
/// elements with no class inside (ciderui decision 48): its children are often one `Raw`.
public struct Prose: FlowPart {
  public let content: [any Flow]

  public init(children: [any Flow], fileID: StaticString = #fileID, line: UInt = #line) {
    content = [Div(class: [Kit.prose], children: children, fileID: fileID, line: line)]
  }
}
