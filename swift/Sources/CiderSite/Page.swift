import CiderKit
import TypedHTML

/// The page's own head comes after the set's stylesheet, so the page's own sheet wins over a part.
public struct Page: Sendable {
  public let document: Document

  public init(
    lang: LanguageTag, title: Words, stylesheet: URLValue, head: [any Metadata] = [],
    children: [any Flow], fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireURL(stylesheet, named: "Page stylesheet")
    let kit: [any Metadata] = [
      Meta(
        name: "viewport", content: "width=device-width, initial-scale=1", fileID: fileID, line: line
      ),
      Link(href: stylesheet, rel: "stylesheet", fileID: fileID, line: line),
    ]
    document = Document(
      lang: lang, head: Head(title: title, children: kit + head, fileID: fileID, line: line),
      body: Body(children: children, fileID: fileID, line: line), fileID: fileID, line: line)
  }
}
