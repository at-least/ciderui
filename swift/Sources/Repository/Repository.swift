import Foundation

/// The repository's root, found from this file's place, so the generator, the examples' writer and the tests run from
/// any directory.
package let repositoryRoot = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
  .deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent().path

/// The text of the file at `path`, from the repository's root.
package func repositoryFile(_ path: String) throws -> String {
  try String(contentsOfFile: repositoryRoot + "/" + path, encoding: .utf8)
}
