import CiderKit
import TypedHTML

/// A whole page of the site set: the document, its viewport, its title, the set's stylesheet and the page's own head
/// after it (a site's utilities' stylesheet, a script), so the page's own sheet wins over a part.
public struct Page: Sendable {
  public let document: Document

  /// `lang`: TypedHTML's `Document` takes it here, so a tag BCP 47 refuses, empty included, traps on this line.
  /// `stylesheet`: where the site serves ciderui's `dist/site.css`, which this package does not carry yet (decision
  /// 14). `title` is the page's data, written empty when empty.
  public init(
    lang: LanguageTag, title: String, stylesheet: URLValue, head: [any Metadata] = [],
    children: [any Flow], fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireURL(stylesheet, "Page stylesheet", "the URL the site serves ciderui's site.css at")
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
