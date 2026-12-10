import CiderKit
import TypedHTML

/// apple.com's global nav: the skip link before it, the wordmark linking home, the links, and the menu that holds them
/// on a phone (a `popover`). Its words are the page's, each required; its classes, ids and the menu's wiring are the
/// kit's (the menu's id `cui-globalnav-menu`, as a page has one nav).
public struct GlobalNav: FlowPart {
  let wordmark: String
  let home: URLValue
  let links: [Link]
  let ariaLabel: String
  let skipLabel: String
  let openAriaLabel: String
  let closeAriaLabel: String
  let site: CallSite

  /// `wordmark`: the site's name in the kit's type, the home link's words and so its accessible name. `link` and
  /// `otherLinks`: the links in order, one at least. `skipLabel`: the skip link's words, which lands on the page's own
  /// `<main id="main" tabindex="-1">`. `ariaLabel`, `openAriaLabel` and `closeAriaLabel`: the accessible names of the
  /// nav ("Global"), its menu button ("Menu") and its close button ("Close").
  public init(
    wordmark: Words, home: URLValue, link: Link, otherLinks: [Link] = [], ariaLabel: Words,
    skipLabel: Words, openAriaLabel: Words, closeAriaLabel: Words,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    self.wordmark = site.text(of: wordmark, "GlobalNav wordmark")
    site.requireURL(home, "GlobalNav home")
    self.ariaLabel = site.text(of: ariaLabel, "GlobalNav ariaLabel")
    self.skipLabel = site.text(of: skipLabel, "GlobalNav skipLabel")
    self.openAriaLabel = site.text(of: openAriaLabel, "GlobalNav openAriaLabel")
    self.closeAriaLabel = site.text(of: closeAriaLabel, "GlobalNav closeAriaLabel")
    self.home = home
    self.links = [link] + otherLinks
    self.site = site
  }

  /// The skip link, then the nav.
  public var content: [any Flow] {
    var items = [
      Li(
        children: [
          A(
            href: home, class: [Kit.globalNavWordmark], children: [wordmark],
            fileID: site.fileID,
            line: site.line)
        ], fileID: site.fileID, line: site.line),
      Li(
        children: [
          Button(
            popovertarget: Kit.globalNavMenu, popovertargetaction: .hide,
            class: [Kit.globalNavClose],
            autofocus: true,
            aria: ARIA(label: closeAriaLabel, fileID: site.fileID, line: site.line),
            children: [Glyph.menu(site)], fileID: site.fileID, line: site.line)
        ], fileID: site.fileID, line: site.line),
    ]
    var postForms: [any Flow] = []
    for (place, link) in links.enumerated() {
      switch link.action {
      case .link(let href):
        items.append(
          Li(
            children: [
              A(
                href: href, class: [Kit.globalNavLink], children: [link.label],
                fileID: link.site.fileID,
                line: link.site.line)
            ], fileID: link.site.fileID, line: link.site.line))
      case .post(let action):
        // a button and a hidden form apart, not the <li> wrapping a <form>: the rows are
        // li:has(> .cui-globalnav-link), and a form between drew the item full size in a closed phone bar
        let form = Kit.globalNavPost(place + 1)
        items.append(
          Li(
            children: [
              Button(
                form: form, type: .submit, class: [Kit.globalNavLink], children: [link.label],
                fileID: link.site.fileID, line: link.site.line)
            ], fileID: link.site.fileID, line: link.site.line))
        postForms.append(
          Form(
            action: action, method: .post, id: form, hidden: true, fileID: link.site.fileID,
            line: link.site.line))
      }
    }
    let content: [any Flow] =
      [
        Ul(
          id: Kit.globalNavMenu, class: [Kit.globalNavList], popover: .auto, items: items,
          fileID: site.fileID,
          line: site.line),
        Button(
          popovertarget: Kit.globalNavMenu, class: [Kit.globalNavOpen],
          aria: ARIA(label: openAriaLabel, fileID: site.fileID, line: site.line),
          children: [Glyph.menu(site)],
          fileID: site.fileID, line: site.line),
      ] + postForms
    return [
      Skip(label: skipLabel, site: site),
      Nav(
        class: [Kit.globalNav], aria: ARIA(label: ariaLabel, fileID: site.fileID, line: site.line),
        children: [
          Div(
            class: [Kit.globalNavContent], children: content, fileID: site.fileID, line: site.line)
        ], fileID: site.fileID, line: site.line),
    ]
  }

  /// One link of the global nav: its words and where it goes.
  public struct Link: Sendable {
    let label: String
    let action: Action
    let site: CallSite

    public init(label: Words, action: Action, fileID: StaticString = #fileID, line: UInt = #line) {
      let site = CallSite(fileID: fileID, line: line)
      self.label = site.text(of: label, "GlobalNav.Link label")
      switch action {
      case .link(let href), .post(let href):
        site.requireURL(href, "GlobalNav.Link action's URL")
      }
      self.action = action
      self.site = site
    }
  }

  /// Where a global nav link goes: a page, or a POST (sign out: a change a GET link must not make), which the nav
  /// writes as a submit button and a hidden form.
  public enum Action: Sendable {
    case link(URLValue)
    case post(URLValue)
  }
}
