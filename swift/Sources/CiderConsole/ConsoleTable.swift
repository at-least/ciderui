import CiderKit
import TypedHTML

public struct ConsoleTable<Row>: FlowPart {
  public let content: [any Flow]
  let columns: [ConsoleTableColumn<Row>]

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
              scope: .col, class: column.figureClass, children: [column.label],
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

public struct ConsoleTableColumn<Row>: Sendable {
  let label: Words
  let figure: Bool
  let cell: @Sendable (Row) -> (any Flow)?
  let site: CallSite

  public init(
    label: Words, figure: Bool = false, fileID: StaticString = #fileID, line: UInt = #line,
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
