import CiderIcons
import Foundation
import Testing
import TypedHTML

@testable import generate

@Test func theGeneratedFileIsWhatTheGeneratorWritesNow() throws {
  let want = try readLucide(root: packageRoot).source
  let got = try String(contentsOfFile: packageRoot + "/" + lucidePath, encoding: .utf8)
  #expect(got == want, "Sources/CiderIcons/Lucide.generated.swift is stale: run swift run generate")
}

@Test func eachLucideIconIsGenerated() throws {
  let lucide = try readLucide(root: packageRoot)
  #expect(lucide.version == "1.61.0")
  #expect(lucide.icons.count == 1903)
  #expect(lucide.icons.first?.name == "a-arrow-down")
}

@Test func anIconIsLucidesShapesInCiderUIsSVG() {
  #expect(
    Lucide.check.render()
      == #"<svg viewBox="0 0 24 24" width="1em" height="1em" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5"></path></svg>"#
  )
  #expect("\(Lucide.check.name)" == "check")
}

@Test func anIconNamedForAKeywordIsInBackquotes() {
  #expect("\(Lucide.`repeat`.name)" == "repeat")
  #expect(Lucide.`repeat`.render().hasPrefix("<svg"))
}

/// Lucide's own polyline, polygon and ellipse are kept, as TypedHTML's SVG subset has them.
@Test func anIconKeepsLucidesElements() throws {
  let icons = try lucideIcons(
    #"{"x-shape": [["polyline", {"points": "1 2 3 4"}], ["ellipse", {"cx": "1", "cy": "2", "rx": "3", "ry": "4"}]]}"#
  )
  #expect(
    icons.map(\.shapes) == [
      #"<polyline points="1 2 3 4"></polyline><ellipse cx="1" cy="2" rx="3" ry="4"></ellipse>"#
    ])
  #expect(icons.map(\.swiftName) == ["xShape"])
}

@Test(arguments: [
  (#"{"Bad": [["path", {"d": "M0"}]]}"#, "Bad: not a Lucide name a Swift identifier can carry"),
  (#"{"2x": [["path", {"d": "M0"}]]}"#, "2x: not a Lucide name a Swift identifier can carry"),
  (#"{"a": [["text", {"x": "0"}]]}"#, "a: <text> is no element of TypedHTML's SVG subset"),
  (##"{"a": [["path", {"d": "M0\"#"}]]}"##, "a: <path>'s d is not a value written as it is"),
  (#"{"a": []}"#, "a: no elements"),
])
func theGeneratorRefusesWhatItCannotWrite(json: String, want: String) {
  let error = #expect(throws: SpecError.self) { try lucideIcons(json) }
  #expect(error?.description == want)
}
