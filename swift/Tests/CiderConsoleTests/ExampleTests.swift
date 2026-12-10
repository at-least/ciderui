import CiderConsole
import ExampleSupport
import Foundation
import Testing
import TypedHTML

// Decisions 2 and 3 for the console set: each example ciderui's Go tests render, written by the Swift parts given the
// same inputs, is the example file's markup as the HTML parser reads it.

@Test(arguments: consoleExamples.filter { !drawnWithAPolyline.contains($0.testDescription) })
func eachConsoleExampleIsWhatItsPartWrites(_ example: ConsoleExample) throws {
  let got = canonical(render(try example.nodes()))
  let want = canonical(trimmed(try ciderUIFile(example.path)))
  #expect(got == want, "\(example.path)")
}

/// The examples whose icon is drawn by a Lucide `<polyline>`, which CiderIcons keeps and ciderui writes as the path
/// drawing the same line, thtml having no polyline (decision 12): `inbox`, the large empty state's.
let drawnWithAPolyline = ["empty/large"]

/// Each of `drawnWithAPolyline` is its example's markup once each `<polyline points>` is read as ciderui's path, the
/// points joined `M x yL x y…`, and differs without it.
@Test(arguments: consoleExamples.filter { drawnWithAPolyline.contains($0.testDescription) })
func eachConsoleExampleDrawnWithAPolylineIsWhatItsPartWrites(_ example: ConsoleExample) throws {
  let written = render(try example.nodes())
  let want = canonical(trimmed(try ciderUIFile(example.path)))
  #expect(canonical(asCiderUIPaths(written)) == want, "\(example.path)")
  #expect(
    canonical(written) != want,
    "\(example.path) needs no reading: take it out of drawnWithAPolyline")
}

/// `html` with each `<polyline points="…"` written as ciderui's `<path d="…"` (scripts/build-lucide's asPath).
private func asCiderUIPaths(_ html: String) -> String {
  html.replacing(/<polyline points="([^"]*)"(.*?)\/>/) { match in
    let numbers = match.output.1.split(whereSeparator: { $0 == " " || $0 == "," })
    let pairs = stride(from: 0, to: numbers.count, by: 2).map {
      numbers[$0] + " " + numbers[$0 + 1]
    }
    return "<path d=\"M" + pairs.joined(separator: "L") + "\"" + match.output.2 + "/>"
  }
}

/// No console example is refused by TypedHTML's page check, each read as a fragment of a page.
@Test(arguments: consoleExamples)
func eachConsoleExampleIsCheckedAsAFragment(_ example: ConsoleExample) throws {
  let got = Fragment(try example.nodes()).check().map { "\($0.path): \($0.rule)" }
  #expect(got == [])
}

/// Every console example is held but those no Go test renders, which ciderui's browser tests read alone: a new one
/// changes this list.
@Test func everyConsoleExampleIsHeld() throws {
  let components = try ciderui().appendingPathComponent("components/console")
  var files: [String] = []
  for folder in try FileManager.default.contentsOfDirectory(atPath: components.path)
  where folder.hasPrefix("console-") {
    let examples = components.appendingPathComponent("\(folder)/examples")
    for file in (try? FileManager.default.contentsOfDirectory(atPath: examples.path)) ?? []
    where file.hasSuffix(".html") {
      files.append("\(folder.dropFirst("console-".count))/\(file.dropLast(".html".count))")
    }
  }
  let held = Set(consoleExamples.map(\.testDescription))
  #expect(
    files.filter { !held.contains($0) }.sorted() == [
      "menu/menu", "page/page", "sidebar/open",
      "skip/skip", "table/selected", "table/table", "tabs/many",
    ])
  #expect(held.count == consoleExamples.count, "an example is listed twice")
}

/// The console examples whose bytes differ from the file's, each only by decision 3's equivalences (`empty/large` by its
/// polyline too): a new one, or one that becomes equal byte for byte, changes this list.
@Test func theConsoleExamplesWrittenOtherwiseByteForByte() throws {
  var differ: [String] = []
  for example in consoleExamples
  where render(try example.nodes()) != trimmed(try ciderUIFile(example.path)) {
    differ.append(example.testDescription)
  }
  #expect(differ == consoleBytesDiffer)
}

/// Why each differs, by decision 3: TypedHTML writes an element's `id` before its `class` and `tabindex` after it, an
/// `<svg>`'s `xmlns` and its `width` and `height` before its `viewBox`, its `class` before its paint, and an SVG shape
/// self-closed (`<path/>`); the chart's plot is TypedHTML's `<svg>` with `preserveAspectRatio` put first (decision 16).
let consoleBytesDiffer = [
  "banner/banner", "banner/colors", "btn/icon", "chart/chart", "chart/empty", "checkbox/checkbox",
  "content/content", "content/rhythm", "dialog/dialog", "disclosure/disclosure", "empty/large",
  "field/fields", "field/select", "header/back", "sidebar/sidebar",
]

/// ciderui's TestTableCellIsTheExamplesCell: table.html, which no Go test renders whole, holds each cell a
/// `ConsoleTableCell` writes in a `<td>`.
@Test func aTableCellIsTheTableExamplesCell() throws {
  let table = canonical(
    trimmed(try ciderUIFile("components/console/console-table/examples/table.html")))
  for cell in [
    ConsoleTableCell(href: "#v1", label: "2025.10.16", detail: "iOS"),
    ConsoleTableCell(label: "2.12", detail: "iOS"),
  ] {
    let got = canonical(
      "<td>" + P(children: [cell]).render().dropFirst("<p>".count).dropLast("</p>".count) + "</td>")
    #expect(table.contains(got), "got: \(got)")
  }
}
