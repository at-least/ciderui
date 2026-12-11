import CiderKit
import TypedHTML

/// Opened by `showModal()` or `.command("show-modal", for: id)`: an `open` attribute would show it with no backdrop, and
/// Escape would not close it.
public struct ConsoleDialog: FlowPart {
  public let content: [any Flow]

  public init(
    id: ID, title: String, children: [any Flow] = [], action: any Phrasing,
    otherActions: [any Phrasing] = [], class: [Class] = [], hx: Hx? = nil,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.check(id, named: "ConsoleDialog id")
    site.requirePageClasses(`class`, named: "ConsoleDialog class")
    let titleID = id.extended(by: "-title", fileID: fileID, line: line)
    let bodyID = id.extended(by: "-body", fileID: fileID, line: line)
    var inside: [any Flow] = [
      H2(id: titleID, class: [Kit.dialogTitle], children: [title], fileID: fileID, line: line)
    ]
    if !children.isEmpty {
      inside.append(Div(id: bodyID, children: children, fileID: fileID, line: line))
    }
    inside.append(
      Form(
        method: .dialog, class: [Kit.dialogActions],
        children: ([action] + otherActions).map { $0 as any Flow }, fileID: fileID, line: line))
    content = [
      Dialog(
        id: id, class: [Kit.dialog] + `class`,
        aria: ARIA(
          describedby: children.isEmpty ? [] : [bodyID], labelledby: [titleID], fileID: fileID,
          line: line), hx: hx, children: inside, fileID: fileID, line: line)
    ]
  }
}
