import CiderKit
import TypedHTML

/// A form's result, a line (`<p>`) or blocks (`<div>`, holding a list or cards), which its `content` decides
/// (decision 5). With `error` it is `role="alert"` and `data-state="error"`, announced though the page loads with it;
/// otherwise `role="status"`, announced when a script writes it, so its content may be none. Its role and
/// `data-state` are the part's; its `id` and `class` the page's.
public struct Message: FlowPart {
  let messageContent: MessageContent
  let error: Bool
  let page: PageAttributes
  let site: CallSite

  public init(
    content: MessageContent, error: Bool = false, id: ID? = nil, class: [Class] = [],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requirePageClasses(`class`, "Message")
    self.messageContent = content
    self.error = error
    self.page = PageAttributes(id: id, class: `class`, aria: nil, hx: nil)
    self.site = site
  }

  public var content: [any Flow] {
    let dataset =
      error
      ? [DataAttribute(name: "state", value: "error", fileID: site.fileID, line: site.line)] : []
    let classes = [Kit.message] + page.class
    let role: Role = error ? .alert : .status
    switch messageContent {
    case .line(let children):
      return [
        P(
          id: page.id, class: classes, role: role, dataset: dataset, children: children,
          fileID: site.fileID, line: site.line)
      ]
    case .blocks(let children):
      return [
        Div(
          id: page.id, class: classes, role: role, dataset: dataset, children: children,
          fileID: site.fileID, line: site.line)
      ]
    }
  }
}

/// What a message holds, which decides its element (decision 5).
public enum MessageContent: Sendable {
  /// A line of words, `<p>`.
  case line([any Phrasing])
  /// Blocks, `<div>`: a list, cards.
  case blocks([any Flow])
}
