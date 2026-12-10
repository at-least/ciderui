import TypedHTML

/// A form's result, a line (`<p>`) or blocks (`<div>`, holding a list or cards), which its `content` decides
/// (decision 5). With `error` it is `role="alert"` and `data-state="error"`, announced though the page loads with it;
/// otherwise `role="status"`, announced when a script writes it, so its content may be none. Its role and
/// `data-state` are the part's; its `id` and `class` the page's.
public struct Message<Element: Flow>: FlowPart {
  let messageContent: MessageContent<Element>
  let error: Bool
  let page: PageAttributes
  let site: CallSite

  public init(
    content: MessageContent<Element>, error: Bool = false, id: ID? = nil, class: [Class] = [],
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    self.messageContent = content
    self.error = error
    self.page = PageAttributes(id: id, class: `class`, aria: nil, hx: nil)
    self.site = CallSite(fileID: fileID, line: line)
  }

  public var content: Element {
    let dataset =
      error
      ? [DataAttribute(name: "state", value: "error", fileID: site.fileID, line: site.line)] : []
    return messageContent.make(
      MessageParts(
        id: page.id, class: [Kit.message] + page.class, role: error ? .alert : .status,
        dataset: dataset, site: site))
  }
}

/// What a message holds, which decides its element (decision 5).
public struct MessageContent<Element: Flow>: Sendable {
  let make: @Sendable (MessageParts) -> Element
}

extension MessageContent where Element == P {
  /// A line of words, `<p>`.
  public static func line(_ children: [any Phrasing]) -> MessageContent<P> {
    MessageContent<P> { parts in
      P(
        id: parts.id, class: parts.class, role: parts.role, dataset: parts.dataset,
        children: children,
        fileID: parts.site.fileID, line: parts.site.line)
    }
  }
}

extension MessageContent where Element == Div {
  /// Blocks, `<div>`: a list, cards.
  public static func blocks(_ children: [any Flow]) -> MessageContent<Div> {
    MessageContent<Div> { parts in
      Div(
        id: parts.id, class: parts.class, role: parts.role, dataset: parts.dataset,
        children: children,
        fileID: parts.site.fileID, line: parts.site.line)
    }
  }
}

/// What a message's content builds its element from.
struct MessageParts: Sendable {
  let id: ID?
  let `class`: [Class]
  let role: Role
  let dataset: [DataAttribute]
  let site: CallSite
}
