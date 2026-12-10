import CiderKit
import TypedHTML

/// A whole console page: the document, its `<body>` `cui-console-page`, linking the set's stylesheet, its title the
/// content's, then, with a sidebar whose wordmark is another word, that wordmark ("Jobs - Acme", as apple.com writes
/// "iPhone - Apple"; ciderui decision 57), and its overlays after the content.
public struct ConsolePage: Sendable {
  public let document: Document

  /// `lang`: TypedHTML's `Document` takes it here, so a tag BCP 47 refuses traps on this line. `stylesheet`: where the
  /// site serves ciderui's `dist/console.css` (decision 14). `head`: what the head adds after it. `scheme`: nil follows
  /// the system's appearance (ciderui decision 35). `overlays`: what the page shows over its content, written after
  /// it in `<body>`, outside the `<main>` a page's script may swap: its `ConsoleDialog`s.
  public init(
    lang: LanguageTag, stylesheet: URLValue, head: [any Metadata] = [],
    scheme: ConsoleScheme? = nil,
    content: ConsoleContent, overlays: [any Flow] = [], fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireURL(
      stylesheet, "ConsolePage stylesheet", "the URL the site serves ciderui's console.css at")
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
