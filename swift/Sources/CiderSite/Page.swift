import CiderKit
import TypedHTML

/// Decision 111: the page writes its `<main id="main" tabindex="-1">`, the skip link's target, around `main:`;
/// `beforeMain:` stands before it (the global nav, a ribbon), `afterMain:` after it (the footer, scripts, dialogs).
/// The page's own head comes after the set's stylesheet, so the page's own sheet wins over a part.
public struct Page: Sendable {
  public let document: Document

  public init(
    lang: LanguageTag, title: Words, head: [any Metadata] = [], beforeMain: [any Flow] = [],
    main: [any Flow], mainClass: [Class] = [], afterMain: [any Flow] = [],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.check(lang, named: "Page lang")
    site.check(title, named: "Page title")
    site.requirePageClasses(mainClass, named: "Page mainClass")
    let kit: [any Metadata] = [
      Meta(
        name: "viewport", content: "width=device-width, initial-scale=1", fileID: fileID, line: line
      ),
      Link(href: URLValue(SiteStylesheet.path), rel: "stylesheet", fileID: fileID, line: line),
    ]
    let written = Main(
      id: MainLandmark.id, class: mainClass, tabindex: -1, children: main, fileID: fileID,
      line: line)
    document = Document(
      lang: lang, head: Head(title: title, children: kit + head, fileID: fileID, line: line),
      body: Body(children: beforeMain + [written] + afterMain, fileID: fileID, line: line),
      fileID: fileID, line: line)
  }
}
