import CiderIcons
import CiderKit
import TypedHTML

/// The HIG's disclosure control: a title that shows or hides what follows it.
public struct ConsoleDisclosure: FlowPart {
  public let content: [any Flow]

  public init(
    title: String, children: [any Flow], fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(title, "ConsoleDisclosure title", "the words that name what it shows")
    content = [
      Details(
        class: [Kit.disclosure],
        summary: Summary(
          class: [Kit.disclosureSummary],
          children: [
            Lucide.chevronRight(class: [Kit.disclosureChevron], fileID: fileID, line: line),
            Text(title),
          ], fileID: fileID, line: line), children: children, fileID: fileID, line: line)
    ]
  }
}
