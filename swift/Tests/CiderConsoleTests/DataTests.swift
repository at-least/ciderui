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
    ariaLabel: "Acme", home: "/", wordmark: "Acme", skipLabel: "Skip to Content",
    openAriaLabel: "Menu", closeAriaLabel: "Close",
    section: ConsoleSidebar.Section(item: ConsoleSidebar.Item(href: "/jobs", label: "Jobs")),
    current: "/jobs/1"
  )
  .render()
  #expect(!tabs.contains("aria-current"), "got: \(tabs)")
  #expect(!sidebar.contains("aria-current"), "got: \(sidebar)")
}
