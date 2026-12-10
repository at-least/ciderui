import CiderKit
import TypedHTML

/// A modal `<dialog>`, opened by `showModal()` or a `ConsoleButton` of `.command("show-modal", for: id)` (an `open`
/// attribute would show it with no backdrop, and Escape would not close it). Its id is the page's, required, as the
/// command that opens it names it; the ids it extends from it (`<id>-title`, `<id>-body`, by TypedHTML's
/// `ID.extended(by:)`), its `aria-labelledby` and `aria-describedby` and its children are the part's: it takes no
/// `aria:`, so a page's ARIA cannot set what it wires (decision 19). Its actions are the buttons of a form that closes
/// it (`method="dialog"`): a `.submit()` closes it.
public struct ConsoleDialog: FlowPart {
  public let content: [any Flow]

  /// `title`: the heading that names the dialog; empty writes it empty, for the page's script to fill before it opens
  /// (ciderui decision 73). `action` and `otherActions`: one at least.
  public init(
    id: ID, title: String, children: [any Flow] = [], action: any Phrasing,
    otherActions: [any Phrasing] = [], class: [Class] = [], hx: Hx? = nil,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requirePageClasses(`class`, "ConsoleDialog")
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
