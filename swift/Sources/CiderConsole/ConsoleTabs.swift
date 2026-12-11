import CiderKit
import TypedHTML

public struct ConsoleTabs: FlowPart {
  public let content: [any Flow]

  public init(
    ariaLabel: Words, tab: Tab, otherTabs: [Tab] = [], current: URLValue? = nil,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.check(ariaLabel, named: "ConsoleTabs ariaLabel")
    let tabs = [tab] + otherTabs
    site.requireDistinct(tabs.map(\.href), "ConsoleTabs", "tabs")
    content = [
      Nav(
        class: [Kit.tabs], aria: ARIA(label: ariaLabel, fileID: fileID, line: line),
        children: tabs.map { tab in
          tab.site.pageLink(Kit.tab, tab.href, current: tab.href == current, [tab.label])
        }, fileID: fileID, line: line)
    ]
  }

  public struct Tab: Sendable {
    let label: Words
    let href: URLValue
    let site: CallSite

    public init(label: Words, href: URLValue, fileID: StaticString = #fileID, line: UInt = #line) {
      let site = CallSite(fileID: fileID, line: line)
      site.check(label, named: "ConsoleTabs.Tab label")
      self.label = label
      site.requireURL(href, named: "ConsoleTabs.Tab href")
      self.href = href
      self.site = site
    }
  }
}

extension CallSite {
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
