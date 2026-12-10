import TypedHTML

/// A whole page of the site set: the document, its viewport, its title, the set's stylesheet and the page's own head
/// after it (a site's utilities' stylesheet, a script), so the page's own sheet wins over a part.
public struct Page: Sendable {
  let lang: String
  let title: String
  let stylesheet: URLValue
  let head: [any Metadata]
  let children: [any Flow]
  let site: CallSite

  /// `stylesheet`: where the site serves ciderui's `dist/site.css`, which this package does not carry yet (decision
  /// 14). `title` is the page's data, written empty when empty.
  public init(
    lang: String, title: String, stylesheet: URLValue, head: [any Metadata] = [],
    children: [any Flow],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(lang, "Page lang", "the page's language, such as \"en\" or \"zh-Hant\"")
    site.requireURL(stylesheet, "Page stylesheet", "the URL the site serves ciderui's site.css at")
    self.lang = lang
    self.title = title
    self.stylesheet = stylesheet
    self.head = head
    self.children = children
    self.site = site
  }

  public var document: Document {
    let kit: [any Metadata] = [
      Meta(
        name: "viewport", content: "width=device-width, initial-scale=1", fileID: site.fileID,
        line: site.line),
      Link(href: stylesheet, rel: "stylesheet", fileID: site.fileID, line: site.line),
    ]
    return Document(
      lang: lang,
      head: Head(title: title, children: kit + head, fileID: site.fileID, line: site.line),
      body: Body(children: children, fileID: site.fileID, line: site.line),
      fileID: site.fileID, line: site.line)
  }
}
