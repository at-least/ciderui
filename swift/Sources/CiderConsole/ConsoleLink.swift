import CiderKit
import TypedHTML

public struct ConsoleLink: PhrasingPart {
  public let content: [any Phrasing]

  public init(
    href: URLValue, download: String? = nil, id: ID? = nil, class: [Class] = [],
    children: [any Phrasing], fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.check(id, named: "ConsoleLink id")
    site.requirePageClasses(`class`, named: "ConsoleLink class")
    content = [
      A(
        href: href, download: download, id: id, class: [Kit.link] + `class`, children: children,
        fileID: fileID,
        line: line)
    ]
  }
}
