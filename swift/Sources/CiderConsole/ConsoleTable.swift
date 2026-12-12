import CiderKit
import TypedHTML

public struct ConsoleTable<Row>: FlowPart {
  public let content: [any Flow]
  /// The `<tbody>` the table writes, alone: a reply that swaps the rows renders it.
  public let tbody: Tbody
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
    let tbody = Tbody(
      id: body.id, class: body.class, hx: body.hx,
      rows: rows.map { Self.row($0, columns: columns, site: site) }, fileID: body.site.fileID,
      line: body.site.line)
    content = [
      Table(
        class: [Kit.table],
        dataset: [DataAttribute(name: "stack", value: "", fileID: fileID, line: line)],
        head: head, rows: .bodies([tbody]), fileID: fileID, line: line)
    ]
    self.tbody = tbody
    self.columns = columns
  }

  public func row(_ row: Row, fileID: StaticString = #fileID, line: UInt = #line) -> Tr {
    Self.row(row, columns: columns, site: CallSite(fileID: fileID, line: line))
  }

  private static func row(_ row: Row, columns: [ConsoleTableColumn<Row>], site: CallSite) -> Tr {
    Tr(
      cells: columns.enumerated().map { place, column in
        let dataset =
          place > 0
          ? [
            DataAttribute(
              name: "label", value: column.label, fileID: column.site.fileID,
              line: column.site.line)
          ] : []
        return Td(
          class: column.figureClass, dataset: dataset, children: [column.cell(row) ?? "—"],
          fileID: column.site.fileID, line: column.site.line)
      }, fileID: site.fileID, line: site.line)
  }
}

public struct ConsoleTableColumn<Row>: Sendable {
  let label: Words
  let isFigure: Bool
  let cell: @Sendable (Row) -> (any Flow)?
  let site: CallSite

  public init(
    label: Words, isFigure: Bool = false, fileID: StaticString = #fileID, line: UInt = #line,
    cell: @escaping @Sendable (Row) -> (any Flow)?
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.check(label, named: "ConsoleTableColumn label")
    self.label = label
    self.isFigure = isFigure
    self.cell = cell
    self.site = site
  }

  var figureClass: [Class] {
    isFigure ? [Kit.tableFigure] : []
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
    site.check(id, named: "ConsoleTableBody id")
    site.requirePageClasses(`class`, named: "ConsoleTableBody class")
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
    if let href {
      // Decision 74: a record of a blank name still links, its href the words, so the row keeps its way and a name.
      let text = label.allSatisfy(\.isWhitespace) ? Self.text(of: href) : label
      words.append(
        A(href: href, class: [Kit.tableLink], children: [text], fileID: fileID, line: line))
    } else if !label.isEmpty {
      words.append(label)
    }
    content = words + site.optionalSpan(Kit.tableDetail, words: detail)
  }

  /// TypedHTML gives a `URLValue`'s text to no reader but its element (decision 92): its one stored `value`, read by
  /// reflection and held by `consoleDataRendersWhateverItIs`'s cell of no label.
  private static func text(of href: URLValue) -> String {
    Mirror(reflecting: href).children.first { $0.label == "value" }?.value as? String ?? ""
  }
}
