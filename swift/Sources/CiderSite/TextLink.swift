import CiderKit
import TypedHTML

public struct TextLink: PhrasingPart {
  public let content: [any Phrasing]

  public init(
    href: URLValue, id: ID? = nil, class: [Class] = [], children: [any Phrasing],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    CallSite(fileID: fileID, line: line).requirePageClasses(`class`, "TextLink")
    content = [
      A(
        href: href, id: id, class: [Kit.link] + `class`, children: children, fileID: fileID,
        line: line)
    ]
  }
}
