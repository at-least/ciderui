import CiderKit
import TypedHTML

/// A link in running text, `<a class="cui-link">`; its `href`, words, `id` and `class` are the page's. Named for its
/// set, as TypedHTML has `Link` (decision 4).
public struct SiteLink: PhrasingPart {
  let href: URLValue
  let children: [any Phrasing]
  let page: PageAttributes
  let site: CallSite

  public init(
    href: URLValue, id: ID? = nil, class: [Class] = [], children: [any Phrasing],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requirePageClasses(`class`, "SiteLink")
    self.href = href
    self.children = children
    self.page = PageAttributes(id: id, class: `class`, aria: nil, hx: nil)
    self.site = site
  }

  public var content: [any Phrasing] {
    [
      A(
        href: href, id: page.id, class: [Kit.link] + page.class, children: children,
        fileID: site.fileID,
        line: site.line)
    ]
  }
}
