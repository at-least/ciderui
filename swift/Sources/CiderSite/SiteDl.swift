import CiderKit
import TypedHTML

/// apple.com's list of terms and their values (an order's details), a `<dl>` whose `id` and `class` (its width) are the
/// page's, each term and its value in a `<div>`, the row dl.css lays out by `dl > div > dt`. Of no items it writes the
/// `<dl>` empty, its id kept for a swap (ciderui decision 74). Named for its set, as TypedHTML has `Dl` (decision 4).
public struct SiteDl: FlowPart {
  let items: [DlItem]
  let page: PageAttributes
  let site: CallSite

  public init(
    items: [DlItem], id: ID? = nil, class: [Class] = [], fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requirePageClasses(`class`, "SiteDl")
    self.items = items
    self.page = PageAttributes(id: id, class: `class`, aria: nil, hx: nil)
    self.site = site
  }

  public var content: [any Flow] {
    let rows = items.map { item in
      DlDiv(
        group: DlGroup(
          term: Dt(children: [Text(item.term)], fileID: site.fileID, line: site.line),
          detail: Dd(children: item.details, fileID: site.fileID, line: site.line)),
        fileID: site.fileID, line: site.line)
    }
    return [
      Dl(
        id: page.id, class: [Kit.dl] + page.class, groups: .divs(rows), fileID: site.fileID,
        line: site.line)
    ]
  }
}

/// A term (its words written empty when empty) and what it holds.
public struct DlItem: Sendable {
  let term: String
  let details: [any Flow]

  public init(term: String, details: [any Flow]) {
    self.term = term
    self.details = details
  }
}
