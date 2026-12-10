@_spi(Raw) import TypedHTML

/// apple.com's list of terms and their values (an order's details), a `<dl>` whose `id` and `class` (its width) are the
/// page's, each term and its value in a `<div>`, the row dl.css lays out. Of no items it writes the `<dl>` empty, its
/// id kept for a swap (ciderui decision 74). Named for its set, as TypedHTML has `Dl` (decision 4). TypedHTML's `Dl`
/// writes no `<div>` around a group (its decision 22), so the rows are spliced in through `Raw` around elements
/// TypedHTML writes, and the page check does not see inside it (decision 6).
public struct SiteDl: Flow {
  let items: [DlItem]
  let page: PageAttributes
  let site: CallSite

  public init(
    items: [DlItem], id: ID? = nil, class: [Class] = [], fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    self.items = items
    self.page = PageAttributes(id: id, class: `class`, aria: nil, hx: nil)
    self.site = CallSite(fileID: fileID, line: line)
  }

  public func render(into writer: inout HTMLWriter) {
    let empty = Dl(id: page.id, class: [Kit.dl] + page.class, fileID: site.fileID, line: site.line)
      .render()
    let rows = items.map { item in
      "<div>" + term(item).render() + detail(item).render() + "</div>"
    }
    Raw(
      reason: "a dl's groups each in a div, which TypedHTML's Dl does not write",
      html: empty.dropLast("</dl>".count) + rows.joined() + "</dl>", fileID: site.fileID,
      line: site.line
    )
    .render(into: &writer)
  }

  /// The list as TypedHTML writes it, its groups not wrapped: what the tests' page check reads, the wrapping `<div>`s
  /// being none of its rules' business.
  var pieces: [any Flow] {
    [
      Dl(
        id: page.id, class: [Kit.dl] + page.class,
        groups: items.map { DlGroup(term: term($0), detail: detail($0)) }, fileID: site.fileID,
        line: site.line)
    ]
  }

  private func term(_ item: DlItem) -> Dt {
    Dt(children: [Text(item.term)], fileID: site.fileID, line: site.line)
  }

  private func detail(_ item: DlItem) -> Dd {
    Dd(children: item.details, fileID: site.fileID, line: site.line)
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
