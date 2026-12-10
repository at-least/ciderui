import CiderKit
import TypedHTML

/// Markdown's HTML styled by its elements, with no class inside (ciderui decision 54): its children are often one
/// `Raw`, the site's own.
public struct ConsoleProse: FlowPart {
  public let content: [any Flow]

  public init(children: [any Flow], fileID: StaticString = #fileID, line: UInt = #line) {
    content = [Div(class: [Kit.prose], children: children, fileID: fileID, line: line)]
  }
}
