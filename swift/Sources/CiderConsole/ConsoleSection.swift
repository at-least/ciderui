import CiderKit
import TypedHTML

/// One of a page's sections: its header, its title an `<h2>` under the page's `<h1>`, then its blocks, which it spaces
/// (ciderui rule 6). Its title is data, written empty when empty.
public struct ConsoleSection: FlowPart {
  public let content: [any Flow]

  /// `detail`: the line under the title, what the section is for.
  public init(
    title: String, detail: String? = nil, children: [any Flow], fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    let heading = H2(
      class: [ConsoleTypeStyle.h4Emph.class], children: [Text(title)], fileID: fileID, line: line)
    content = [
      Section(
        class: [Kit.section], children: [site.header([heading], detail: detail)] + children,
        fileID: fileID, line: line)
    ]
  }
}
