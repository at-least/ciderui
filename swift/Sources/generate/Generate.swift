import Foundation

@main
enum Generate {
  static func main() throws {
    let lucide = try readLucide(root: packageRoot)
    try lucide.source.write(
      toFile: packageRoot + "/" + lucidePath, atomically: true, encoding: .utf8)
    print("wrote \(lucidePath): \(lucide.icons.count) icons of lucide-static \(lucide.version)")
  }
}

let lucidePath = "Sources/CiderIcons/Lucide.generated.swift"

/// Found from this file's place, so the generator runs from any directory.
let packageRoot = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
  .deletingLastPathComponent()
  .deletingLastPathComponent().path

struct SpecError: Error, CustomStringConvertible {
  let description: String
}
