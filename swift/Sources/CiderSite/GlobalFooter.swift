import CiderKit
import TypedHTML

/// apple.com's footer at a page's end: its legal line, the company's name linking to `href`, or the words alone when
/// `href` is nil: the global nav's counterpart at the page's foot (apple.com's global footer).
public struct GlobalFooter: FlowPart {
  let copyright: String
  let href: URLValue?
  let site: CallSite

  public init(
    copyright: Words, href: URLValue?, fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    self.copyright = site.text(of: copyright, "GlobalFooter copyright")
    self.href = href
    self.site = site
  }

  public var content: [any Flow] {
    let words: [any Phrasing] = [copyright]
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
