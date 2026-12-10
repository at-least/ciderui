import ExampleSupport
import Foundation
import Testing
import TypedHTML

@Test(arguments: siteExamples)
func eachExampleIsWhatItsPartWrites(_ example: SiteExample) throws {
  let got = canonical(render(try example.nodes()))
  let want = canonical(trimmed(try repositoryFile(example.path)))
  #expect(got == want, "\(example.path)")
}

@Test func theExamplesWrittenOtherwiseByteForByte() throws {
  var differ: [String] = []
  for example in siteExamples
  where render(try example.nodes()) != trimmed(try repositoryFile(example.path)) {
    differ.append(example.testDescription)
  }
  #expect(differ == bytesDiffer)
}

let bytesDiffer = [
  "accordion/accordion", "btn/icon", "field/field", "field/filled", "field/error", "field/disabled",
  "field/prefix",
  "field/help", "globalnav/globalnav", "globalnav/post", "option/option", "option/checked",
]

@Test func everyExampleOfTheSiteSetIsHeld() throws {
  let components = repositoryRoot.appendingPathComponent("components/site")
  var files: [String] = []
  for part in try FileManager.default.contentsOfDirectory(atPath: components.path) {
    let examples = components.appendingPathComponent("\(part)/examples")
    for file in (try? FileManager.default.contentsOfDirectory(atPath: examples.path)) ?? []
    where file.hasSuffix(".html") {
      files.append("\(part)/\(file.dropLast(".html".count))")
    }
  }
  let held = Set(siteExamples.map(\.testDescription))
  #expect(files.filter { !held.contains($0) }.sorted() == ["footer/directory", "list/list"])
  #expect(held.count == siteExamples.count, "an example is listed twice")
}

@Test(arguments: siteExamples)
func eachExampleIsCheckedAsAFragment(_ example: SiteExample) throws {
  let got = Fragment(try example.nodes()).check().map { "\($0.path): \($0.rule)" }
  #expect(got == [])
}
