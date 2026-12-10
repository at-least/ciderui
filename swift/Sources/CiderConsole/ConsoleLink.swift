import CiderKit
import TypedHTML

/// A console link, `<a class="cui-console-link">`; its `href`, words, `id` and `class` are the page's.
public struct ConsoleLink: PhrasingPart {
  public let content: [any Phrasing]

  public init(
    href: URLValue, id: ID? = nil, class: [Class] = [], children: [any Phrasing],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requirePageClasses(`class`, "ConsoleLink")
    content = [
      A(
        href: href, id: id, class: [Kit.link] + `class`, children: children, fileID: fileID,
        line: line)
    ]
  }
}
