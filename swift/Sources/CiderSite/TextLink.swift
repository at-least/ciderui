import CiderKit
import TypedHTML

public struct TextLink: PhrasingPart {
  public let content: [any Phrasing]

  public init(
    href: URLValue, id: ID? = nil, class: [Class] = [], children: [any Phrasing],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.check(id, named: "TextLink id")
    site.requirePageClasses(`class`, named: "TextLink class")
    content = [
      A(
        href: href, id: id, class: [Kit.link] + `class`, children: children, fileID: fileID,
        line: line)
    ]
  }
}
