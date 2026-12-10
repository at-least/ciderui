import CiderKit
import TypedHTML

/// A table whose rows stack on a phone, each cell after the first named by its column. Its rows are in the page's
/// `<tbody>`, whose `id`, `class` and `hx` are the page's (a swap's target); `row(_:)` writes one row alone, for a
/// response that swaps it.
public struct ConsoleTable: FlowPart {
  public let content: [any Flow]
  let columns: [ConsoleTableColumn]

  /// `column` and `otherColumns`: one at least. Each row holds a cell for each column; a row of another number traps
  /// on the row's own line.
  public init(
    column: ConsoleTableColumn, otherColumns: [ConsoleTableColumn] = [], rows: [ConsoleTableRow],
    body: ConsoleTableBody = ConsoleTableBody(), fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let columns = [column] + otherColumns
    for row in rows {
      row.site.require(
        row.cells.count == columns.count,
        "ConsoleTableRow has \(row.cells.count) cells for \(columns.count) columns: give a cell for each column, nil for one that says nothing"
      )
    }
    let head = Thead(
      rows: [
        Tr(
          cells: columns.map { column in
            Th(
              scope: .col, class: column.figureClass, children: [Text(column.label)],
              fileID: column.site.fileID, line: column.site.line)
          }, fileID: fileID, line: line)
      ], fileID: fileID, line: line)
    content = [
      Table(
        class: [Kit.table],
        dataset: [DataAttribute(name: "stack", value: "", fileID: fileID, line: line)],
        head: head,
        rows: .bodies([
          Tbody(
            id: body.id, class: body.class, hx: body.hx,
            rows: rows.map { Self.row($0, columns) }, fileID: body.site.fileID,
            line: body.site.line)
        ]), fileID: fileID, line: line)
    ]
    self.columns = columns
  }

  /// One row as this table writes it.
  public func row(_ row: ConsoleTableRow) -> Tr {
    row.site.require(
      row.cells.count == columns.count,
      "ConsoleTableRow has \(row.cells.count) cells for \(columns.count) columns: give a cell for each column, nil for one that says nothing"
    )
    return Self.row(row, columns)
  }

  private static func row(_ row: ConsoleTableRow, _ columns: [ConsoleTableColumn]) -> Tr {
    let site = row.site
    return Tr(
      cells: zip(row.cells, columns).enumerated().map { place, pair in
        let (cell, column) = pair
        var dataset: [DataAttribute] = []
        if cell == nil {
          dataset.append(
            DataAttribute(name: "empty", value: "", fileID: site.fileID, line: site.line))
        }
        if place > 0 {
          dataset.append(
            DataAttribute(name: "label", value: column.label, fileID: site.fileID, line: site.line))
        }
        return Td(
          class: column.figureClass, dataset: dataset, children: [cell ?? Text("—")],
          fileID: site.fileID, line: site.line)
      }, fileID: site.fileID, line: site.line)
  }
}

/// A column: its header's words and whether it holds figures, set at the cell's end.
public struct ConsoleTableColumn: Sendable {
  let label: String
  let figure: Bool
  let site: CallSite

  public init(
    label: String, figure: Bool = false, fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(label, "ConsoleTableColumn label", "the column's header")
    self.label = label
    self.figure = figure
    self.site = site
  }

  var figureClass: [Class] {
    figure ? [Kit.tableFigure] : []
  }
}

/// A row's cells, one for each column: nil for a cell that says nothing, which the table writes "—" and leaves out of
/// its stacked row on a phone. A row is drawn selected while a cell's own `ConsoleCheckbox` is checked.
public struct ConsoleTableRow: Sendable {
  let cells: [(any Flow)?]
  let site: CallSite

  public init(cells: [(any Flow)?], fileID: StaticString = #fileID, line: UInt = #line) {
    self.cells = cells
    self.site = CallSite(fileID: fileID, line: line)
  }
}

/// The page's `<tbody>`: its `id` (a swap's target), `class` and `hx`.
public struct ConsoleTableBody: Sendable {
  let id: ID?
  let `class`: [Class]
  let hx: Hx?
  let site: CallSite

  public init(
    id: ID? = nil, class: [Class] = [], hx: Hx? = nil, fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requirePageClasses(`class`, "ConsoleTableBody")
    self.id = id
    self.class = `class`
    self.hx = hx
    self.site = site
  }
}

/// A cell's words: its label, a link where `href` is set (the whole row its target, as a row has one link), and a
/// quieter detail line under it. An empty label (a record of no name) writes no words and so no link.
public struct ConsoleTableCell: PhrasingPart {
  public let content: [any Phrasing]

  public init(
    href: URLValue? = nil, label: String, detail: String? = nil, fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    var words: [any Phrasing] = []
    if !label.isEmpty {
      if let href {
        words.append(
          A(
            href: href, class: [Kit.tableLink], children: [Text(label)], fileID: fileID, line: line)
        )
      } else {
        words.append(Text(label))
      }
    }
    content = words + site.optionalSpan(Kit.tableDetail, detail)
  }
}
