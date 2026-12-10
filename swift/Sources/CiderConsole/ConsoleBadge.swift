import CiderKit
import TypedHTML

/// A record's tag, a word on a colored pill; a colored mark before a word is `ConsoleStatus` (ciderui decision 27). Of
/// no label it writes nothing, as an empty pill would say nothing (ciderui decision 74).
public struct ConsoleBadge: PhrasingPart {
  public let content: [any Phrasing]

  /// `color`: nil for the neutral pill, which writes no `data-color`.
  public init(
    label: String, color: ConsoleColor? = nil, fileID: StaticString = #fileID, line: UInt = #line
  ) {
    guard !label.isEmpty else {
      content = []
      return
    }
    content = [
      Span(
        class: [Kit.badge],
        dataset: color.map {
          [DataAttribute(name: "color", value: $0.value, fileID: fileID, line: line)]
        }
          ?? [], children: [Text(label)], fileID: fileID, line: line)
    ]
  }
}
