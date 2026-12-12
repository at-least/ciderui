import Foundation
import TypedHTML

@main
enum WriteExamples {
  static func main() throws {
    // Every example is made before any is written, so a throw leaves components/ as it was.
    let markups = try everyExample.map { (path: $0.path, text: try $0.markup()) }
    for markup in markups {
      try markup.text.write(
        to: repositoryRoot.appendingPathComponent(markup.path), atomically: true, encoding: .utf8)
    }
    print("wrote \(everyExample.count) examples under components/")
  }
}

let everyExample = siteExamples + consoleExamples

/// The Zola theme's footer directory, which no Swift part writes (decision 47): written by hand, and
/// test/zola/zola.test.ts holds the theme to it.
let handWritten: Set = ["components/site/footer/examples/directory.html"]

struct Example: Sendable, CustomStringConvertible {
  let path: String
  let nodes: @Sendable () throws -> [any Flow]

  init(site part: String, id: String, nodes: @escaping @Sendable () throws -> [any Flow]) {
    path = "components/site/\(part)/examples/\(id).html"
    self.nodes = nodes
  }

  init(console part: String, id: String, nodes: @escaping @Sendable () throws -> [any Flow]) {
    path = "components/console/console-\(part)/examples/\(id).html"
    self.nodes = nodes
  }

  var description: String {
    path
  }

  /// The file's text: each node's markup on its own line, so the space between two inline nodes is kept.
  func markup() throws -> String {
    try nodes().map { $0.render() + "\n" }.joined()
  }
}

/// Found from this file's place, so the writer runs from any directory.
let repositoryRoot = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
  .deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent()

func repositoryFile(_ path: String) throws -> String {
  try String(contentsOf: repositoryRoot.appendingPathComponent(path), encoding: .utf8)
}

/// Nodes checked by TypedHTML's page check as the fragment of a page an example is (TypedHTML decision 33).
struct Fragment: FlowPart {
  let content: [any Flow]

  init(_ content: [any Flow]) {
    self.content = content
  }
}
