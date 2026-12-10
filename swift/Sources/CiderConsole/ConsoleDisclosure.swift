import CiderIcons
import CiderKit
import TypedHTML

/// The HIG's disclosure control: a title that shows or hides what follows it.
public struct ConsoleDisclosure: FlowPart {
  public let content: [any Flow]

  public init(
    title: Words, children: [any Flow], fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    let title = site.text(of: title, named: "ConsoleDisclosure title")
    content = [
      Details(
        class: [Kit.disclosure],
        summary: Summary(
          class: [Kit.disclosureSummary],
          children: [
            Lucide.chevronRight(class: [Kit.disclosureChevron], fileID: fileID, line: line),
            title,
          ], fileID: fileID, line: line), children: children, fileID: fileID, line: line)
    ]
  }
}
