import CiderKit
import TypedHTML

/// A form's result, a line (`<p>`) or blocks (`<div>`, a list or a card), which its `content` decides (decision 5).
/// With `error` it is `role="alert"` and `data-state="error"`, announced though the page loads with it; otherwise
/// `role="status"`, announced when a script writes it, so its content may be none. Its role and `data-state` are the
/// part's; its `id` and `class` the page's (a script finds it by its id: decision 20).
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

  /// What a message holds, which decides its element (decision 5).
  public enum Content: Sendable {
    /// A line of words, `<p>`.
    case line([any Phrasing])
    /// Blocks, `<div>`: a list, a card.
    case blocks([any Flow])
  }
}
