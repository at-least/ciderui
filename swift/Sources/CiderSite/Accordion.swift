import CiderKit
import TypedHTML

/// apple.com's questions and answers, each a `<details>`: it writes no element of its own, its items being the page's
/// to place. None writes nothing (ciderui decision 74: data never traps).
public struct Accordion: FlowPart {
  let items: [AccordionItem]
  let site: CallSite

  public init(items: [AccordionItem], fileID: StaticString = #fileID, line: UInt = #line) {
    self.items = items
    self.site = CallSite(fileID: fileID, line: line)
  }

  public var content: [any Flow] {
    items.map { item in
      Details(
        class: [Kit.accordionItem],
        summary: Summary(
          class: [Kit.accordionTitle], children: [Text(item.title), Glyph.disclosure(site)],
          fileID: site.fileID, line: site.line),
        children: [
          Div(
            class: [Kit.accordionAnswer], children: item.children, fileID: site.fileID,
            line: site.line)
        ],
        fileID: site.fileID, line: site.line)
    }
  }
}

/// One question, its `title` the summary's words (empty words are written empty), and its answer.
public struct AccordionItem: Sendable {
  let title: String
  let children: [any Flow]

  public init(title: String, children: [any Flow]) {
    self.title = title
    self.children = children
  }
}
