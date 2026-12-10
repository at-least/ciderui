import CiderKit
import TypedHTML

public struct ConsoleSection: FlowPart {
  public let content: [any Flow]

  public init(
    title: String, detail: String? = nil, children: [any Flow], fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    let heading = H2(
      class: [ConsoleTypeStyle.h4Emph.class], children: [title], fileID: fileID, line: line)
    content = [
      Section(
        class: [Kit.section], children: [site.header([heading], detail: detail)] + children,
        fileID: fileID, line: line)
    ]
  }
}
