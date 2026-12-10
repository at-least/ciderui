import CiderKit
import TypedHTML

/// The skip link the global nav writes before itself, the first stop the keyboard reaches: a pill to the page's own
/// `<main id="main" tabindex="-1">`. Internal, as ciderui's: only `GlobalNav` writes it.
struct Skip: PhrasingPart {
  let label: String
  let site: CallSite

  var content: [any Phrasing] {
    [
      A(
        href: "#main", class: [Kit.btn, Kit.skip], children: [Text(label)], fileID: site.fileID,
        line: site.line)
    ]
  }
}
