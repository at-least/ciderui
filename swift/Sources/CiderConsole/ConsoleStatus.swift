import CiderKit
import TypedHTML

/// A colored mark before a word, its detail line under it when it has one: a key's quota, success, warning or error by
/// how much is left (ciderui decision 75). Its label is data: empty writes the mark alone.
public struct ConsoleStatus: PhrasingPart {
  public let content: [any Phrasing]

  /// `detail`: the line under the word ("Timed out · 10 s").
  public init(
    label: String, detail: String? = nil, color: ConsoleColor, fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    var status: [any Phrasing] = [Span(class: [Kit.statusMark], fileID: fileID, line: line)]
    if !label.isEmpty {
      status.append(Text(label))
    }
    content =
      [
        Span(
          class: [Kit.status],
          dataset: [DataAttribute(name: "color", value: color.value, fileID: fileID, line: line)],
          children: status, fileID: fileID, line: line)
      ] + site.optionalSpan(Kit.statusDetail, detail)
  }
}
