import Foundation
import Testing

@testable import generate

/// Decision 94: the TypedHTML values a page gives a part, each checked in the part's init under its parameter's name.
private let checkedTypes: Set<String> = [
  "Words", "Words?", "ID", "ID?", "FormName", "FormName?", "LanguageTag", "[Class]",
]

/// Each parameter of a checked type the init's text, or a `Self.<name>(` function it calls, checks by name: its label,
/// the name it is read by and its type.
func uncheckedParameters(of partInit: PartInit, in source: String) throws -> [(
  label: String, name: String, type: String
)] {
  let lines = source.split(separator: "\n", omittingEmptySubsequences: false)
  var text = partInit.text
  for call in partInit.text.matches(of: #/Self\.(\w+)\(/#) {
    let opener = "static func \(call.output.1)("
    if let place = lines.firstIndex(where: { $0.contains(opener) }) {
      text += "\n" + declaration(in: lines, at: place)
    }
  }
  return try partInit.parameters.filter { checkedTypes.contains($0.type) }.compactMap { parameter in
    // `content message: Content`: the body reads the second word
    let signature = partInit.text.firstMatch(
      of: try Regex(
        "\\b\(parameter.label) (\\w+): \(NSRegularExpression.escapedPattern(for: parameter.type))"))
    let name = signature.flatMap { $0.output[1].substring.map(String.init) } ?? parameter.label
    let written = name == "class" ? "`class`" : name
    let checked =
      parameter.type == "[Class]"
      ? text.contains("requirePageClasses(\(written), named:")
      : text.contains("check(\(written), named:")
    return checked ? nil : (parameter.label, written, parameter.type)
  }
}

@Test(arguments: ["CiderSite", "CiderConsole", "CiderIcons"])
func eachValueAPageGivesAPartIsCheckedUnderItsParametersName(module: String) throws {
  let folder = repositoryRoot + "/swift/Sources/" + module
  let names = try FileManager.default.contentsOfDirectory(atPath: folder)
    .filter {
      $0.hasSuffix(".swift") && !$0.hasSuffix(".generated.swift") && $0 != "Refusals.swift"
    }
    .sorted()
  var misses: [String] = []
  for file in names {
    let source = try String(contentsOfFile: folder + "/" + file, encoding: .utf8)
    var types: Set<String> = []
    for partInit in try partInits(in: source, types: &types) {
      let part = partInit.type.replacing(#/<.*>/#, with: "")
      for miss in try uncheckedParameters(of: partInit, in: source) {
        let fix =
          miss.type == "[Class]"
          ? "site.requirePageClasses(\(miss.name), named: \"\(part) \(miss.label)\")"
          : "site.check(\(miss.name), named: \"\(part) \(miss.label)\")"
        misses.append(
          "swift/Sources/\(module)/\(file):\(partInit.line): \(part)'s init checks no \(miss.label) (\(miss.type)): add `\(fix)` before it builds an element"
        )
      }
    }
  }
  #expect(misses == [], "\(misses.joined(separator: "\n"))")
}
