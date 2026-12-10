import ExampleSupport
import Foundation
import Testing
import TypedHTML

// README.md's Swift block is ReadmeExample.swift, so the example compiles with the tests and its output is checked.

@Test func readmesExampleIsReadmeExampleSwift() throws {
  let readme = try String(
    contentsOf: packageRoot.appendingPathComponent("README.md"), encoding: .utf8)
  let example = try String(
    contentsOf: packageRoot.appendingPathComponent("Tests/CiderSiteTests/ReadmeExample.swift"),
    encoding: .utf8)
  let block = readme.components(separatedBy: "```swift\n").dropFirst().first?.components(
    separatedBy: "```"
  ).first
  #expect(block == example)
}

@Test func readmesExampleWritesWhatItSays() {
  #expect(
    html.contains(
      #"id="email" class="cui-field-input" aria-describedby="email-error" aria-invalid="true">"#))
  #expect(html.contains(#"<p id="email-error" class="cui-field-error">"#))
  #expect(page.document.check() == [])
}
