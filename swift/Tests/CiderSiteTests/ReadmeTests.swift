import Foundation
import Testing
import TypedHTML

@testable import examples

@Test func readmesExampleIsReadmeExampleSwift() throws {
  let readme = try repositoryFile("README.md")
  let example = try repositoryFile("swift/Tests/CiderSiteTests/ReadmeExample.swift")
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
