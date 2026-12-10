import CiderIcons
import CiderKit
import TypedHTML

// What several console parts write, each with the part's call site (decision 11).

extension CallSite {
  /// `words` in a `<p>` of `kit`, none when nil or empty: a line the data may leave out (a detail).
  func optionalP(_ kit: Class, _ words: String?) -> [any Flow] {
    guard let words, !words.isEmpty else { return [] }
    return [P(class: [kit], children: [Text(words)], fileID: fileID, line: line)]
  }

  /// `words` in a `<span>` of `kit`, none when nil or empty.
  func optionalSpan(_ kit: Class, _ words: String?) -> [any Phrasing] {
    guard let words, !words.isEmpty else { return [] }
    return [Span(class: [kit], children: [Text(words)], fileID: fileID, line: line)]
  }

  /// A link to a page of the console, `aria-current="page"` when it is the page shown.
  func pageLink(_ kit: Class, _ href: URLValue, current: Bool, _ children: [any Phrasing]) -> A {
    A(
      href: href, class: [kit],
      aria: current ? ARIA(current: .page, fileID: fileID, line: line) : nil,
      children: children, fileID: fileID, line: line)
  }

  /// A page's or a section's header: its heading, then the line under it.
  func header(_ heading: [any Flow], detail: String?) -> Header {
    Header(
      class: [Kit.header], children: heading + optionalP(Kit.headerDetail, detail), fileID: fileID,
      line: line)
  }

  /// A button of the sidebar's, an icon named by its accessible name (ciderui decision 55), which opens or closes the
  /// sidebar's sheet: `ConsoleContent`'s open button, the sidebar's close button.
  func sidebarButton(
    _ icon: Lucide.Icon, ariaLabel: String, kit: Class,
    popovertargetaction: Popovertargetaction? = nil,
    autofocus: Bool = false
  ) -> Button {
    Button(
      popovertarget: Kit.sidebarID, popovertargetaction: popovertargetaction, type: .button,
      class: [Kit.btn, Kit.btnIcon, kit], autofocus: autofocus,
      aria: ARIA(label: ariaLabel, fileID: fileID, line: line),
      dataset: [DataAttribute(name: "variant", value: "plain", fileID: fileID, line: line)],
      children: [icon([], fileID, line)], fileID: fileID, line: line)
  }
}
