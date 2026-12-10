import Foundation

@main
enum Generate {
  static func main() throws {
    let lucide = try readLucide(root: repositoryRoot)
    try lucide.source.write(
      toFile: repositoryRoot + "/" + lucidePath, atomically: true, encoding: .utf8)
    print("wrote \(lucidePath): \(lucide.icons.count) icons of lucide-static \(lucide.version)")
  }
}

let lucidePath = "swift/Sources/CiderIcons/Lucide.generated.swift"

/// Found from this file's place, so the generator runs from any directory.
let repositoryRoot = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
  .deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent().path

struct SpecError: Error, CustomStringConvertible {
  let description: String
}
