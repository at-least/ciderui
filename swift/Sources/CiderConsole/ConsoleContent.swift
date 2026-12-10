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
  let pageTitle: Words

  /// `back`: the way back to the page this one is under, above the title. `detail`: the line under the title, what the
  /// page is for. `title` names the page, never empty: written as `Words`, it traps here when empty; a `String`, as
  /// `ConsolePage` joins it to the sidebar's wordmark and TypedHTML's `Words` cannot be read (decision 16).
  public init(
    sidebar: ConsoleSidebar? = nil, back: Back? = nil, title: String,
    detail: String? = nil, children: [any Flow] = [], fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    let heading: Words = "\(title)"
    var outside: [any Flow] = []
    var main: [any Flow] = []
    if let sidebar {
      outside = sidebar.content
      main.append(
        site.sidebarButton(Lucide.menu, ariaLabel: sidebar.openAriaLabel, kit: Kit.sidebarOpen))
    }
    var header: [any Flow] = []
    if let back {
      header.append(
        A(
          href: back.href, class: [Kit.link, Kit.linkBack],
          children: [Lucide.chevronLeft(fileID: fileID, line: line), back.label],
          fileID: back.site.fileID, line: back.site.line))
    }
    header.append(
      H1(class: [ConsoleTypeStyle.h2.class], children: [heading], fileID: fileID, line: line))
    main.append(site.header(header, detail: detail))
    outside.append(
      Main(
        id: "main", class: [Kit.contentMain], tabindex: -1, children: main + children,
        fileID: fileID, line: line))
    content = [Div(class: [Kit.content], children: outside, fileID: fileID, line: line)]
    self.sidebar = sidebar
    pageTitle =
      if let sidebar, sidebar.wordmark != title { "\(title) - \(sidebar.wordmark)" } else {
        heading
      }
  }

  /// The way back to the page a page is under, named by that page; its `label` is checked where the content writes it,
  /// naming this line.
  public struct Back: Sendable {
    let href: URLValue
    let label: Words
    let site: CallSite

    public init(href: URLValue, label: Words, fileID: StaticString = #fileID, line: UInt = #line) {
      let site = CallSite(fileID: fileID, line: line)
      site.requireURL(href, named: "ConsoleContent.Back href")
      self.label = label
      self.href = href
      self.site = site
    }
  }
}
