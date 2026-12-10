import CiderKit
import TypedHTML

/// The skip link the global nav writes before itself, the first stop the keyboard reaches: a pill to the page's own
/// `<main id="main" tabindex="-1">`. Internal, as ciderui's: only `GlobalNav` writes it.
struct Skip: PhrasingPart {
  let content: [any Phrasing]

  init(label: String, site: CallSite) {
    content = [
      A(
        href: "#main", class: [Kit.btn, Kit.skip], children: [label], fileID: site.fileID,
        line: site.line)
    ]
  }
}
