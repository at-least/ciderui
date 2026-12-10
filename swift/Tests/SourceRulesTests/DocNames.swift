import Foundation

// What the documents cite is held to the code: every name DESIGN.md and docs/comparison.md write in backticks exists
// where it says (decision 24), and the counts docs/comparison.md gives are its rows' and the library's.

/// The repository's root, and its neighbours' (decision 2: the tests read the checkouts beside this one).
let root = URL(fileURLWithPath: #filePath).deletingLastPathComponent().deletingLastPathComponent()
  .deletingLastPathComponent()

/// Every file under `folder` whose name ends in `suffix`, skipping build products and Node's packages.
func files(under folder: URL, suffix: String) -> [URL] {
  let skipped: Set<String> = [".build", "node_modules", ".git"]
  var found: [URL] = []
  let walk = FileManager.default.enumerator(at: folder, includingPropertiesForKeys: nil)
  while let url = walk?.nextObject() as? URL {
    if skipped.contains(url.lastPathComponent) {
      walk?.skipDescendants()
    } else if url.lastPathComponent.hasSuffix(suffix) {
      found.append(url)
    }
  }
  return found.sorted { $0.path < $1.path }
}

/// What a body of Swift code declares and uses: its words (comments and strings dropped), the types it declares or
/// extends, and the labels of each `func`, `init` and enum `case`, keyed by the path of the type that declares it
/// (`PillButton.init`, `ConsoleButton.Action.submit`; `f` at file scope), `fileID` and `line` left out as the
/// documents leave them out.
struct SwiftNames {
  var words: Set<String> = []
  var types: Set<String> = []
  var signatures: [String: [[String]]] = [:]

  init(sources: [String]) {
    for source in sources {
      let tokens = lex(source)
      var scopes: [String] = []
      var pendingType: String?
      for (index, token) in tokens.enumerated() {
        if token.kind == .word { words.insert(token.text) }
        let owner = scopes.last ?? ""
        switch token.text {
        case "struct", "enum", "class", "protocol", "actor", "extension":
          var next = index + 1
          var path: [String] = []
          // an extension of a nested type names its path (`extension ConsoleButton.Action`)
          while next < tokens.count, tokens[next].kind == .word {
            path.append(tokens[next].text)
            guard next + 2 < tokens.count, tokens[next + 1].text == "." else { break }
            next += 2
          }
          if token.kind == .word, let name = path.last {
            let isExtension = token.text == "extension"
            pendingType = ((isExtension || owner.isEmpty ? [] : [owner]) + path).joined(
              separator: ".")
            types.insert(name)
          }
        case "{":
          scopes.append(pendingType ?? owner)
          pendingType = nil
        case "}":
          _ = scopes.popLast()
        case "func", "case":
          guard token.kind == .word, index + 2 < tokens.count, tokens[index + 1].kind == .word,
            !["let", "var"].contains(tokens[index + 1].text)
          else { continue }
          let labels = parameterLabels(tokens, from: index + 2, isCase: token.text == "case")
          signatures[path(owner, tokens[index + 1].text), default: []].append(labels ?? [])
        case "init":
          // `self.init(…)` and `.init(…)` call an init; they declare none
          guard index == 0 || tokens[index - 1].text != "." else { continue }
          if let labels = parameterLabels(tokens, from: index + 1, isCase: false) {
            signatures[path(owner, "init"), default: []].append(labels)
          }
        default:
          break
        }
      }
    }
  }

  private func path(_ owner: String, _ name: String) -> String {
    owner.isEmpty ? name : "\(owner).\(name)"
  }

  /// The labels of the parameter list opening at `start` (after a generic clause or an init's `?`), nil when none
  /// opens there. A case's unlabeled value is `_`, as a document writes it (`.link(_:)`).
  private func parameterLabels(_ tokens: [Token], from start: Int, isCase: Bool) -> [String]? {
    var index = start
    if index < tokens.count, tokens[index].text == "?" || tokens[index].text == "<" {
      while index < tokens.count, tokens[index].text != "(", tokens[index].text != "{" {
        index += 1
      }
    }
    guard index < tokens.count, tokens[index].text == "(" else { return nil }
    var segments: [[Token]] = [[]]
    var depth = 0
    index += 1
    while index < tokens.count {
      let text = tokens[index].text
      if text == ")" && depth == 0 { break }
      if text == "(" || text == "[" { depth += 1 }
      if text == ")" || text == "]" { depth -= 1 }
      if text == "," && depth == 0 {
        segments.append([])
      } else {
        segments[segments.count - 1].append(tokens[index])
      }
      index += 1
    }
    let labels: [String] = segments.filter { !$0.isEmpty }.map { segment in
      if segment.count > 1, segment[0].kind == .word, segment[1].text == ":" {
        return segment[0].text
      }
      if !isCase, segment.count > 2, segment[0].kind == .word, segment[2].text == ":" {
        return segment[0].text
      }
      return "_"
    }
    return labels.filter { $0 != "fileID" && $0 != "line" }
  }

  /// Whether a declaration whose path ends in `path` (`Action.submit` is `PillButton.Action.submit`'s and
  /// `ConsoleButton.Action.submit`'s) takes `labels` in their order, each declared one the document leaves out
  /// defaulted or not (`.command(_:for:)` of `command(_:for:disabled:)`).
  func declares(_ path: String, labels: [String]) -> Bool {
    let declared = signatures.filter { $0.key == path || $0.key.hasSuffix(".\(path)") }
      .flatMap(\.value)
    return declared.contains { declaration in
      var rest = declaration[...]
      for label in labels {
        guard let at = rest.firstIndex(of: label) else { return false }
        rest = rest[(at + 1)...]
      }
      return true
    }
  }
}

/// The identifiers of Go source, comments and all: a Go name a document cites is found among them.
func goWords(_ sources: [String]) -> Set<String> {
  var words: Set<String> = []
  for source in sources {
    var word = ""
    for character in source.unicodeScalars {
      if character == "_" || CharacterSet.alphanumerics.contains(character), character.isASCII {
        word.unicodeScalars.append(character)
      } else {
        if !word.isEmpty { words.insert(word) }
        word = ""
      }
    }
    if !word.isEmpty { words.insert(word) }
  }
  return words
}

/// Where a cited name must exist: a table's Go column cites ciderui's Go, its other columns this package's Swift or
/// TypedHTML's, and prose either.
enum Citing {
  case swift
  case go
  case either
}

/// One name a document cites that its code lacks.
struct StaleName: Equatable, CustomStringConvertible {
  let line: Int
  let span: String

  var description: String {
    "\(line): `\(span)`"
  }
}

/// Each code span of `markdown` (a document) with the line it opens on and what it cites. Prose is read a paragraph
/// at a time, so a span that wraps is one span, holding its line break, which `staleNames` refuses.
func codeSpans(_ markdown: String) -> [(line: Int, span: String, citing: Citing)] {
  var spans: [(Int, String, Citing)] = []
  var columns: [String] = []
  var paragraph: [(line: Int, text: String)] = []
  func endParagraph() {
    let text = paragraph.map(\.text).joined(separator: "\n")
    for (offset, span) in codeSpansOf(text) {
      let line = paragraph[text[..<offset].filter { $0 == "\n" }.count].line
      spans.append((line, span, .either))
    }
    paragraph = []
  }
  for (offset, line) in markdown.split(separator: "\n", omittingEmptySubsequences: false)
    .enumerated()
  {
    let text = String(line)
    guard text.hasPrefix("|") else {
      columns = []
      if text.trimmingCharacters(in: .whitespaces).isEmpty {
        endParagraph()
      } else {
        paragraph.append((offset + 1, text))
      }
      continue
    }
    endParagraph()
    let cells = tableCells(text)
    if columns.isEmpty {
      columns = cells
      continue
    }
    for (place, cell) in cells.enumerated() {
      let citing: Citing = place < columns.count && columns[place] == "Go" ? .go : .swift
      spans += codeSpansOf(cell).map { (offset + 1, $0.span, citing) }
    }
  }
  endParagraph()
  return spans
}

/// A table row's cells, split at the bars outside code spans.
private func tableCells(_ row: String) -> [String] {
  var cells: [String] = []
  var cell = ""
  var inCode = false
  for character in row.dropFirst() {
    if character == "`" { inCode.toggle() }
    if character == "|" && !inCode {
      cells.append(cell.trimmingCharacters(in: .whitespaces))
      cell = ""
    } else {
      cell.append(character)
    }
  }
  return cells
}

/// The code spans of `text`, each with where it opens: a double-backquoted span whole, then single ones.
private func codeSpansOf(_ text: String) -> [(offset: String.Index, span: String)] {
  var spans: [(String.Index, String)] = []
  var rest = Substring(text)
  while let open = rest.firstIndex(of: "`") {
    let fence = rest[open...].hasPrefix("``") ? "``" : "`"
    let start = rest.index(open, offsetBy: fence.count)
    guard let close = rest[start...].range(of: fence) else { break }
    spans.append((open, String(rest[start..<close.lowerBound])))
    rest = rest[close.upperBound...]
  }
  return spans
}

/// The standard library's functions the documents cite by their labels.
let standardLibrary: Set<String> = ["precondition"]

/// The names `markdown` cites that the code lacks: a span that wraps (no program reads it), a name not among the words
/// of the code it cites, or a function, an init or a case cited with labels that no declaration of its type takes;
/// a function no type here declares is one of `standardLibrary`.
func staleNames(_ markdown: String, swift: SwiftNames, go: Set<String>) -> [StaleName] {
  var stale: [StaleName] = []
  // A span that names code: a name, or a dotted path of names (`ConsoleChart.Bar`, `.submit`), a generic clause after
  // the first (`ConsoleTable<Row>`), then labels or an argument in parentheses, then `?`. Anything else (a class, an
  // attribute, markup, a path, a Go composite) is no name.
  let namePattern =
    #/^(\.?)([A-Za-z_][A-Za-z0-9_]*)(?:<[A-Za-z, ]*>)?((?:\.[A-Za-z_][A-Za-z0-9_]*)*)(?:\(([^()]*)\))?\??$/#
  for (line, span, citing) in codeSpans(markdown) {
    if span.contains("\n") {
      stale.append(StaleName(line: line, span: span))
      continue
    }
    guard let match = span.wholeMatch(of: namePattern) else { continue }
    let leadingDot = match.1 == "."
    let head = String(match.2)
    let members = match.3.split(separator: ".").map(String.init)
    let arguments = match.4.map(String.init)
    let isLabels = arguments.map { $0.isEmpty || $0.hasSuffix(":") } ?? false
    // a lowercase word alone is an attribute, a parameter or a keyword (`hidden`, `href`, `nonisolated(unsafe)`), not
    // a name the code declares, unless it is camel case (a function, a test) or a call's labels follow it
    if !leadingDot, members.isEmpty, head.first?.isLowercase == true,
      !head.contains(where: \.isUppercase) && !isLabels
    {
      continue
    }
    let names = [head] + members
    let found: (String) -> Bool =
      switch citing {
      case .swift: { swift.words.contains($0) }
      case .go: { go.contains($0) }
      case .either: { swift.words.contains($0) || go.contains($0) }
      }
    // a Go package's name (`need`, `site`) is no identifier of the code it qualifies
    let checked =
      !leadingDot && head.first?.isLowercase == true && !members.isEmpty ? members : names
    if !checked.allSatisfy(found) {
      stale.append(StaleName(line: line, span: span))
      continue
    }
    guard citing != .go, let arguments, isLabels,
      arguments.allSatisfy({ $0.isLetter || $0 == "_" || $0 == ":" })
    else { continue }
    // a Go call cited in prose (`example.Check`) is not Swift's to declare
    if citing == .either, !checked.allSatisfy(swift.words.contains) { continue }
    let labels = arguments.split(separator: ":").map(String.init)
    let callee = names[names.count - 1]
    let path = (names + (callee.first?.isUppercase == true ? ["init"] : [])).joined(separator: ".")
    // a member of a type this code does not declare is the standard library's
    let owner = callee.first?.isUppercase == true ? callee : names.dropLast().last
    if let owner, !swift.types.contains(owner) { continue }
    if owner == nil, standardLibrary.contains(callee) { continue }
    if swift.declares(path, labels: labels) { continue }
    stale.append(StaleName(line: line, span: span))
  }
  return stale
}
