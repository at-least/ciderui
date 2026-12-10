import ExampleSupport
import Foundation
import Testing
import TypedHTML

@testable import CiderSite

// Decision 7: the classes the kit writes are the ones ciderui's stylesheets define, and the type ladder is theirs.

@Test func theTypeLadderIsTypeCSS() throws {
  let css = try ciderUIFile("type.css")
  let want = css.split(separator: "\n").compactMap { line -> String? in
    guard line.hasPrefix("@utility cui-") else { return nil }
    return String(line.dropFirst("@utility ".count).prefix { $0 != " " && $0 != "{" })
  }
  let got = TypeStyle.allCases.map { Span(class: [$0.class]).render() }
  #expect(got == want.map { #"<span class="\#($0)"></span>"# })
}

@Test func eachKitClassIsOneCiderUIsStylesheetsDefine() throws {
  let root = try ciderui()
  var css = try ciderUIFile("base.css")
  for part in try FileManager.default.contentsOfDirectory(
    atPath: root.appendingPathComponent("components/site").path)
  {
    let sheet = root.appendingPathComponent("components/site/\(part)/\(part).css")
    css += (try? String(contentsOf: sheet, encoding: .utf8)) ?? ""
  }
  let classes = (Kit.classes + Scheme.allCases.map(\.class)).map { Span(class: [$0]).render() }
  let missing = classes.map {
    String($0.dropFirst(#"<span class=""#.count).dropLast(#""></span>"#.count))
  }
  .filter { name in
    css.range(of: "\\.\(name)(?![a-z0-9-])", options: .regularExpression) == nil
  }
  #expect(missing == [])
}
