import CiderKit
import TypedHTML

struct Skip: PhrasingPart {
  let content: [any Phrasing]

  init(label: Words, site: CallSite) {
    content = [
      A(
        href: "#main", class: [Kit.btn, Kit.skip], children: [label], fileID: site.fileID,
        line: site.line)
    ]
  }
}
