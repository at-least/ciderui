import CiderIcons
import Foundation
import Testing
import TypedHTML

@testable import generate

@Test func theGeneratedFileIsWhatTheGeneratorWritesNow() throws {
  let want = try readLucide(root: repositoryRoot).source
  let got = try String(contentsOfFile: repositoryRoot + "/" + lucidePath, encoding: .utf8)
  #expect(
    got == want, "swift/Sources/CiderIcons/Lucide.generated.swift is stale: run swift run generate")
}

@Test func eachLucideIconIsGenerated() throws {
  let lucide = try readLucide(root: repositoryRoot)
  #expect(lucide.version == "1.61.0")
  #expect(lucide.icons.count == 1903)
  #expect(lucide.icons.first?.name == "a-arrow-down")
}

/// So a site's release binary carries only the icons it calls (decision 88): a plain public function is kept whole.
@Test func everyIconIsEmittedIntoItsCaller() throws {
  let source = try readLucide(root: repositoryRoot).source
  let functions = source.components(separatedBy: "public static func ").count - 1
  let emitted =
    source.components(separatedBy: "@_alwaysEmitIntoClient\n  public static func ").count - 1
  #expect(functions == 1903)
  #expect(emitted == functions)
}

@Test func anIconIsLucidesShapesInCiderUIsSVG() {
  #expect(
    Lucide.check().render()
      == #"<svg xmlns="http://www.w3.org/2000/svg" width="1em" height="1em" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>"#
  )
}

@Test func anIconTakesThePagesClass() {
  let icon = Lucide.circle(class: ["inline", "size-4"])
  #expect(icon.render().contains(#" class="inline size-4" "#), "got: \(icon.render())")
}

@Test func anIconNamedForAKeywordIsInBackquotes() {
  #expect(Lucide.`repeat`().render().hasPrefix("<svg"))
}

@Test func anIconKeepsLucidesElements() throws {
  let icons = try lucideIcons(
    #"{"x-shape": [["polyline", {"points": "1 2 3 4"}], ["ellipse", {"ry": "4", "cx": ".5", "cy": "-2", "rx": "3"}], ["circle", {"cx": "1", "cy": "1", "r": "1", "fill": "currentColor"}]]}"#
  )
  #expect(
    icons.flatMap(\.shapes).map(\.swift) == [
      #"Polyline(points: "1 2 3 4", fileID: fileID, line: line)"#,
      "Ellipse(cx: 0.5, cy: -2, rx: 3, ry: 4, fileID: fileID, line: line)",
      "Circle(cx: 1, cy: 1, r: 1, fill: .currentColor, fileID: fileID, line: line)",
    ])
  #expect(icons.map(\.swiftName) == ["xShape"])
}

@Test(arguments: [
  (#"{"Bad": [["path", {"d": "M0"}]]}"#, "Bad: not a Lucide name a Swift identifier can carry"),
  (#"{"2x": [["path", {"d": "M0"}]]}"#, "2x: not a Lucide name a Swift identifier can carry"),
  (#"{"a": [["text", {"x": "0"}]]}"#, "a: <text> is no element of TypedHTML's SVG subset"),
  (
    ##"{"a": [["path", {"d": "M0\"#"}]]}"##,
    ##"a: <path>'s d "M0"#" is not a value its type takes"##
  ),
  (#"{"a": [["circle", {"r": "1e3"}]]}"#, #"a: <circle>'s r "1e3" is not a value its type takes"#),
  (
    #"{"a": [["circle", {"r": "1", "fill": "red"}]]}"#,
    #"a: <circle>'s fill "red" is not a value its type takes"#
  ),
  (
    #"{"a": [["path", {"d": "M0", "stroke": "red"}]]}"#,
    "a: <path>'s stroke is not an attribute it types"
  ),
  (#"{"a": []}"#, "a: no elements"),
])
func theGeneratorRefusesWhatItCannotWrite(json: String, want: String) {
  let error = #expect(throws: SpecError.self) { try lucideIcons(json) }
  #expect(error?.description == want)
}
