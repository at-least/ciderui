import Foundation

@main
enum Generate {
  static func main() throws {
    let lucide = try readLucide(root: repositoryRoot)
    try lucide.source.write(
      toFile: repositoryRoot + "/" + lucidePath, atomically: true, encoding: .utf8)
    print("wrote \(lucidePath): \(lucide.icons.count) icons of lucide-static \(lucide.version)")
    for sheet in stylesheets {
      let css = try String(contentsOfFile: repositoryRoot + "/" + sheet.distPath, encoding: .utf8)
      try sheet.source(css: css).write(
        toFile: repositoryRoot + "/" + sheet.generatedPath, atomically: true, encoding: .utf8)
      print("wrote \(sheet.generatedPath) from \(sheet.distPath)")
    }
    try fontsSource(root: repositoryRoot).write(
      toFile: repositoryRoot + "/" + fontsPath, atomically: true, encoding: .utf8)
    print("wrote \(fontsPath) from fonts/")
    for autocomplete in autocompletes {
      try autocomplete.source.write(
        toFile: repositoryRoot + "/" + autocomplete.generatedPath, atomically: true,
        encoding: .utf8)
      print("wrote \(autocomplete.generatedPath) from HTML's autofill field names")
    }
    for refusal in refusals {
      try refusal.source(root: repositoryRoot).write(
        toFile: repositoryRoot + "/" + refusal.generatedPath, atomically: true, encoding: .utf8)
      print("wrote \(refusal.generatedPath) from \(refusal.sourcesPath)")
    }
  }
}

let lucidePath = "swift/Sources/CiderIcons/Lucide.generated.swift"

/// Found from this file's place, so the generator runs from any directory.
let repositoryRoot = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
  .deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent().path

struct SpecError: Error, CustomStringConvertible {
  let description: String
}
