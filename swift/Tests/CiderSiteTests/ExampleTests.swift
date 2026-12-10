import Foundation
import Testing
import TypedHTML

// Decisions 2 and 3: each example ciderui's Go tests render, written by the Swift part given the same inputs, is the
// example file's markup as the HTML parser reads it.

@Test(arguments: siteExamples)
func eachExampleIsWhatItsPartWrites(_ example: SiteExample) throws {
  let got = canonical(render(try example.nodes()))
  let want = canonical(trimmed(try ciderUIFile(example.path)))
  #expect(got == want, "\(example.path)")
}

/// The examples whose bytes differ from the file's, each only by decision 3's equivalences, which
/// `eachExampleIsWhatItsPartWrites` holds: a new one, or one that becomes equal byte for byte, changes this list.
@Test func theExamplesWrittenOtherwiseByteForByte() throws {
  var differ: [String] = []
  for example in siteExamples
  where render(try example.nodes()) != trimmed(try ciderUIFile(example.path)) {
    differ.append(example.testDescription)
  }
  #expect(differ == bytesDiffer)
}

/// Why each differs, by decision 3: TypedHTML writes an element's `id` before its `class`, a global attribute in its
/// own order (`autofocus` after `class`), a bare boolean (`hidden`), an `<svg>`'s `xmlns` and its `width` and `height`
/// before its `viewBox`, and an SVG shape self-closed (`<path/>`).
let bytesDiffer = [
  "accordion/accordion", "btn/icon", "field/field", "field/filled", "field/error", "field/disabled",
  "field/prefix",
  "field/help", "globalnav/globalnav", "globalnav/post", "option/option", "option/checked",
]

/// Every example ciderui holds for the site set is one these tests hold, but those no Go part writes: the footer's
/// directory and the list, which its Zola theme alone writes (ciderui decisions 47 and 76).
@Test func everyExampleOfTheSiteSetIsHeld() throws {
  let components = try ciderui().appendingPathComponent("components/site")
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

/// An example's nodes as one fragment of a page, which is what an example is: TypedHTML's check judges among them all
/// but a reference to an id outside the fragment (its decision 33), such as the `#main` a page's `<main>` supplies.
private struct Fragment: FlowPart {
  let content: [any Flow]
}

/// No example is refused by TypedHTML's page check.
@Test(arguments: siteExamples)
func eachExampleIsCheckedAsAFragment(_ example: SiteExample) throws {
  let got = Fragment(content: try example.nodes()).check().map { "\($0.path): \($0.rule)" }
  #expect(got == [])
}
