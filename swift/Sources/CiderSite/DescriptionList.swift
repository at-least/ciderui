import CiderKit
import TypedHTML

/// Each term and its value in a `<div>`: dl.css lays out by `dl > div > dt`.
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

  public struct Item: Sendable {
    let term: String
    let details: [any Flow]

    public init(term: String, details: [any Flow]) {
      self.term = term
      self.details = details
    }
  }
}
