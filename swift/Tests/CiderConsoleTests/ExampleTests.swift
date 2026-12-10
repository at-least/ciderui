import CiderConsole
import ExampleSupport
import Foundation
import Testing
import TypedHTML

@Test(arguments: consoleExamples.filter { !drawnWithAPolyline.contains($0.testDescription) })
func eachConsoleExampleIsWhatItsPartWrites(_ example: ConsoleExample) throws {
  let got = canonical(render(try example.nodes()))
  let want = canonical(trimmed(try repositoryFile(example.path)))
  #expect(got == want, "\(example.path)")
}

let drawnWithAPolyline = ["empty/large"]

@Test(arguments: consoleExamples.filter { drawnWithAPolyline.contains($0.testDescription) })
func eachConsoleExampleDrawnWithAPolylineIsWhatItsPartWrites(_ example: ConsoleExample) throws {
  let written = render(try example.nodes())
  let want = canonical(trimmed(try repositoryFile(example.path)))
  #expect(canonical(asCiderUIPaths(written)) == want, "\(example.path)")
  #expect(
    canonical(written) != want,
    "\(example.path) needs no reading: take it out of drawnWithAPolyline")
}

/// ciderui's scripts/build-lucide `asPath`.
private func asCiderUIPaths(_ html: String) -> String {
  html.replacing(/<polyline points="([^"]*)"(.*?)\/>/) { match in
    let numbers = match.output.1.split(whereSeparator: { $0 == " " || $0 == "," })
    let pairs = stride(from: 0, to: numbers.count, by: 2).map {
      numbers[$0] + " " + numbers[$0 + 1]
    }
    return "<path d=\"M" + pairs.joined(separator: "L") + "\"" + match.output.2 + "/>"
  }
}

@Test(arguments: consoleExamples)
func eachConsoleExampleIsCheckedAsAFragment(_ example: ConsoleExample) throws {
  let got = Fragment(try example.nodes()).check().map { "\($0.path): \($0.rule)" }
  #expect(got == [])
}

@Test func everyConsoleExampleIsHeld() throws {
  let components = repositoryRoot.appendingPathComponent("components/console")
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

@Test func theConsoleExamplesWrittenOtherwiseByteForByte() throws {
  var differ: [String] = []
  for example in consoleExamples
  where render(try example.nodes()) != trimmed(try repositoryFile(example.path)) {
    differ.append(example.testDescription)
  }
  #expect(differ == consoleBytesDiffer)
}

let consoleBytesDiffer = [
  "banner/banner", "banner/colors", "btn/icon", "chart/chart", "chart/empty", "checkbox/checkbox",
  "content/content", "content/rhythm", "dialog/dialog", "disclosure/disclosure", "empty/large",
  "field/fields", "field/select", "header/back", "sidebar/sidebar",
]

/// table.html, which no Go test renders whole (ciderui's TestTableCellIsTheExamplesCell).
@Test func aTableCellIsTheTableExamplesCell() throws {
  let table = canonical(
    trimmed(try repositoryFile("components/console/console-table/examples/table.html")))
  for cell in [
    ConsoleTableCell(href: "#v1", label: "2025.10.16", detail: "iOS"),
    ConsoleTableCell(label: "2.12", detail: "iOS"),
  ] {
    let got = canonical(
      "<td>" + P(children: [cell]).render().dropFirst("<p>".count).dropLast("</p>".count) + "</td>")
    #expect(table.contains(got), "got: \(got)")
  }
}
