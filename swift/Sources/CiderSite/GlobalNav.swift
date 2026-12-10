import TypedHTML

/// apple.com's global nav: the skip link before it, the wordmark linking home, the links, and the menu that holds them
/// on a phone (a `popover`). Its words are the page's, each required; its classes, ids and the menu's wiring are the
/// kit's (the menu's id `cui-globalnav-menu`, as a page has one nav). It writes siblings of different elements, so it is
/// a node whose inside the page check does not see (decision 6).
public struct GlobalNav: Flow {
  let wordmark: String
  let home: URLValue
  let links: [GlobalNavLink]
  let ariaLabel: String
  let skipLabel: String
  let openAriaLabel: String
  let closeAriaLabel: String
  let site: CallSite

  /// `wordmark`: the site's name in the kit's type, the home link's words and so its accessible name. `link` and
  /// `otherLinks`: the links in order, one at least. `skipLabel`: the skip link's words, which lands on the page's own
  /// `<main id="main" tabindex="-1">`.
  public init(
    wordmark: String, home: URLValue, link: GlobalNavLink, otherLinks: [GlobalNavLink] = [],
    ariaLabel: String, skipLabel: String, openAriaLabel: String, closeAriaLabel: String,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(wordmark, "GlobalNav wordmark", "the site's name")
    site.requireURL(home, "GlobalNav home", "the URL of the site's home page")
    site.requireWords(
      ariaLabel, "GlobalNav ariaLabel", "the nav's accessible name, such as \"Global\"")
    site.requireWords(
      skipLabel, "GlobalNav skipLabel", "the skip link's words, such as \"Skip to Content\"")
    site.requireWords(
      openAriaLabel, "GlobalNav openAriaLabel",
      "the menu button's accessible name, such as \"Menu\"")
    site.requireWords(
      closeAriaLabel, "GlobalNav closeAriaLabel",
      "the close button's accessible name, such as \"Close\"")
    self.wordmark = wordmark
    self.home = home
    self.links = [link] + otherLinks
    self.ariaLabel = ariaLabel
    self.skipLabel = skipLabel
    self.openAriaLabel = openAriaLabel
    self.closeAriaLabel = closeAriaLabel
    self.site = site
  }

  public func render(into writer: inout HTMLWriter) {
    for piece in pieces {
      piece.render(into: &writer)
    }
  }

  /// What the nav writes, in order: the skip link, then the nav.
  var pieces: [any Flow] {
    var items = [
      Li(
        children: [
          A(
            href: home, class: [Kit.globalNavWordmark], children: [Text(wordmark)],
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
                href: href, class: [Kit.globalNavLink], children: [Text(link.label)],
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
                form: form, type: .submit, class: [Kit.globalNavLink], children: [Text(link.label)],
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
}

/// One link of the global nav: its words and where it goes.
public struct GlobalNavLink: Sendable {
  let label: String
  let action: GlobalNavAction
  let site: CallSite

  public init(
    label: String, action: GlobalNavAction, fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(label, "GlobalNavLink label", "the link's words")
    switch action {
    case .link(let href), .post(let href):
      site.requireURL(href, "GlobalNavLink action's URL", "where the link goes")
    }
    self.label = label
    self.action = action
    self.site = site
  }
}

/// Where a global nav link goes: a page, or a POST (sign out: a change a GET link must not make), which the nav writes
/// as a submit button and a hidden form.
public enum GlobalNavAction: Sendable {
  case link(URLValue)
  case post(URLValue)
}
