import Foundation
import Repository
import Testing

@testable import examples

@Test func readmesExampleIsReadmeExampleSwift() throws {
  let readme = try repositoryFile("README.md")
  let example = try repositoryFile("swift/Tests/AcceptanceTests/ReadmeExample.swift")
  let block = readme.components(separatedBy: "```swift\n").dropFirst().first?.components(
    separatedBy: "```"
  ).first
  #expect(block == example)
}
