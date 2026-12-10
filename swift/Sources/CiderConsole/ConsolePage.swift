import CiderKit
import TypedHTML

public struct ConsolePage: Sendable {
  public let document: Document

  /// `overlays` (its `ConsoleDialog`s) are written after the content, outside the `<main>` a page's script may swap.
  public init(
    lang: LanguageTag, stylesheet: URLValue, head: [any Metadata] = [],
    scheme: ConsoleScheme? = nil,
    content: ConsoleContent, overlays: [any Flow] = [], fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireURL(stylesheet, named: "ConsolePage stylesheet")
    let kit: [any Metadata] = [
      Meta(
        name: "viewport", content: "width=device-width, initial-scale=1", fileID: fileID, line: line
      ),
      Link(href: stylesheet, rel: "stylesheet", fileID: fileID, line: line),
    ]
    document = Document(
      class: scheme.map { [$0.class] } ?? [], lang: lang,
      head: Head(title: content.pageTitle, children: kit + head, fileID: fileID, line: line),
      body: Body(class: [Kit.page], children: [content] + overlays, fileID: fileID, line: line),
      fileID: fileID, line: line)
  }
}
