import CiderKit
import TypedHTML

/// apple.com's footer at a page's end: its legal line, the company's name linking to `href`, or the words alone when
/// `href` is nil: the global nav's counterpart at the page's foot (apple.com's global footer).
public struct GlobalFooter: FlowPart {
  public let content: [any Flow]

  public init(
    copyright: Words, href: URLValue?, fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    let words: [any Phrasing] = [site.text(of: copyright, named: "GlobalFooter copyright")]
    let legal: [any Phrasing] =
      if let href {
        [A(href: href, children: words, fileID: fileID, line: line)]
      } else {
        words
      }
    content = [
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
                    class: [Kit.footerCopyright], children: legal, fileID: fileID, line: line
                  )
                ], fileID: fileID, line: line)
            ], fileID: fileID, line: line)
        ], fileID: fileID, line: line)
    ]
  }
}
