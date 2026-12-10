import Foundation
import Testing

// Decision 13. Each rule is seen refusing a planted line, and each shape it must leave alone is seen passing.

/// The library modules the rules read.
let libraryModules = ["CiderKit", "CiderSite", "CiderConsole", "CiderIcons"]

@Test(arguments: libraryModules)
func theLibraryBreaksNoSourceRule(module: String) throws {
  let sources = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
    .deletingLastPathComponent()
    .deletingLastPathComponent().appendingPathComponent("Sources/\(module)")
  let files = try FileManager.default.contentsOfDirectory(atPath: sources.path).filter {
    $0.hasSuffix(".swift")
  }
  #expect(!files.isEmpty, "no Swift file in Sources/\(module)")
  var findings: [String] = []
  for file in files.sorted() {
    let source = try String(contentsOf: sources.appendingPathComponent(file), encoding: .utf8)
    findings += sourceFindings(source, isKitFile: file == "Kit.swift").map {
      "Sources/\(module)/\(file):\($0)"
    }
  }
  #expect(findings == [])
}

@Test(
  arguments: [
    ("struct A {\n  var x: Int\n}", "2: stored var x in A"),
    ("struct A {\n  var x = 0\n}", "2: stored var x in A"),
    ("struct A {\n  private(set) var x: Int\n}", "2: stored var x in A"),
    ("final class A {\n  var x: [Int] = []\n}", "2: stored var x in A"),
    ("struct A {\n  lazy var x = 0\n}", "2: stored var x in A"),
    ("struct A {\n  var x: Int {\n    didSet {}\n  }\n}", "2: stored var x in A"),
    ("struct A {\n  struct B {\n    var y: Int\n  }\n}", "3: stored var y in B"),
    ("enum A {\n  static var x = 0\n}", "2: static var x in A, state every caller shares"),
    (
      "extension A {\n  static var cache: [Int] = []\n}",
      "2: static var cache in A, state every caller shares"
    ),
    ("var counter = 0", "1: var counter at file scope, a global that changes"),
    ("final class A: @unchecked Sendable {}", "1: @unchecked Sendable"),
    ("nonisolated(unsafe) let shared = 0", "1: nonisolated(unsafe)"),
    ("public final class A {}", "1: public class A"),
    ("open class A {}", "1: public class A"),
    ("import Foundation", "1: import Foundation"),
    ("@_spi(Raw) import Foundation", "1: import Foundation"),
    ("let x = Int.random(in: 0..<2)", "1: random reaches randomness"),
    ("let s = \"at \\(Date())\"", "1: Date reaches a clock"),
    ("func f(a: Int? = .none, b: Int) {}", "1: a parameter defaulted to .none"),
    ("let c: Class = \"cui-btn\"", "1: a cui- string outside Kit.swift"),
    ("let x = Div(class: [\"cui-dl\", \"wide\"])", "1: a cui- string outside Kit.swift"),
    ("let id: ID = \"cui-globalnav-post-\\(place)\"", "1: a cui- string outside Kit.swift"),
    ("let s = #\"<p class=\"cui-x\">\"#", "1: a cui- string outside Kit.swift"),
  ])
func aPlantedLineIsRefused(source: String, want: String) {
  let got = sourceFindings(source).map { "\($0.line): \($0.problem)" }
  #expect(got == [want])
}

@Test(arguments: impureNames.keys.sorted().filter { $0 != "open" })
func eachImpureNameIsRefused(name: String) {
  let got = sourceFindings("func f() {\n  _ = \(name)()\n}").map(\.problem)
  #expect(got == ["\(name) reaches \(impureNames[name] ?? "")"])
}

@Test(
  arguments: [
    "struct A {\n  var x: Int { 1 }\n}",
    "struct A {\n  func f() {\n    var y = 0\n    y += 1\n  }\n}",
    "struct A: ~Copyable {\n  var bytes: [UInt8] = []\n}",
    "protocol P {\n  var x: Int { get }\n}",
    "let s = \"var x = Date() // open(\"",
    "// var x = Date()\nlet y = 0",
    "final class Storage: Sendable {\n  let x: Int\n}",
    "public struct A {}\npublic enum B {}\nfinal class C {}",
    "import TypedHTML",
    "@_spi(Raw) import TypedHTML",
    "/// writes `cui-btn` itself\nlet x = 0",
    "// cui-dl\nlet x = \"dl\"",
    "let x = Kit.btn",
    "extension Lucide {\n  public static func shuffle(class: [Class] = []) -> SVG {\n    icon(class: `class`)\n  }\n}",
  ])
func aCleanShapeIsNotRefused(source: String) {
  #expect(sourceFindings(source).map(\.description) == [])
}

@Test func aCuiStringIsWrittenInKitSwift() {
  #expect(
    sourceFindings("static let btn: Class = \"cui-btn\"", isKitFile: true).map(\.description) == [])
}
