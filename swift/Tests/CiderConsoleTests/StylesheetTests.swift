import CiderConsole
import Foundation
import Repository
import Testing

@testable import generate

@Test func theConsoleStylesheetIsDistConsoleCSS() throws {
  let sheet = try #require(stylesheets.first { $0.set == "console" })
  let css = try repositoryFile(sheet.distPath)
  let got = try repositoryFile(sheet.generatedPath)
  // a Bool, so a failure prints the fix and not both stylesheets
  let isFresh = got == sheet.source(css: css)
  #expect(
    isFresh,
    "\(sheet.generatedPath) is not \(sheet.distPath): run npm run generate")
  let isDist = ConsoleStylesheet.text == css
  #expect(
    isDist,
    "ConsoleStylesheet.text is not \(sheet.distPath) as the compiler reads the generated literal")
}
