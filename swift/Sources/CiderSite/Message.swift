import CiderKit
import TypedHTML

/// `role="alert"` when `isError`, announced though the page loads with it; otherwise `role="status"`, announced when a
/// script writes it, so its content may be none.
public struct Message: FlowPart {
  public let content: [any Flow]

  public init(
    content: Content, isError: Bool = false, id: ID? = nil, class: [Class] = [],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.check(id, named: "Message id")
    site.requirePageClasses(`class`, named: "Message class")
    let dataset =
      isError ? [DataAttribute(name: "state", value: "error", fileID: fileID, line: line)] : []
    let classes = [Kit.message] + `class`
    let role: Role = isError ? .alert : .status
    switch content {
    case .line(let children):
      self.content = [
        P(
          id: id, class: classes, role: role, dataset: dataset, children: children,
          fileID: fileID, line: line)
      ]
    case .blocks(let children):
      self.content = [
        Div(
          id: id, class: classes, role: role, dataset: dataset, children: children,
          fileID: fileID, line: line)
      ]
    }
  }

  public enum Content: Sendable {
    case line([any Phrasing])
    case blocks([any Flow])
  }
}
