@_spi(Raw) import TypedHTML

// The kit's own icons (ciderui's go/internal/glyph), drawn from the numbers of apple.com's glyphs, inline so a strict
// Content-Security-Policy draws them. Each is built where a part writes it, with the part's call site.

enum Glyph {
  /// The global nav's two lines, which globalnav.css turns into the close button's X.
  static func menu(_ site: CallSite) -> SVG {
    SVG(
      viewBox: ViewBox(minX: 0, minY: 0, width: 18, height: 18), width: 18, height: 18,
      aria: ARIA(hidden: true, fileID: site.fileID, line: site.line),
      children: [menuLine("M2 5H16", site), menuLine("M2 12H16", site)],
      fileID: site.fileID, line: site.line)
  }

  private static func menuLine(_ d: String, _ site: CallSite) -> Path {
    Path(
      d: d, fill: .noPaint, stroke: .currentColor, strokeWidth: 1.2, strokeLinecap: .round,
      fileID: site.fileID, line: site.line)
  }

  /// The accordion's chevron.
  static func disclosure(_ site: CallSite) -> SVG {
    SVG(
      viewBox: ViewBox(minX: 0, minY: 0, width: 17, height: 8.85), width: 17, height: 17,
      aria: ARIA(hidden: true, fileID: site.fileID, line: site.line),
      children: [
        Path(
          d: "M15 1.13 8.5 7.72 2 1.13", fill: .noPaint, stroke: .currentColor, strokeWidth: 2.25,
          strokeLinecap: .round, strokeLinejoin: .round, fileID: site.fileID, line: site.line)
      ],
      fileID: site.fileID, line: site.line)
  }

  /// The field error's mark, sized in em to its text: through `Raw`, as TypedHTML's `SVG` takes its width and height
  /// as numbers alone (decision 12).
  static func alert(_ site: CallSite) -> Raw {
    Raw(
      reason:
        "an SVG sized in em (1.171em by 0.995em), which TypedHTML's SVG width and height cannot write",
      html:
        #"<svg viewBox="0 0 1171 995" width="1.171em" height="0.995em" aria-hidden="true"><circle cx="585" cy="497.5" r="456.25" fill="none" stroke="currentColor" stroke-width="82.5"></circle><path d="M584 280V550" fill="none" stroke="currentColor" stroke-width="70" stroke-linecap="round"></path><circle cx="585" cy="692.5" r="50" fill="currentColor"></circle></svg>"#,
      fileID: site.fileID, line: site.line)
  }
}
