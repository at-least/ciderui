import Foundation
import SourceRules
import Testing

/// What a site takes (decision 121): the four products and TypedHTML's, written as the manifest spells them.
private let siteDependencies = [
  "\"CiderSite\"", "\"CiderConsole\"", "\"CiderIcons\"", "\"CiderFonts\"", "typedHTML",
]
/// What a site imports: the products, TypedHTML, and what a test of them reads with.
private let siteImports: Set<String> = [
  "CiderSite", "CiderConsole", "CiderIcons", "CiderFonts", "TypedHTML", "Testing", "Foundation",
]

/// Each item of `AcceptanceTests`' `dependencies:` in Package.swift, as its tokens spell it, strings quoted; nil when
/// the manifest declares no such list.
private func acceptanceDependencies(manifest: String) -> [String]? {
  let tokens = lex(manifest)
  guard
    let name = tokens.indices.first(where: {
      $0 >= 4 && tokens[$0].kind == .string && tokens[$0].text == "AcceptanceTests"
        && tokens[$0 - 1].text == ":" && tokens[$0 - 2].text == "name"
        && tokens[$0 - 4].text == "testTarget"
    }),
    let list = tokens[name...].indices.dropLast(2).first(where: {
      tokens[$0].text == "dependencies" && tokens[$0 + 1].text == ":" && tokens[$0 + 2].text == "["
    })
  else { return nil }
  var items: [String] = []
  var item = ""
  var depth = 0
  for token in tokens[(list + 3)...] {
    switch token.text {
    case "[", "(": depth += 1
    case ")": depth -= 1
    case "]" where depth == 0:
      if !item.isEmpty { items.append(item) }
      return items
    case "]": depth -= 1
    case "," where depth == 0:
      items.append(item)
      item = ""
      continue
    default: break
    }
    item += token.kind == .string ? "\"\(token.text)\"" : token.text
  }
  return nil
}

/// Each import of an acceptance test's source that is not a plain `import` of what a site imports (a `@testable` or
/// an `@_spi(…)` one among them), as `<line>: <its tokens>`.
private func refusedImports(in source: String) -> [String] {
  let tokens = lex(source)
  let importLines = Set(tokens.filter { $0.kind == .word && $0.text == "import" }.map(\.line))
  return importLines.sorted().compactMap { line in
    let words = tokens.filter { $0.line == line }.map(\.text)
    return words.count == 2 && words[0] == "import" && siteImports.contains(words[1])
      ? nil : "\(line): \(words.joined(separator: " "))"
  }
}

/// Each top-level `package` declaration of the products and CiderKit: visible to a test target of this package, but
/// not to a site, so the import rule alone does not keep it out of an acceptance test.
private func packageNames() throws -> Set<String> {
  var names: Set<String> = []
  for module in ["CiderKit", "CiderSite", "CiderConsole", "CiderIcons", "CiderFonts"] {
    for file in files(
      under: root.appendingPathComponent("swift/Sources/\(module)"), suffix: ".swift")
    {
      for line in try String(contentsOf: file, encoding: .utf8).split(separator: "\n") {
        let words = line.split(whereSeparator: { " :<({".contains($0) })
        if line.hasPrefix("package "), words.count > 2,
          ["struct", "enum", "class", "protocol", "func", "let", "var", "typealias"].contains(
            words[1])
        {
          names.insert(String(words[2]))
        }
      }
    }
  }
  return names
}

/// An acceptance test goes in through what a site calls and reads the result back the same way: its target takes the
/// products a site takes, and its files import them plainly, so a test naming an internal does not compile there.
@Test func anAcceptanceTestTakesAndImportsOnlyWhatASiteDoes() throws {
  let manifest = try String(
    contentsOf: root.appendingPathComponent("Package.swift"), encoding: .utf8)
  let dependencies = acceptanceDependencies(manifest: manifest)
  #expect(
    dependencies == siteDependencies,
    "Package.swift's AcceptanceTests takes \(dependencies.map { "\($0)" } ?? "no dependencies: list"): give it exactly \(siteDependencies), and move a test that needs more to its unit's test target (decision 121)"
  )
  let folder = root.appendingPathComponent("swift/Tests/AcceptanceTests")
  let sources = files(under: folder, suffix: ".swift")
  #expect(!sources.isEmpty, "no Swift file in swift/Tests/AcceptanceTests")
  var refused: [String] = []
  for file in sources {
    let source = try String(contentsOf: file, encoding: .utf8)
    refused += refusedImports(in: source).map {
      "swift/Tests/AcceptanceTests/\(file.path.dropFirst(folder.path.count + 1)):\($0)"
    }
  }
  let packageOnly = try packageNames()
  #expect(packageOnly.contains("Kit"), "read no package declaration: \(packageOnly)")
  var named: [String] = []
  for file in sources {
    for token in lex(try String(contentsOf: file, encoding: .utf8))
    where token.kind == .word && packageOnly.contains(token.text) {
      named.append(
        "swift/Tests/AcceptanceTests/\(file.path.dropFirst(folder.path.count + 1)):\(token.line): \(token.text)"
      )
    }
  }
  #expect(
    named == [],
    "an acceptance test names only what a site can: \(packageOnly.sorted().joined(separator: ", ")) are the kit's package declarations: write what the part writes, or move the test to its unit's test target (decision 121)"
  )
  #expect(
    refused == [],
    "an acceptance test imports what a site imports, plainly (\(siteImports.sorted().joined(separator: ", "))): a test of an internal, @testable or @_spi, goes in its unit's test target (decision 121)"
  )
}
