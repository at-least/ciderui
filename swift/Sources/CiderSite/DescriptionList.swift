import CiderKit
import TypedHTML

/// apple.com's list of terms and their values (an order's details), a `<dl>` whose `id` and `class` (its width) are the
/// page's, each term and its value in a `<div>`, the row dl.css lays out by `dl > div > dt`. Of no items it writes the
/// `<dl>` empty, its id kept for a swap (ciderui decision 74).
public struct DescriptionList: FlowPart {
  public let content: [any Flow]

  public init(
    items: [Item], id: ID? = nil, class: [Class] = [], fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    CallSite(fileID: fileID, line: line).requirePageClasses(`class`, "DescriptionList")
    let rows = items.map { item in
      DlDiv(
        group: DlGroup(
          term: Dt(children: [item.term], fileID: fileID, line: line),
          detail: Dd(children: item.details, fileID: fileID, line: line)),
        fileID: fileID, line: line)
    }
    content = [
      Dl(id: id, class: [Kit.dl] + `class`, groups: .divs(rows), fileID: fileID, line: line)
    ]
  }

  /// A term (its words written empty when empty) and what it holds.
  public struct Item: Sendable {
    let term: String
    let details: [any Flow]

    public init(term: String, details: [any Flow]) {
      self.term = term
      self.details = details
    }
  }
}
