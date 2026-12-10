import CiderKit
import TypedHTML

/// apple.com's footer at a page's end: its legal line, the company's name linking to `href`, or the words alone when
/// `href` is nil. Named for its set, as TypedHTML has `Footer` (decision 4).
public struct SiteFooter: FlowPart {
  let copyright: String
  let href: URLValue?
  let site: CallSite

  public init(
    copyright: String, href: URLValue?, fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(copyright, "SiteFooter copyright", "the company's name the legal line shows")
    self.copyright = copyright
    self.href = href
    self.site = site
  }

  public var content: [any Flow] {
    let words: [any Phrasing] = [Text(copyright)]
    let line: [any Phrasing] =
      if let href {
        [A(href: href, children: words, fileID: site.fileID, line: site.line)]
      } else {
        words
      }
    return [
      Footer(
        class: [Kit.footer],
        children: [
          Div(
            class: [Kit.footerContent],
            children: [
              Div(
                class: [Kit.footerLegal],
                children: [
                  P(
                    class: [Kit.footerCopyright], children: line, fileID: site.fileID,
                    line: site.line
                  )
                ], fileID: site.fileID, line: site.line)
            ], fileID: site.fileID, line: site.line)
        ], fileID: site.fileID, line: site.line)
    ]
  }
}
