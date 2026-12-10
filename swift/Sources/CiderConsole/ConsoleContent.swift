import CiderIcons
import CiderKit
import TypedHTML

/// A console page's content: the sidebar, then `<main id="main" tabindex="-1">`, which spaces what it holds (ciderui
/// rule 6): the sidebar's open button, the page's header, its title the page's `<h1>`, then its children, its
/// `ConsoleSection`s.
public struct ConsoleContent: FlowPart {
  public let content: [any Flow]
  let sidebar: ConsoleSidebar?
  /// The words `ConsolePage` writes in `<title>` (ciderui decision 57).
  let pageTitle: String

  /// `back`: the way back to the page this one is under, above the title. `detail`: the line under the title, what the
  /// page is for. `title` is data, written empty when empty.
  public init(
    sidebar: ConsoleSidebar? = nil, back: ConsoleContentBack? = nil, title: String,
    detail: String? = nil, children: [any Flow] = [], fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    var outside: [any Flow] = []
    var main: [any Flow] = []
    if let sidebar {
      outside = sidebar.content
      main.append(
        site.sidebarButton(Lucide.menu, ariaLabel: sidebar.openAriaLabel, kit: Kit.sidebarOpen))
    }
    var heading: [any Flow] = []
    if let back {
      heading.append(
        A(
          href: back.href, class: [Kit.link, Kit.linkBack],
          children: [Lucide.chevronLeft(fileID: fileID, line: line), Text(back.label)],
          fileID: back.site.fileID, line: back.site.line))
    }
    heading.append(
      H1(
        class: [ConsoleTypeStyle.h2.class], children: [Text(title)], fileID: fileID, line: line))
    main.append(site.header(heading, detail: detail))
    outside.append(
      Main(
        id: "main", class: [Kit.contentMain], tabindex: -1, children: main + children,
        fileID: fileID, line: line))
    content = [Div(class: [Kit.content], children: outside, fileID: fileID, line: line)]
    self.sidebar = sidebar
    pageTitle =
      if let sidebar, sidebar.wordmark != title { "\(title) - \(sidebar.wordmark)" } else { title }
  }
}

/// The way back to the page a page is under, named by that page (iOS's back button).
public struct ConsoleContentBack: Sendable {
  let href: URLValue
  let label: String
  let site: CallSite

  public init(href: URLValue, label: String, fileID: StaticString = #fileID, line: UInt = #line) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireURL(href, "ConsoleContentBack href", "the URL of the page this one is under")
    site.requireWords(label, "ConsoleContentBack label", "the name of the page this one is under")
    self.href = href
    self.label = label
    self.site = site
  }
}
