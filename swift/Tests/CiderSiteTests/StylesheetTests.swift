import CiderSite
import Foundation
import Testing

@testable import generate

@Test func theSiteStylesheetIsDistSiteCSS() throws {
  let sheet = try #require(stylesheets.first { $0.set == "site" })
  let css = try String(contentsOfFile: repositoryRoot + "/" + sheet.distPath, encoding: .utf8)
  let got = try String(contentsOfFile: repositoryRoot + "/" + sheet.generatedPath, encoding: .utf8)
  // a Bool, so a failure prints the fix and not both stylesheets
  let isFresh = got == sheet.source(css: css)
  #expect(
    isFresh,
    "\(sheet.generatedPath) is not \(sheet.distPath): run npm run generate")
  let isDist = SiteStylesheet.text == css
  #expect(
    isDist,
    "SiteStylesheet.text is not \(sheet.distPath) as the compiler reads the generated literal")
}

@Test func aStylesheetsDelimiterOutgrowsEveryHashRunInIt() {
  let source = Stylesheet(set: "site", module: "CiderSite", type: "SiteStylesheet").source(
    css: "a\"##b\\#c")
  #expect(source.contains("text = ###\"\"\"\n"))
  #expect(source.hasSuffix("\n\"\"\"###\n}\n"))
}

@Test func theHashIsFNV1a64() {
  #expect(fnv1a("") == "cbf29ce484222325")
  #expect(fnv1a("a") == "af63dc4c8601ec8c")
}

@Test func theSiteStylesheetIsServedAsCSSKeptForGood() {
  #expect(SiteStylesheet.contentType == "text/css; charset=utf-8")
  #expect(SiteStylesheet.cacheControl == "public, max-age=31536000, immutable")
}
