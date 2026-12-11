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
    "\(sheet.generatedPath) is not \(sheet.distPath): run npm run generate")
  let isDist = ConsoleStylesheet.text == css
  #expect(
    isDist,
    "ConsoleStylesheet.text is not \(sheet.distPath) as the compiler reads the generated literal")
}

@Test func theConsoleStylesheetIsServedAsCSSKeptForGood() {
  #expect(ConsoleStylesheet.contentType == "text/css; charset=utf-8")
  #expect(ConsoleStylesheet.cacheControl == "public, max-age=31536000, immutable")
}
