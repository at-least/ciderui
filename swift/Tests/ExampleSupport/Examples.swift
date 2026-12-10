import Foundation
import TypedHTML

// What the sets' tests read from ciderui (decision 2) and the equality they hold a part's markup to (decision 3).

/// The package's root, from this file's place in it (Tests/ExampleSupport).
public let packageRoot = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
  .deletingLastPathComponent().deletingLastPathComponent()

/// ciderui's checkout beside this package, whose examples are the contract (decision 2).
public func ciderui() throws -> URL {
  let root = packageRoot.deletingLastPathComponent().appendingPathComponent("ciderui")
  guard FileManager.default.fileExists(atPath: root.appendingPathComponent("components/site").path)
  else {
    throw MissingCiderUI(path: root.path)
  }
  return root
}

struct MissingCiderUI: Error, CustomStringConvertible {
  let path: String

  var description: String {
    "\(path) is absent: these tests read ciderui's examples and stylesheets; clone ciderui beside this package (DESIGN.md decision 2)"
  }
}

/// A file of ciderui's, read as text.
public func ciderUIFile(_ path: String) throws -> String {
  try String(contentsOf: try ciderui().appendingPathComponent(path), encoding: .utf8)
}

/// An example file under ciderui's markup normalization (its internal/example's `Trimmed`): each line's leading and
/// trailing whitespace dropped, the lines joined with nothing between.
public func trimmed(_ html: String) -> String {
  html.split(separator: "\n", omittingEmptySubsequences: false)
    .map { $0.trimmingCharacters(in: .whitespacesAndNewlines) }
    .joined()
}

/// The markup of `nodes` written one after another, as a page writes them side by side.
public func render(_ nodes: [any Flow]) -> String {
  nodes.map { $0.render() }.joined()
}

/// HTML's boolean attributes the examples and parts write: present or absent, the value the empty string or the
/// name (common-microsyntaxes.html, "Boolean attributes"), so `hidden`, `hidden=""` and `hidden="hidden"` are one.
let booleanAttributes: Set<String> = [
  "autofocus", "checked", "disabled", "formnovalidate", "hidden", "inert", "multiple", "novalidate",
  "open",
  "readonly", "required", "selected",
]

/// The elements that have no end tag (syntax.html's void elements).
let voidElements: Set<String> = [
  "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "track",
  "wbr",
]

/// The markup as the HTML parser reads it, one token a line (decision 3): a start tag with its attributes in name
/// order, a boolean attribute bare, `xmlns` of the SVG namespace on an `<svg>` dropped (the parser puts an `<svg>` in
/// that namespace either way), a self-closed `<path/>` as its start and end tags, character references decoded.
public func canonical(_ html: String) -> [String] {
  var tokens: [String] = []
  var text = ""
  var index = html.startIndex
  func flush() {
    if !text.isEmpty { tokens.append("text \(decoded(text))") }
    text = ""
  }
  while index < html.endIndex {
    if html[index] == "<", let close = html[index...].firstIndex(of: ">") {
      flush()
      let tag = String(html[html.index(after: index)..<close])
      index = html.index(after: close)
      if tag.hasPrefix("!") {
        tokens.append(tag.lowercased().hasPrefix("!doctype") ? "doctype" : "comment \(tag)")
      } else if tag.hasPrefix("/") {
        tokens.append("end \(tag.dropFirst().lowercased())")
      } else {
        tokens += startTag(tag)
      }
    } else {
      text.append(html[index])
      index = html.index(after: index)
    }
  }
  flush()
  return tokens
}

private func startTag(_ tag: String) -> [String] {
  var body = Substring(tag)
  let selfClosing = body.hasSuffix("/")
  if selfClosing { body = body.dropLast() }
  let name = String(body.prefix { !$0.isWhitespace }).lowercased()
  var rest = body.dropFirst(name.count)
  var attributes: [(String, String?)] = []
  while true {
    rest = rest.drop { $0.isWhitespace }
    guard !rest.isEmpty else { break }
    let attributeName = String(rest.prefix { !$0.isWhitespace && $0 != "=" }).lowercased()
    rest = rest.dropFirst(attributeName.count).drop { $0.isWhitespace }
    var value: String?
    if rest.first == "=" {
      rest = rest.dropFirst().drop { $0.isWhitespace }
      if let quote = rest.first, quote == "\"" || quote == "'" {
        let inner = rest.dropFirst().prefix { $0 != quote }
        value = decoded(String(inner))
        rest = rest.dropFirst(inner.count + 2)
      } else {
        let inner = rest.prefix { !$0.isWhitespace }
        value = decoded(String(inner))
        rest = rest.dropFirst(inner.count)
      }
    }
    if booleanAttributes.contains(attributeName),
      value == "" || value?.lowercased() == attributeName
    {
      value = nil
    }
    if name == "svg" && attributeName == "xmlns" && value == "http://www.w3.org/2000/svg" {
      continue
    }
    attributes.append((attributeName, value))
  }
  let written = attributes.sorted { $0.0 < $1.0 }.map { name, value in
    value.map { " \(name)=\"\($0)\"" } ?? " \(name)"
  }
  let start = "start \(name)" + written.joined()
  return selfClosing && !voidElements.contains(name) ? [start, "end \(name)"] : [start]
}

/// Text with its character references decoded: the five XML ones and numeric ones, which the examples and TypedHTML
/// write.
private func decoded(_ text: String) -> String {
  guard text.contains("&") else { return text }
  var out = ""
  var index = text.startIndex
  while index < text.endIndex {
    if text[index] == "&", let semicolon = text[index...].firstIndex(of: ";") {
      let name = text[text.index(after: index)..<semicolon]
      let named = ["amp": "&", "lt": "<", "gt": ">", "quot": "\"", "apos": "'"]
      var scalar: Unicode.Scalar?
      if name.hasPrefix("#x") || name.hasPrefix("#X") {
        scalar = UInt32(name.dropFirst(2), radix: 16).flatMap(Unicode.Scalar.init)
      } else if name.hasPrefix("#") {
        scalar = UInt32(name.dropFirst()).flatMap(Unicode.Scalar.init)
      }
      if let replacement = named[String(name)] ?? scalar.map({ String(Character($0)) }) {
        out += replacement
        index = text.index(after: semicolon)
        continue
      }
    }
    out.append(text[index])
    index = text.index(after: index)
  }
  return out
}

/// An example's nodes as one fragment of a page, which is what an example is: TypedHTML's check judges among them all
/// but a reference to an id outside the fragment (its decision 33), such as the `#main` a page's `<main>` supplies.
public struct Fragment: FlowPart {
  public let content: [any Flow]

  public init(_ content: [any Flow]) {
    self.content = content
  }
}
