import Testing
import TypedHTML

@testable import CiderConsole

struct ConsoleDataCase: Sendable, CustomTestStringConvertible {
  let testDescription: String
  let node: any Flow
  let want: String
}

@Test(arguments: [
  ConsoleDataCase(
    testDescription: "a badge of no label", node: P(children: [ConsoleBadge(label: "")]),
    want: "<p></p>"),
  ConsoleDataCase(
    testDescription: "a banner of nothing", node: ConsoleBanner(color: .error), want: ""),
  ConsoleDataCase(
    testDescription: "a dl of no items", node: ConsoleDescriptionList(items: []), want: ""),
  ConsoleDataCase(
    testDescription: "a dl item of no term",
    node: ConsoleDescriptionList(items: [ConsoleDescriptionList.Item(term: "", details: [])]),
    want: #"<dl class="cui-console-dl"><dt></dt><dd></dd></dl>"#),
  ConsoleDataCase(testDescription: "a list of no rows", node: ConsoleList(rows: []), want: ""),
  ConsoleDataCase(
    testDescription: "a list row of no title or detail",
    node: ConsoleList(rows: [ConsoleList.Row(title: "")]),
    want: #"<div class="cui-console-list"><div class="cui-console-list-row"></div></div>"#),
  ConsoleDataCase(
    testDescription: "a status of no label",
    node: P(children: [ConsoleStatus(label: "", color: .info)]),
    want:
      #"<span class="cui-console-status" data-color="info"><span class="cui-console-status-mark"></span></span>"#
  ),
  ConsoleDataCase(
    testDescription: "a table of no rows",
    node: ConsoleTable(column: ConsoleTableColumn(label: "Job") { $0 }, rows: [String]()),
    want: "<tbody></tbody>"),
  ConsoleDataCase(
    testDescription: "a table cell of no label",
    node: P(children: [ConsoleTableCell(href: "/x", label: "")]),
    want: "<p></p>"),
  ConsoleDataCase(
    testDescription: "a section of no title", node: ConsoleSection(title: "", children: []),
    want: #"<h2 class="cui-console-h4-emph"></h2>"#),
  ConsoleDataCase(
    testDescription: "a dialog of no title, for a script to fill",
    node: ConsoleDialog(id: "d", title: "", action: ConsoleButton(label: "OK", action: .submit())),
    want: #"<h2 id="d-title" class="cui-console-dialog-title"></h2>"#),
  ConsoleDataCase(
    testDescription: "an empty message, for a script to fill",
    node: ConsoleMessage(content: .line([])),
    want: #"<p class="cui-console-message" role="status"></p>"#),
])
func consoleDataRendersWhateverItIs(_ data: ConsoleDataCase) {
  let got = data.node.render()
  if data.want.isEmpty {
    #expect(got == "")
  } else {
    #expect(got.contains(data.want), "got: \(got)")
  }
}

@Test func aDialogOfNoChildrenWritesNoBody() {
  let got = ConsoleDialog(
    id: "d", title: "Delete?", action: ConsoleButton(label: "OK", action: .submit())
  )
  .render()
  #expect(
    got
      == #"<dialog id="d" class="cui-console-dialog" aria-labelledby="d-title"><h2 id="d-title" class="cui-console-dialog-title">Delete?</h2><form method="dialog" class="cui-console-dialog-actions"><button type="submit" class="cui-console-btn">OK</button></form></dialog>"#,
    "got: \(got)")
}

@Test func tabsAndASidebarMarkNoneCurrentForAURLNoneLinksTo() {
  let tabs = ConsoleTabs(
    ariaLabel: "Project", tab: ConsoleTabs.Tab(label: "Issues", href: "/issues"),
    current: "/issues?page=2"
  )
  .render()
  let sidebar = ConsoleSidebar(
    wordmark: "Acme", home: "/",
    section: ConsoleSidebar.Section(item: ConsoleSidebar.Item(href: "/jobs", label: "Jobs")),
    ariaLabel: "Acme", skipLabel: "Skip to Content", openAriaLabel: "Menu",
    closeAriaLabel: "Close", current: "/jobs/1"
  )
  .render()
  #expect(!tabs.contains("aria-current"), "got: \(tabs)")
  #expect(!sidebar.contains("aria-current"), "got: \(sidebar)")
}

private func chart(_ values: [Int]) -> String {
  ConsoleChart(
    ariaLabel: "Events", peakLabel: { "peak \($0)" }, axis: ConsoleChart.Axis(start: "a", end: "b"),
    bars: values.map { ConsoleChart.Bar(title: "\($0)", value: $0) }
  )
  .render()
}

@Test func aChartOfNoBarsOrNoneAboveZeroWritesNoScaleAndFlatBars() {
  for values in [[], [0, 0], [-3, 0], [Int.min]] {
    let got = chart(values)
    #expect(!got.contains("cui-console-chart-scale"), "\(values) got: \(got)")
    let bars = got.split(separator: "<rect").count - 1
    let flat = got.split(separator: #"height="0""#).count - 1
    #expect(bars == values.count && flat == bars, "\(values) got: \(got)")
  }
}

@Test func aChartsBelowZeroBarIsDrawnAsZero() {
  #expect(chart([-5, 10]).contains(#"<title>-5</title><rect x="3" y="140" width="80" height="0""#))
}

@Test func aChartOfTheLargestCountsScalesThemWithoutOverflow() {
  let got = chart([Int.max, Int.max / 2])
  #expect(got.contains(#"y="4" width="80" height="136""#), "got: \(got)")
  #expect(got.contains(#"y="72" width="80" height="68""#), "got: \(got)")
}

@Test func aChartsHalfIsThePeaksHalfInDigits() {
  #expect(ConsoleChart.half(of: 24) == "12")
  #expect(ConsoleChart.half(of: 25) == "12.5")
  #expect(ConsoleChart.half(of: 1) == "0.5")
}

@Test func aChartsBarsShareThePlotOnceMoreThanSixWouldOverflowIt() {
  for count in [1, 6, 7, 30, 365] {
    let layout = ConsoleChart.Layout(count: count, peak: 1)
    let end = layout.x(of: count - 1) + layout.barWidth
    #expect(end <= ConsoleChart.Layout.width, "\(count) bars end at \(end)")
    #expect(layout.x(of: 1) > layout.x(of: 0) || count == 1, "\(count) bars")
  }
  let six = ConsoleChart.Layout(count: 6, peak: 1)
  #expect([six.x(of: 0), six.x(of: 1), six.barWidth] == [3, 89, 80])
}

@Test func aChartOfMoreBarsThanThePlotHasUnitsDrawsThemWithoutTrapping() {
  let got = chart(Array(repeating: 1, count: 2_000))
  #expect(got.contains(#"width="0""#), "got: \(got.prefix(400))")
}
