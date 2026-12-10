import Foundation
import Testing
import TypedHTML

@testable import CiderConsole
@testable import examples

@Test func theConsoleTypeLadderIsConsolePageCSS() throws {
  let css = try repositoryFile("components/console/console-page/console-page.css")
  let want = css.split(separator: "\n").compactMap { line -> String? in
    guard line.hasPrefix("@utility cui-") else { return nil }
    return String(line.dropFirst("@utility ".count).prefix { $0 != " " && $0 != "{" })
  }
  #expect(ConsoleTypeStyle.allCases.map(\.class.name) == want)
}

@Test func eachConsoleKitClassIsOneCiderUIsStylesheetsDefine() throws {
  let root = repositoryRoot
  let components = root.appendingPathComponent("components/console")
  var css = try repositoryFile("base.css")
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
