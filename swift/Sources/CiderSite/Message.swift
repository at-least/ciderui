import CiderKit
import TypedHTML

/// A form's result, a line (`<p>`) or blocks (`<div>`, holding a list or cards), which its `content` decides
/// (decision 5). With `error` it is `role="alert"` and `data-state="error"`, announced though the page loads with it;
/// otherwise `role="status"`, announced when a script writes it, so its content may be none. Its role and
/// `data-state` are the part's; its `id` and `class` the page's.
public struct Message: FlowPart {
  public let content: [any Flow]

  public init(
    content: Content, error: Bool = false, id: ID? = nil, class: [Class] = [],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    CallSite(fileID: fileID, line: line).requirePageClasses(`class`, "Message")
    let dataset =
      error ? [DataAttribute(name: "state", value: "error", fileID: fileID, line: line)] : []
    let classes = [Kit.message] + `class`
    let role: Role = error ? .alert : .status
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

  /// What a message holds, which decides its element (decision 5).
  public enum Content: Sendable {
    /// A line of words, `<p>`.
    case line([any Phrasing])
    /// Blocks, `<div>`: a list, cards.
    case blocks([any Flow])
  }
}
