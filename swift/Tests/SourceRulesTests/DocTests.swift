import Foundation
import SourceRules
import Testing

private func read(_ url: URL) throws -> String {
  try String(contentsOf: url, encoding: .utf8)
}

private func swiftNames() throws -> SwiftNames {
  let folders = [
    root.appendingPathComponent("swift/Sources"), root.appendingPathComponent("swift/Tests"),
    root.deletingLastPathComponent().appendingPathComponent("swift-typed-html/Sources"),
  ]
  // the compile-fail snippets hold names that do not compile, so a removed one would stay found
  let sources = try folders.flatMap {
    try files(under: $0, suffix: ".swift").filter { !$0.path.contains("/CompileFail/") }.map(read)
  }
  return try SwiftNames(sources: sources + [read(root.appendingPathComponent("Package.swift"))])
}

/// The Go kit is gone (decision 106): the Go names a document may cite are go-last's, as swift/scripts/go-last-names.sh
/// writes them.
private func goLastNames() throws -> Set<String> {
  Set(
    try read(root.appendingPathComponent("swift/docs/go-last-names.txt")).split(separator: "\n")
      .map(String.init))
}

/// DESIGN.md's other sections also name withdrawn parts and the Go kit's names as history, which no code holds, so they
/// are not read.
func swiftSection(_ design: String) -> String {
  let start = design.range(of: "\n## The Swift kit\n")
  guard let start else { return "" }
  let end = design.range(of: "\n## ", range: start.upperBound..<design.endIndex)
  return String(design[start.lowerBound..<(end?.lowerBound ?? design.endIndex)])
}

@Test(arguments: ["DESIGN.md", "swift/docs/comparison.md"])
func everyNameADocumentCitesExists(document: String) throws {
  let go = try goLastNames()
  #expect(
    go.count > 100,
    "swift/docs/go-last-names.txt holds \(go.count) names: run swift/scripts/go-last-names.sh")
  var text = try read(root.appendingPathComponent(document))
  if document == "DESIGN.md" {
    text = swiftSection(text)
    #expect(!text.isEmpty, "DESIGN.md lost its \"## The Swift kit\" heading")
  }
  let stale = try staleNames(text, swift: swiftNames(), go: go)
  #expect(
    stale.map(\.description) == [],
    "\(document) cites names the code lacks: fix each, or, a Go name of go-last, run swift/scripts/go-last-names.sh"
  )
}

@Test func aPlantedStaleNameIsFound() {
  let swift = SwiftNames(sources: [
    """
    public struct PillButton {
      public init(label: Words, action: Action, fileID: StaticString = #fileID, line: UInt = #line) {}
      public enum Action {
        case link(URLValue)
        case submit(disabled: Bool = false)
      }
    }
    public struct TextField {
      public init(title: Words, name: String) {
        self.init(other: 1)
      }
      public enum Action {
        case submit(disabled: Bool = false, value: String? = nil)
      }
    }
    struct CallSite {
      func text(_ words: Words) {}
    }
    func check() {}
    """
  ])
  let document = """
    Prose cites `PillButton(label:action:)`, `.submit(disabled:)`, `.link(_:)`, `check()`, `site.Btn` and `hidden`.
    Stale: `PillButtonX`, `PillButton(title:)`, `.submit(enabled:)`, `CallSite.text(of:named:)`,
    `TextField(name:title:)`, `TextField(other:)`, `PillButton.Action.submit(value:)`, `Pill
    Button`, then `NoSuchThing`.

    | Go | Swift |
    |---|---|
    | `Btn` | `PillButton` |
    | `PillButton` | `Btn` |
    """
  let got = staleNames(document, swift: swift, go: ["site", "Btn", "Check"])
  #expect(
    got.map(\.description) == [
      "2: `PillButtonX`", "2: `PillButton(title:)`", "2: `.submit(enabled:)`",
      "2: `CallSite.text(of:named:)`", "3: `TextField(name:title:)`", "3: `TextField(other:)`",
      "3: `PillButton.Action.submit(value:)`", "3: `Pill\nButton`", "4: `NoSuchThing`",
      "9: `PillButton`", "9: `Btn`",
    ])
}

func publicTypes(_ source: String) -> [String] {
  let tokens = lex(source)
  var names: [String] = []
  var depth = 0
  for (index, token) in tokens.enumerated() {
    switch token.text {
    case "{": depth += 1
    case "}": depth -= 1
    case "public":
      let declaration = ["struct", "enum", "class", "protocol", "typealias", "actor"]
      var next = index + 1
      while next < tokens.count, ["final", "indirect"].contains(tokens[next].text) { next += 1 }
      if depth == 0, next + 1 < tokens.count, declaration.contains(tokens[next].text) {
        names.append(tokens[next + 1].text)
      }
    default: break
    }
  }
  return names
}

@Test func everyPublicConsoleTypeIsNamedForTheSet() throws {
  let sources = files(
    under: root.appendingPathComponent("swift/Sources/CiderConsole"), suffix: ".swift")
  let names = try sources.flatMap { try publicTypes(read($0)) }
  #expect(names.count > 20, "read \(names)")
  #expect(names.filter { !$0.hasPrefix("Console") } == [])
}

@Test func aPlantedConsoleTypeOfAnotherNameIsFound() {
  let source = """
    public struct ConsoleBadge {
      public struct Item {}
    }
    public enum Badge {}
    public indirect enum Tree {}
    struct Hidden {}
    """
  #expect(publicTypes(source).filter { !$0.hasPrefix("Console") } == ["Badge", "Tree"])
}

private func checkRows(_ comparison: String, set heading: String) -> [(count: Int, place: String)] {
  let lines = comparison.split(separator: "\n").map(String.init)
  guard let start = lines.firstIndex(of: heading) else { return [] }
  var rows: [(Int, String)] = []
  for line in lines[(start + 1)...] {
    if line.hasPrefix("## ") { break }
    let cells = line.split(separator: "|").map { $0.trimmingCharacters(in: .whitespaces) }
    guard cells.count == 4, let first = cells[0].split(separator: "–").first, let from = Int(first)
    else { continue }
    let to = cells[0].split(separator: "–").last.flatMap { Int($0) } ?? from
    rows.append((to - from + 1, cells[3]))
  }
  return rows
}

private func kind(_ place: String) -> (kind: String, rule: String?) {
  guard let open = place.firstIndex(of: "("), !place.hasPrefix("check()") else {
    return (place, nil)
  }
  let kind = place[..<open].trimmingCharacters(in: .whitespaces)
  let rule = place[place.index(after: open)...].dropLast()
  return (kind, Int(rule) == nil ? String(rule) : nil)
}

private func table(_ comparison: String, after caption: String) -> [String: [Int]] {
  let lines = comparison.split(separator: "\n").map(String.init)
  guard let start = lines.firstIndex(where: { $0.hasPrefix(caption) }) else { return [:] }
  var rows: [String: [Int]] = [:]
  for line in lines[(start + 1)...].drop(while: { !$0.hasPrefix("|") }) {
    guard line.hasPrefix("|") else { break }
    let cells = line.split(separator: "|").map { $0.trimmingCharacters(in: .whitespaces) }
    let numbers = cells.dropFirst().compactMap { Int($0) }
    if !numbers.isEmpty { rows[cells[0]] = numbers }
  }
  return rows
}

@Test func theComparisonsCountsAreItsRows() throws {
  let comparison = try read(root.appendingPathComponent("swift/docs/comparison.md"))
  let kinds = ["compile", "by construction", "runtime", "check()", "gone"]
  var both = Array(repeating: 0, count: kinds.count + 1)
  var rules: [String: Int] = [:]
  for (set, heading) in [
    ("site", "## The site set's checks"), ("console", "## The console set's checks"),
  ] {
    let rows = checkRows(comparison, set: heading)
    var counts = kinds.map { wanted in
      rows.filter { kind($0.place).kind == wanted }.map(\.count).reduce(0, +)
    }
    counts.append(rows.map(\.count).reduce(0, +))
    #expect(counts.last == counts.dropLast().reduce(0, +), "a \(set) row of no kind: \(rows)")
    #expect(table(comparison, after: "## Counts")[set] == counts, "\(set): the rows give \(counts)")
    both = zip(both, counts).map(+)
    for row in rows {
      if let rule = kind(row.place).rule { rules[rule, default: 0] += row.count }
    }
  }
  #expect(table(comparison, after: "## Counts")["both"] == both, "both: the rows give \(both)")
  #expect(
    table(comparison, after: "The runtime rows by rule").mapValues { $0[0] } == rules,
    "the rows' rules give \(rules)")
}

func callSites(_ sources: [String], of names: Set<String>) -> [String: Int] {
  var counts: [String: Int] = [:]
  for source in sources {
    let tokens = lex(source)
    var depth = 0
    var skipping: Int?
    for (index, token) in tokens.enumerated() {
      switch token.text {
      case "{":
        if skipping == nil, index >= 2, tokens[index - 2].text == "extension",
          tokens[index - 1].text == "CallSite"
        {
          skipping = depth
        }
        depth += 1
      case "}":
        depth -= 1
        if skipping == depth { skipping = nil }
      default:
        if skipping == nil, names.contains(token.text), index + 1 < tokens.count,
          tokens[index + 1].text == "(", index == 0 || tokens[index - 1].text != "func"
        {
          counts[token.text, default: 0] += 1
        }
      }
    }
  }
  return counts
}

@Test func theComparisonsTrapSitesAreTheLibrarysCalls() throws {
  let comparison = try read(root.appendingPathComponent("swift/docs/comparison.md"))
  let sources = try ["swift/Sources/CiderSite", "swift/Sources/CiderConsole"].flatMap {
    try files(under: root.appendingPathComponent($0), suffix: ".swift")
      .filter { $0.lastPathComponent != "Kit.swift" }.map(read)
  }
  let written = table(comparison, after: "Trap sites").reduce(into: [String: Int]()) {
    let call = $1.key.trimmingCharacters(in: CharacterSet(charactersIn: "`"))
    $0[call] = $1.value[0]
  }
  #expect(written.count > 3, "read \(written)")
  #expect(callSites(sources, of: Set(written.keys)) == written)
}

@Test func aPlantedCallSiteIsCounted() {
  let source = """
    extension CallSite {
      func requireURL(_ url: URLValue) { require(true, "") }
    }
    struct A {
      init(site: CallSite) {
        site.requireURL("")
        site.require(true, "x")
      }
    }
    """
  #expect(callSites([source], of: ["requireURL", "require"]) == ["requireURL": 1, "require": 1])
}

@Test func theMarkupRulesCountsAreItsRows() throws {
  let comparison = try read(root.appendingPathComponent("swift/docs/comparison.md"))
  let places = checkRows(comparison, set: "## The markup checks' rules").map(\.place)
  let buckets = ["impossible", "ported", "dropped"]
  #expect(places.allSatisfy(buckets.contains), "a row of no bucket: \(places)")
  let counts = buckets.map { bucket in places.filter { $0 == bucket }.count } + [places.count]
  #expect(
    table(comparison, after: "| | impossible | ported | dropped | total |")["rules"] == counts,
    "the rows give \(counts)")
}
