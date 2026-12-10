import Foundation
import TypedHTML

public let packageRoot = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
  .deletingLastPathComponent().deletingLastPathComponent()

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

public func ciderUIFile(_ path: String) throws -> String {
  try String(contentsOf: try ciderui().appendingPathComponent(path), encoding: .utf8)
}

public func trimmed(_ html: String) -> String {
  html.split(separator: "\n", omittingEmptySubsequences: false)
    .map { $0.trimmingCharacters(in: .whitespacesAndNewlines) }
    .joined()
}

public func render(_ nodes: [any Flow]) -> String {
  nodes.map { $0.render() }.joined()
}

let booleanAttributes: Set<String> = [
  "autofocus", "checked", "disabled", "formnovalidate", "hidden", "inert", "multiple", "novalidate",
  "open",
  "readonly", "required", "selected",
]

/// syntax.html's void elements.
let voidElements: Set<String> = [
  "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "track",
  "wbr",
]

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

/// The five XML named references and numeric ones: all the examples and TypedHTML write.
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

public struct Fragment: FlowPart {
  public let content: [any Flow]

  public init(_ content: [any Flow]) {
    self.content = content
  }
}
