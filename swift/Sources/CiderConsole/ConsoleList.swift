import CiderKit
import TypedHTML

/// A card of rows, each a title, a detail and the row's own controls. Of no rows it writes nothing: the page shows a
/// `ConsoleEmpty` in its place (ciderui decision 74).
public struct ConsoleList: FlowPart {
  public let content: [any Flow]

  public init(rows: [ConsoleListRow], fileID: StaticString = #fileID, line: UInt = #line) {
    guard !rows.isEmpty else {
      content = []
      return
    }
    let site = CallSite(fileID: fileID, line: line)
    content = [
      Div(
        class: [Kit.list],
        children: rows.map { row in
          let words =
            site.optionalSpan(Kit.listTitle, row.title)
            + site.optionalSpan(Kit.listDetail, row.detail)
          return Div(
            class: [Kit.listRow], children: words.map { $0 as any Flow } + row.children,
            fileID: fileID, line: line)
        }, fileID: fileID, line: line)
    ]
  }
}

/// One row: its title and its detail, none when empty, then its controls or lines.
public struct ConsoleListRow: Sendable {
  let title: String
  let detail: String?
  let children: [any Flow]

  public init(title: String, detail: String? = nil, children: [any Flow] = []) {
    self.title = title
    self.detail = detail
    self.children = children
  }
}
