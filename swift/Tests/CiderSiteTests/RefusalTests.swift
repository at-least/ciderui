import Foundation
import Testing

@testable import generate

@Test(arguments: refusals.map(\.module))
func theRefusalsAreWhatTheGeneratorWritesNow(module: String) throws {
  let refusal = try #require(refusals.first { $0.module == module })
  let got = try String(
    contentsOfFile: repositoryRoot + "/" + refusal.generatedPath, encoding: .utf8)
  // a Bool, so a failure prints the fix and not both files
  let isFresh = try got == refusal.source(root: repositoryRoot)
  #expect(
    isFresh,
    "\(refusal.generatedPath) is stale: run swift run generate (in a new checkout after npm ci and npm run dist)"
  )
}

@Test func anInitIsReadWithItsTypesPathAndEachParameter() throws {
  var types: Set<String> = []
  let inits = try partInits(
    in: #"""
      public struct Part: FlowPart {
        public init(
          content message: Content, label: Words = "a, \"b)", fileID: StaticString = #fileID,
          cell: @escaping @Sendable (Row) -> (any Flow)?
        ) {}

        public struct Item: Sendable {
          public init(href: URLValue, icon: [Class: (Int, Int)]) {}
        }
      }

      extension Part.Item {
        public init(action: Action) {}
      }
      """#, types: &types)
  #expect(types == ["Part", "Part.Item"])
  #expect(inits.map(\.type) == ["Part", "Part.Item", "Part.Item"])
  #expect(
    inits.first?.parameters == [
      Parameter(label: "content", type: "Content", defaultText: ""),
      Parameter(label: "label", type: "Words", defaultText: #" = "a, \"b)""#),
      Parameter(label: "fileID", type: "StaticString", defaultText: " = #fileID"),
      Parameter(label: "cell", type: "@escaping @Sendable (Row) -> (any Flow)?", defaultText: ""),
    ])
  #expect(inits[1].parameters.map(\.type) == ["URLValue", "[Class: (Int, Int)]"])
}

@Test func aNestedTypesBareNameOfAnOuterTypeIsWrittenWhole() {
  let types: Set<String> = [
    "GlobalNav", "GlobalNav.Action", "GlobalNav.Link", "GlobalNav.Link.Kind",
  ]
  let action = Parameter(label: "action", type: "Action", defaultText: " = .link(\"Action\")")
  #expect(
    action.written(qualifying: "GlobalNav.Link", types: types)
      == #"action: GlobalNav.Action = .link("Action")"#)
  let kind = Parameter(label: "kind", type: "Kind?", defaultText: "")
  #expect(kind.written(qualifying: "GlobalNav.Link", types: types) == "kind: Kind?")
}

@Test(arguments: autocompletes.map(\.module))
func theAutocompleteTokensAreWhatTheGeneratorWritesNow(module: String) throws {
  let autocomplete = try #require(autocompletes.first { $0.module == module })
  let got = try String(
    contentsOfFile: repositoryRoot + "/" + autocomplete.generatedPath, encoding: .utf8)
  // a Bool, so a failure prints the fix and not both files
  let isFresh = got == autocomplete.source
  #expect(isFresh, "\(autocomplete.generatedPath) is stale: run swift run generate")
}
