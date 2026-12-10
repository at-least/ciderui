import CiderKit
import TypedHTML

/// A table of the page's records, `Row`, whose rows stack on a phone, each cell after the first named by its column.
/// Each column writes its cell of a record (decision 21), so every row has a cell for each column. Its rows are in the
/// page's `<tbody>`, whose `id`, `class` and `hx` are the page's (a swap's target); `row(_:)` writes one row alone,
/// for a response that swaps it.
public struct ConsoleTable<Row>: FlowPart {
  public let content: [any Flow]
  let columns: [ConsoleTableColumn<Row>]

  /// `column` and `otherColumns`: one at least. `rows`: the records, one row each; none writes the body empty, its id
  /// kept for a swap (ciderui decision 74).
  public init(
    column: ConsoleTableColumn<Row>, otherColumns: [ConsoleTableColumn<Row>] = [], rows: [Row],
    body: ConsoleTableBody = ConsoleTableBody(), fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let columns = [column] + otherColumns
    let site = CallSite(fileID: fileID, line: line)
    let head = Thead(
      rows: [
        Tr(
          cells: columns.map { column in
            Th(
              scope: .col, class: column.figureClass, children: ["\(column.label)" as Words],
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
            rows: rows.map { Self.row($0, columns, site) }, fileID: body.site.fileID,
            line: body.site.line)
        ]), fileID: fileID, line: line)
    ]
    self.columns = columns
  }

  /// One row as this table writes it, its `<tr>` naming this call's line.
  public func row(_ row: Row, fileID: StaticString = #fileID, line: UInt = #line) -> Tr {
    Self.row(row, columns, CallSite(fileID: fileID, line: line))
  }

  private static func row(_ row: Row, _ columns: [ConsoleTableColumn<Row>], _ site: CallSite) -> Tr
  {
    Tr(
      cells: columns.enumerated().map { place, column in
        let cell = column.cell(row)
        var dataset: [DataAttribute] = []
        if cell == nil {
          dataset.append(
            DataAttribute(
              name: "empty", value: "", fileID: column.site.fileID, line: column.site.line))
        }
        if place > 0 {
          dataset.append(
            DataAttribute(
              name: "label", value: column.label, fileID: column.site.fileID,
              line: column.site.line))
        }
        return Td(
          class: column.figureClass, dataset: dataset, children: [cell ?? "—"],
          fileID: column.site.fileID, line: column.site.line)
      }, fileID: site.fileID, line: site.line)
  }
}

/// A column: its header's words, whether it holds figures (set at the cell's end), and the cell it writes of a
/// record: nil for a cell that says nothing, which the table writes "—" and leaves out of its stacked row on a phone.
/// A row is drawn selected while a cell's own `ConsoleCheckbox` is checked. Its cells' elements name this column's
/// line.
public struct ConsoleTableColumn<Row>: Sendable {
  /// The header's words, never empty: written as `Words`, they trap where the table writes them, naming this line; a
  /// `String`, as each stacked cell repeats them in its `data-label` and TypedHTML's `Words` cannot be read (decision
  /// 16).
  let label: String
  let figure: Bool
  let cell: @Sendable (Row) -> (any Flow)?
  let site: CallSite

  public init(
    label: String, figure: Bool = false, fileID: StaticString = #fileID, line: UInt = #line,
    cell: @escaping @Sendable (Row) -> (any Flow)?
  ) {
    let site = CallSite(fileID: fileID, line: line)
    self.label = label
    self.figure = figure
    self.cell = cell
    self.site = site
  }

  var figureClass: [Class] {
    figure ? [Kit.tableFigure] : []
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
          A(href: href, class: [Kit.tableLink], children: [label], fileID: fileID, line: line))
      } else {
        words.append(label)
      }
    }
    content = words + site.optionalSpan(Kit.tableDetail, detail)
  }
}
