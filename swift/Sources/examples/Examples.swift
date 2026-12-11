import Foundation
import TypedHTML

@main
enum WriteExamples {
  static func main() throws {
    for example in everyExample {
      try example.markup().write(
        to: repositoryRoot.appendingPathComponent(example.path), atomically: true,
        encoding: .utf8)
    }
    print("wrote \(everyExample.count) examples under components/")
  }
}

let everyExample = siteExamples + consoleExamples

/// The Zola theme's footer directory and list, which no Swift part writes (decisions 47, 76): written by hand, and
/// test/zola/zola.test.ts holds the theme to them.
let handWritten: Set = [
  "components/site/footer/examples/directory.html", "components/site/list/examples/list.html",
]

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
