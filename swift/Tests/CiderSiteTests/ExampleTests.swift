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
  "accordion/accordion", "field/field", "field/filled", "field/error", "field/disabled",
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

/// Each example as a whole page, `Document` around it, refused by TypedHTML's page check only where this list says
/// (principle 7 of the stage, reported): a link to an id the example's page lacks.
@Test(arguments: siteExamples)
func eachExamplePageIsCheckedWhole(_ example: SiteExample) throws {
  let page = Document(
    lang: "en", head: Head(title: "Example"), body: Body(children: walkable(try example.nodes())))
  let got = page.check().map { "\($0.path): \($0.rule)" }
  #expect(got == (checkRefusals[example.testDescription] ?? []))
}

let checkRefusals: [String: [String]] = [
  "btn/default": [##"body > a: href "#buy" names an id no element has"##],
  "btn/full-width": [##"body > a: href "#buy" names an id no element has"##],
  "btn/sizes": [
    ##"body > a:nth-of-type(1): href "#buy" names an id no element has"##,
    ##"body > a:nth-of-type(2): href "#buy" names an id no element has"##,
  ],
  "btn/variants": [
    ##"body > a:nth-of-type(1): href "#buy" names an id no element has"##,
    ##"body > a:nth-of-type(2): href "#buy" names an id no element has"##,
    ##"body > a:nth-of-type(3): href "#buy" names an id no element has"##,
  ],
  "btn/dark": [
    ##"body > section > a:nth-of-type(1): href "#learn" names an id no element has"##,
    ##"body > section > a:nth-of-type(2): href "#buy" names an id no element has"##,
  ],
  "link/inline": [##"body > p > a: href "#guide" names an id no element has"##],
  "ribbon/ribbon": [##"body > div > div > p > a: href "#checkout" names an id no element has"##],
  // The global nav's skip link lands on the page's own <main id="main">, which its example has none of: the part's
  // contract with its page, which the skip example holds.
  "globalnav/globalnav": [##"body > a: href "#main" names an id no element has"##],
  "globalnav/post": [##"body > a: href "#main" names an id no element has"##],
]
