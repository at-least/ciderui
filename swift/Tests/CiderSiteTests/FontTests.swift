import CiderFonts
import Foundation
import Testing

@testable import generate

@Test func theFontsAreFontsFolder() throws {
  let got = try String(contentsOfFile: repositoryRoot + "/" + fontsPath, encoding: .utf8)
  // a Bool, so a failure prints the fix and not both sources
  let isFresh = try got == fontsSource(root: repositoryRoot)
  #expect(isFresh, "\(fontsPath) is not fonts/: run swift run generate")
  // the six faces' lengths leave each remainder by 3, so this reads every padding the decoder takes
  for font in Font.all {
    let name = URL(fileURLWithPath: font.path).lastPathComponent
    let file = try Data(contentsOf: URL(fileURLWithPath: repositoryRoot + "/fonts/" + name))
    let isFile = font.bytes == [UInt8](file)
    #expect(isFile, "\(font.path) is not its file in fonts/ as the library decodes it")
  }
}

@Test func theFontsAreEveryFontTheStylesheetsName() throws {
  var named: Set<String> = []
  for sheet in stylesheets {
    let css = try String(contentsOfFile: repositoryRoot + "/" + sheet.distPath, encoding: .utf8)
    for match in css.matches(of: /url\(["']?fonts\/([^)"']+)["']?\)/) {
      named.insert("/ciderui/fonts/" + match.output.1)
    }
  }
  #expect(Set(Font.all.map(\.path)) == named)
  #expect(Font.all.count == named.count, "a font is listed twice")
}

@Test func aFontIsServedAsWOFF2KeptForADay() {
  #expect(Font.contentType == "font/woff2")
  #expect(Font.cacheControl == "public, max-age=86400")
}
