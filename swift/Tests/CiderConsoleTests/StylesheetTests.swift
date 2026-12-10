import CiderConsole
import Foundation
import Testing

@testable import generate

@Test func theConsoleStylesheetIsDistConsoleCSS() throws {
  let sheet = try #require(stylesheets.first { $0.set == "console" })
  let css = try String(contentsOfFile: repositoryRoot + "/" + sheet.distPath, encoding: .utf8)
  let got = try String(contentsOfFile: repositoryRoot + "/" + sheet.generatedPath, encoding: .utf8)
  // a Bool, so a failure prints the fix and not both stylesheets
  let isFresh = got == sheet.source(css: css)
  #expect(
    isFresh,
    "\(sheet.generatedPath) is not \(sheet.distPath): run swift run generate after npm run dist")
  let isDist = ConsoleStylesheet.text == css
  #expect(
    isDist,
    "ConsoleStylesheet.text is not \(sheet.distPath) as the compiler reads the generated literal")
}
