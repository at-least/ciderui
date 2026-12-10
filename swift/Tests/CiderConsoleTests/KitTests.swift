import ExampleSupport
import Foundation
import Testing
import TypedHTML

@testable import CiderConsole

// Decision 7 for the console set: the classes the kit writes are the ones ciderui's console stylesheets define, and the
// type ladder is console-page.css's.

@Test func theConsoleTypeLadderIsConsolePageCSS() throws {
  let css = try ciderUIFile("components/console/console-page/console-page.css")
  let want = css.split(separator: "\n").compactMap { line -> String? in
    guard line.hasPrefix("@utility cui-") else { return nil }
    return String(line.dropFirst("@utility ".count).prefix { $0 != " " && $0 != "{" })
  }
  #expect(ConsoleTypeStyle.allCases.map(\.class.name) == want)
}

@Test func eachConsoleKitClassIsOneCiderUIsStylesheetsDefine() throws {
  let root = try ciderui()
  let components = root.appendingPathComponent("components/console")
  var css = try ciderUIFile("base.css")
  for part in try FileManager.default.contentsOfDirectory(atPath: components.path) {
    css +=
      (try? String(
        contentsOf: components.appendingPathComponent("\(part)/\(part).css"), encoding: .utf8))
      ?? ""
  }
  let missing = (Kit.classes + ConsoleScheme.allCases.map(\.class)).map(\.name).filter { name in
    css.range(of: "\\.\(name)(?![a-z0-9-])", options: .regularExpression) == nil
  }
  #expect(missing == [])
}
