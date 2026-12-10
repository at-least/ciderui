import CiderKit
import TypedHTML

/// `role="alert"` when an error, announced though the page loads with it; otherwise `role="status"`, announced when a
/// script writes it, so its content may be none.
public struct ConsoleMessage: FlowPart {
  public let content: [any Flow]

  public init(
    content message: Content, error: Bool = false, id: ID? = nil, class: [Class] = [],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requirePageClasses(`class`, "ConsoleMessage")
    let state =
      error ? [DataAttribute(name: "state", value: "error", fileID: fileID, line: line)] : []
    let classes = [Kit.message] + `class`
    let role: Role = error ? .alert : .status
    switch message {
    case .line(let children):
      content = [
        P(
          id: id, class: classes, role: role, dataset: state, children: children, fileID: fileID,
          line: line)
      ]
    case .blocks(let children):
      content = [
        Div(
          id: id, class: classes, role: role, dataset: state, children: children, fileID: fileID,
          line: line)
      ]
    }
  }

  public enum Content: Sendable {
    case line([any Phrasing])
    case blocks([any Flow])
  }
}
