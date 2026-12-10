import CiderKit
import TypedHTML

public struct ConsoleCode: PhrasingPart {
  public let content: [any Phrasing]

  public init(
    id: ID? = nil, class: [Class] = [], children: [any Phrasing], fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requirePageClasses(`class`, "ConsoleCode")
    content = [
      Code(id: id, class: [Kit.code] + `class`, children: children, fileID: fileID, line: line)
    ]
  }
}
