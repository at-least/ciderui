import CiderIcons
import CiderKit
import TypedHTML

/// The console's sidebar: the skip link before it, its wordmark linking home, its menu and its footer. Below 1024px it
/// is a sheet (a `popover`) that its open button opens, which `ConsoleContent` writes first in the page's `<main>`; a
/// page has one, so its id is the kit's (`cui-console-sidebar`).
public struct ConsoleSidebar: FlowPart {
  public let content: [any Flow]
  let wordmark: String
  let openAriaLabel: String

  /// `home`: the wordmark's link. `skipLabel`: the skip link's words, which lands on `ConsoleContent`'s
  /// `<main id="main">`. `footer`: at the sidebar's foot (a sign-out form). `section` and `otherSections`: one at
  /// least, each item of its own `href`. `current`: the shown item's `href`; nil, or a URL no item has, marks none.
  public init(
    ariaLabel: String, home: URLValue, wordmark: String, skipLabel: String, openAriaLabel: String,
    closeAriaLabel: String, footer: [any Flow] = [], section: ConsoleMenuSection,
    otherSections: [ConsoleMenuSection] = [], current: URLValue? = nil,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(ariaLabel, "ConsoleSidebar ariaLabel", "the sidebar's accessible name")
    site.requireURL(home, "ConsoleSidebar home", "the URL of the site's home page")
    site.requireWords(wordmark, "ConsoleSidebar wordmark", "the site's name")
    site.requireWords(
      skipLabel, "ConsoleSidebar skipLabel", "the skip link's words, such as \"Skip to Content\"")
    site.requireWords(
      openAriaLabel, "ConsoleSidebar openAriaLabel",
      "the open button's accessible name, such as \"Menu\"")
    site.requireWords(
      closeAriaLabel, "ConsoleSidebar closeAriaLabel",
      "the close button's accessible name, such as \"Close\"")
    let sections = [section] + otherSections
    site.requireDistinct(sections.flatMap { $0.items.map(\.href) }, "ConsoleSidebar", "items")
    var menu: [any Flow] = []
    for (place, section) in sections.enumerated() {
      if let title = section.title {
        menu.append(
          P(class: [Kit.menuTitle], children: [Text(title)], fileID: fileID, line: line))
      } else if place > 0 {
        menu.append(Hr(class: [Kit.menuRule], fileID: fileID, line: line))
      }
      for item in section.items {
        var words: [any Phrasing] = []
        if let icon = item.icon {
          words.append(icon([Kit.menuIcon], item.site.fileID, item.site.line))
        }
        words.append(
          Span(
            class: [Kit.menuLabel], children: [Text(item.label)], fileID: item.site.fileID,
            line: item.site.line))
        menu.append(
          item.site.pageLink(Kit.menuItem, item.href, current: item.href == current, words))
      }
    }
    content = [
      A(
        href: "#main", class: [Kit.btn, Kit.skip],
        dataset: [DataAttribute(name: "variant", value: "filled", fileID: fileID, line: line)],
        children: [Text(skipLabel)], fileID: fileID, line: line),
      Nav(
        id: Kit.sidebarID, class: [Kit.sidebar], popover: .auto,
        aria: ARIA(label: ariaLabel, fileID: fileID, line: line),
        children: [
          Div(
            class: [Kit.sidebarHeader],
            children: [
              A(
                href: home, class: [Kit.sidebarWordmark], children: [Text(wordmark)],
                fileID: fileID, line: line),
              site.sidebarButton(
                Lucide.x, ariaLabel: closeAriaLabel, kit: Kit.sidebarClose,
                popovertargetaction: .hide, autofocus: true),
            ], fileID: fileID, line: line),
          Div(class: [Kit.sidebarBody, Kit.menu], children: menu, fileID: fileID, line: line),
          Div(class: [Kit.sidebarFooter], children: footer, fileID: fileID, line: line),
        ], fileID: fileID, line: line),
    ]
    self.wordmark = wordmark
    self.openAriaLabel = openAriaLabel
  }
}

/// One section of the sidebar's menu: its title above its items, or, after the first, a rule when it has none.
public struct ConsoleMenuSection: Sendable {
  let title: String?
  let items: [ConsoleMenuItem]

  /// `item` and `otherItems`: one at least.
  public init(title: String? = nil, item: ConsoleMenuItem, otherItems: [ConsoleMenuItem] = []) {
    self.title = title
    self.items = [item] + otherItems
  }
}

/// One item of the menu: its page, its words and its icon before them, a Lucide icon uncalled (`Lucide.bell`), which
/// the menu draws in its own class.
public struct ConsoleMenuItem: Sendable {
  let href: URLValue
  let label: String
  let icon: Lucide.Icon?
  let site: CallSite

  public init(
    href: URLValue, label: String, icon: Lucide.Icon? = nil, fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireURL(href, "ConsoleMenuItem href", "the URL of the item's page")
    site.requireWords(label, "ConsoleMenuItem label", "the item's words")
    self.href = href
    self.label = label
    self.icon = icon
    self.site = site
  }
}
