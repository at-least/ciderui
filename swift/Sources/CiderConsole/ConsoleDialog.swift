import CiderKit
import TypedHTML

/// Opened by `showModal()` or `.command(.showModal, for: id)`: an `open` attribute would show it with no backdrop, and
/// Escape would not close it.
public struct ConsoleDialog: FlowPart {
  public let content: [any Flow]

  public init(
    id: ID, title: Words, children: [any Flow] = [], action: any Phrasing,
    otherActions: [any Phrasing] = [], class: [Class] = [], hx: Hx? = nil,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.check(id, named: "ConsoleDialog id")
    site.require(
      title != "",
      "ConsoleDialog title is empty: a dialog whose title the page's script writes is ConsoleDialog(scriptTitledID:), its heading's id <id>-title"
    )
    site.check(title, named: "ConsoleDialog title")
    content = Self.content(
      id: id, title: title, children: children, action: action, otherActions: otherActions,
      class: `class`, hx: hx, site: site)
  }

  /// A dialog whose title the page's script writes, into its heading `<id>-title`, which names the dialog: its detail
  /// and its go-ahead button's words are the page's own elements, found by their ids.
  public init(
    scriptTitledID id: ID, children: [any Flow] = [], action: any Phrasing,
    otherActions: [any Phrasing] = [], class: [Class] = [], hx: Hx? = nil,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.check(id, named: "ConsoleDialog scriptTitledID")
    content = Self.content(
      id: id, title: nil, children: children, action: action, otherActions: otherActions,
      class: `class`, hx: hx, site: site)
  }

  private static func content(
    id: ID, title: Words?, children: [any Flow], action: any Phrasing,
    otherActions: [any Phrasing], class: [Class], hx: Hx?, site: CallSite
  ) -> [any Flow] {
    let (fileID, line) = (site.fileID, site.line)
    site.requirePageClasses(`class`, named: "ConsoleDialog class")
    let titleID = id.extended(by: "-title", fileID: fileID, line: line)
    let bodyID = id.extended(by: "-body", fileID: fileID, line: line)
    var inside: [any Flow] = [
      H2(
        id: titleID, class: [Kit.dialogTitle], children: [title].compactMap { $0 }, fileID: fileID,
        line: line)
    ]
    if !children.isEmpty {
      inside.append(Div(id: bodyID, children: children, fileID: fileID, line: line))
    }
    inside.append(
      Form(
        method: .dialog, class: [Kit.dialogActions],
        children: ([action] + otherActions).map { $0 as any Flow }, fileID: fileID, line: line))
    return [
      Dialog(
        id: id, class: [Kit.dialog] + `class`,
        aria: ARIA(
          describedby: children.isEmpty ? [] : [bodyID], labelledby: [titleID], fileID: fileID,
          line: line), hx: hx, children: inside, fileID: fileID, line: line)
    ]
  }
}
