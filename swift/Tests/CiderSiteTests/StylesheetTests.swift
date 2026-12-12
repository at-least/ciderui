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

/// What the system's gzip reads from `bytes`, which it checks against their CRC-32 and length.
private func gunzipped(_ bytes: [UInt8]) throws -> String {
  let file = FileManager.default.temporaryDirectory.appending(
    path: "ciderui-\(UUID().uuidString).gz")
  try Data(bytes).write(to: file)
  defer { try? FileManager.default.removeItem(at: file) }
  let gzip = Process()
  gzip.executableURL = URL(fileURLWithPath: "/usr/bin/env")
  gzip.arguments = ["gzip", "-dc", file.path]
  let output = Pipe()
  gzip.standardOutput = output
  try gzip.run()
  let data = output.fileHandleForReading.readDataToEndOfFile()
  gzip.waitUntilExit()
  #expect(gzip.terminationStatus == 0, "gzip -dc exited \(gzip.terminationStatus)")
  return String(decoding: data, as: UTF8.self)
}

/// Decision 127: no text, one byte, the longest match over and over, matches past the window, and every byte value
/// of UTF-8 text (the literal codes of 8 and 9 bits).
@Test(arguments: [
  "", "a", String(repeating: "ab", count: 40_000),
  (0..<3_000).map { "\($0 * 7919 % 40_009)é→" }.joined(separator: ";"),
])
func theGzipIsTheText(_ text: String) throws {
  #expect(try gunzipped(gzip(text)) == text)
}

@Test func theGzipHeaderNamesNoTimeNoFileAndNoSystem() {
  #expect(Array(gzip("a").prefix(10)) == [0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255])
}
