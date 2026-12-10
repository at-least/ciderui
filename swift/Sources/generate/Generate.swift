import Foundation

/// `swift run generate`: writes Sources/CiderIcons/Lucide.generated.swift from the pinned `spec/lucide` (decision 12).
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

/// The package's root, found from this file's place in it, so the generator runs from any directory.
let packageRoot = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
  .deletingLastPathComponent()
  .deletingLastPathComponent().path

/// Why the pinned data cannot be written: the generator writes nothing then.
struct SpecError: Error, CustomStringConvertible {
  let description: String
}
