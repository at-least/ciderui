import CiderKit
import TypedHTML

/// A page's sections, each its own page: App Store Connect's app tabs.
public struct ConsoleTabs: FlowPart {
  public let content: [any Flow]

  /// `tab` and `otherTabs`: one at least, each of its own `href`. `current`: the shown tab's `href`; nil, or a URL no
  /// tab has (the request's own, its query kept), marks none (ciderui decision 74).
  public init(
    ariaLabel: String, tab: ConsoleTab, otherTabs: [ConsoleTab] = [], current: URLValue? = nil,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(
      ariaLabel, "ConsoleTabs ariaLabel", "the tabs' accessible name, such as \"Project\"")
    let tabs = [tab] + otherTabs
    site.requireDistinct(tabs.map(\.href), "ConsoleTabs", "tabs")
    content = [
      Nav(
        class: [Kit.tabs], aria: ARIA(label: ariaLabel, fileID: fileID, line: line),
        children: tabs.map { tab in
          tab.site.pageLink(Kit.tab, tab.href, current: tab.href == current, [Text(tab.label)])
        }, fileID: fileID, line: line)
    ]
  }
}

/// One tab: its words and its page.
public struct ConsoleTab: Sendable {
  let label: String
  let href: URLValue
  let site: CallSite

  public init(label: String, href: URLValue, fileID: StaticString = #fileID, line: UInt = #line) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(label, "ConsoleTab label", "the tab's words")
    site.requireURL(href, "ConsoleTab href", "the URL of the tab's page")
    self.label = label
    self.href = href
    self.site = site
  }
}

extension CallSite {
  /// Traps when two of `hrefs` are one: each item is a page of its own, and two of one would both be marked current.
  func requireDistinct(_ hrefs: [URLValue], _ part: String, _ items: String) {
    for (place, href) in hrefs.enumerated() {
      if let first = hrefs[..<place].firstIndex(of: href) {
        require(
          false,
          "\(part) \(items) \(first + 1) and \(place + 1) have one href: give each its own page, as both would be marked current"
        )
      }
    }
  }
}
