import Foundation
import SourceRules
import Testing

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
    findings += libraryFindings(source, isKitFile: file == "Kit.swift").map {
      "Sources/\(module)/\(file):\($0)"
    }
  }
  #expect(findings == [])
}

@Test(
  arguments: [
    ("import Foundation", "1: import Foundation"),
    ("let c: Class = \"cui-btn\"", "1: a cui- string outside Kit.swift"),
    ("let x = Div(class: [\"cui-dl\", \"wide\"])", "1: a cui- string outside Kit.swift"),
    ("let id: ID = \"cui-globalnav-post-\\(place)\"", "1: a cui- string outside Kit.swift"),
    ("let s = #\"<p class=\"cui-x\">\"#", "1: a cui- string outside Kit.swift"),
  ])
func aPlantedLineIsRefused(source: String, want: String) {
  let got = libraryFindings(source).map { "\($0.line): \($0.problem)" }
  #expect(got == [want])
}

@Test(
  arguments: [
    "import TypedHTML\nimport CiderKit\nimport CiderIcons",
    "@_spi(Raw) import TypedHTML",
    "/// writes `cui-btn` itself\nlet x = 0",
    "// cui-dl\nlet x = \"dl\"",
    "let x = Kit.btn",
  ])
func aCleanShapeIsNotRefused(source: String) {
  #expect(libraryFindings(source).map(\.description) == [])
}

@Test func aCuiStringIsWrittenInKitSwift() {
  #expect(
    libraryFindings("static let btn: Class = \"cui-btn\"", isKitFile: true).map(\.description) == []
  )
}

let unlintedTargets = [
  "generate": "writes Swift source, no page",
  "SourceRulesTests": "reads this package's files, builds no page",
]

@Test func everyTargetThatBuildsPagesUsesTheLintPlugin() throws {
  let manifest = try String(
    contentsOf: URL(fileURLWithPath: #filePath).deletingLastPathComponent()
      .deletingLastPathComponent().deletingLastPathComponent().appendingPathComponent(
        "Package.swift"), encoding: .utf8)
  let tokens = lex(manifest)
  let targets = targetPlugins(tokens)
  #expect(
    Set(targets.map(\.name))
      == Set(
        libraryModules + [
          "ExampleSupport", "CiderSiteTests", "CiderConsoleTests", "CiderIconsTests",
        ] + unlintedTargets.keys))
  let lintValue = tokens.drop { $0.text != "lint" }.prefix(20).map(\.text).joined(separator: " ")
  #expect(lintValue.contains("plugin ( name : TypedHTMLLint"), "let lint: \(lintValue)")
  let unlinted = targets.filter { !$0.usesLint }.map(\.name)
  #expect(
    unlinted.sorted() == unlintedTargets.keys.sorted(),
    "a target that builds pages takes plugins: lint (TypedHTML's decision 40)")
}

@Test func aTargetWithoutThePluginIsFound() {
  let manifest = """
    let lint: [Target.PluginUsage] = []
    let package = Package(targets: [
      .target(name: "A", dependencies: ["B"], plugins: lint),
      .testTarget(name: "ATests", swiftSettings: [.define("X")]),
    ])
    """
  #expect(
    targetPlugins(lex(manifest)).map { "\($0.name) \($0.usesLint)" } == [
      "A true", "ATests false",
    ])
}

/// Each `.target(`, `.testTarget(` and `.executableTarget(` call: its name, and whether its arguments hold `plugins:
/// lint`.
func targetPlugins(_ tokens: [Token]) -> [(name: String, usesLint: Bool)] {
  var found: [(name: String, usesLint: Bool)] = []
  for (index, token) in tokens.enumerated()
  where ["target", "testTarget", "executableTarget"].contains(token.text) && index > 0
    && tokens[index - 1].text == "." && index + 1 < tokens.count && tokens[index + 1].text == "("
  {
    var depth = 0
    var name = ""
    var usesLint = false
    for position in (index + 1)..<tokens.count {
      let current = tokens[position]
      if current.text == "(" || current.text == "[" { depth += 1 }
      if current.text == ")" || current.text == "]" { depth -= 1 }
      if depth == 0 { break }
      guard depth == 1, position + 2 < tokens.count, tokens[position + 1].text == ":" else {
        continue
      }
      if current.text == "name" { name = tokens[position + 2].text }
      if current.text == "plugins" { usesLint = tokens[position + 2].text == "lint" }
    }
    found.append((name, usesLint))
  }
  return found
}
