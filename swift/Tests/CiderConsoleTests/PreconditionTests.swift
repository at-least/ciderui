import CiderIcons
import Testing
import TypedHTML

@testable import CiderConsole

// An exit test's trap names its `#expect` line: the macro moves the body into a function of its own.

private func expectTrap(
  _ result: ExitTest.Result?, line: Int, _ words: String,
  sourceLocation: SourceLocation = #_sourceLocation
) {
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(
    stderr.contains("CiderConsoleTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)",
    sourceLocation: sourceLocation)
  #expect(stderr.contains(words), "stderr: \(stderr)", sourceLocation: sourceLocation)
}

private func sidebar(home: URLValue, fileID: StaticString = #fileID, line: UInt = #line) {
  _ = ConsoleSidebar(
    wordmark: "Acme", home: home,
    section: ConsoleSidebar.Section(item: ConsoleSidebar.Item(href: "/jobs", label: "Jobs")),
    ariaLabel: "Console", skipLabel: "Skip", openAriaLabel: "Menu", closeAriaLabel: "Close",
    fileID: fileID, line: line)
}

@Test func aButtonOfEmptyWordsTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleButton(label: "", action: .button())
  }
  expectTrap(result, line: line, #"Words "" are empty or whitespace"#)
}

private let emptyPeakLabelLine = #line + 2
private func chartOfAnEmptyPeakLabel() {
  _ = ConsoleChart(
    ariaLabel: "Events", peakLabel: { _ in "" }, axis: ConsoleChart.Axis(start: "Mon", end: "Sun"),
    bars: [ConsoleChart.Bar(title: "Mon: 1", value: 1)])
}

private let emptyColumnLine = #line + 3
private func tableOfAnEmptyColumn() {
  let job = ConsoleTableColumn<String>(label: "Job") { $0 }
  let empty = ConsoleTableColumn<String>(label: "") { $0 }
  _ = ConsoleTable(column: job, otherColumns: [empty], rows: [])
}

@Test func aChartsEmptyPeakLabelTrapsOnTheChartsLine() async {
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    chartOfAnEmptyPeakLabel()
  }
  expectTrap(result, line: emptyPeakLabelLine, #"Words "" are empty or whitespace"#)
}

@Test func aTableColumnOfNoLabelTrapsOnItsLine() async {
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    tableOfAnEmptyColumn()
  }
  expectTrap(result, line: emptyColumnLine, #"Words "" are empty or whitespace"#)
}

@Test func aContentOfNoTitleTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleContent(title: "")
  }
  expectTrap(result, line: line, #"Words "" are empty or whitespace"#)
}

@Test func aSidebarOfNoWordmarkTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleSidebar(
      wordmark: "", home: "/",
      section: ConsoleSidebar.Section(item: ConsoleSidebar.Item(href: "/jobs", label: "Jobs")),
      ariaLabel: "Console", skipLabel: "Skip", openAriaLabel: "Menu", closeAriaLabel: "Close")
  }
  expectTrap(result, line: line, #"Words "" are empty or whitespace"#)
}

@Test func aButtonGivenAKitClassTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleButton(label: "Save", action: .submit(), class: ["cui-console-btn-icon"])
  }
  expectTrap(
    result, line: line,
    "ConsoleButton class \"cui-console-btn-icon\": the class is the kit's, written by its parts: give a class of the page's own, or ConsoleTypeStyle's"
  )
}

@Test func aButtonsScriptDataOfTheButtonsOwnNameTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleButton.ScriptData(name: "variant", value: "x")
  }
  expectTrap(
    result, line: line,
    "ConsoleButton.ScriptData name \"variant\": data-variant is the button's own, set by variant:; give the page's script a name of its own"
  )
}

@Test func aButtonsScriptDataOfItsColorTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleButton.ScriptData(name: "color", value: "x")
  }
  expectTrap(
    result, line: line,
    "ConsoleButton.ScriptData name \"color\": data-color is the button's own, set by destructive:;")
}

@Test func aButtonsScriptDataOfItsSizeTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleButton.ScriptData(name: "size", value: "x")
  }
  expectTrap(
    result, line: line,
    "ConsoleButton.ScriptData name \"size\": data-size is the button's own, set by size:;")
}

@Test func aBackOfNoHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleContent.Back(href: "", label: "Jobs")
  }
  expectTrap(result, line: line, "ConsoleContent.Back href is empty: give the URL it links to")
}

@Test func aDialogIDWithASpaceTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleDialog(
      id: "con firm", title: "Delete?", action: ConsoleButton(label: "OK", action: .submit()))
  }
  expectTrap(result, line: line, "ID \"con firm\": an id is one token")
}

@Test func aFieldOfAnEmptyIDTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleField(label: "Name", id: "", control: .input())
  }
  expectTrap(result, line: line, "ID \"\": an id is one token")
}

@Test func aPageOfNoLangTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsolePage(lang: "", content: ConsoleContent(title: "Jobs"))
  }
  expectTrap(result, line: line, "LanguageTag \"\": a language tag is BCP 47's")
}

@Test func aSidebarOfNoHomeTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    sidebar(home: "")
  }
  expectTrap(result, line: line, "ConsoleSidebar home is empty")
}

@Test func aSidebarOfTwoItemsOfOneHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleSidebar(
      wordmark: "Acme", home: "/",
      section: ConsoleSidebar.Section(item: ConsoleSidebar.Item(href: "/jobs", label: "Jobs")),
      otherSections: [
        ConsoleSidebar.Section(item: ConsoleSidebar.Item(href: "/jobs", label: "All Jobs"))
      ], ariaLabel: "Console", skipLabel: "Skip", openAriaLabel: "Menu", closeAriaLabel: "Close")
  }
  expectTrap(
    result, line: line, "ConsoleSidebar items 1 and 2 have one href: give each its own page")
}

@Test func aSidebarItemOfNoHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleSidebar.Item(href: "", label: "Jobs", icon: Lucide.bell())
  }
  expectTrap(result, line: line, "ConsoleSidebar.Item href is empty")
}

@Test func tabsOfTwoTabsOfOneHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleTabs(
      ariaLabel: "Project", tab: ConsoleTabs.Tab(label: "Overview", href: "/"),
      otherTabs: [
        ConsoleTabs.Tab(label: "Issues", href: "/issues"),
        ConsoleTabs.Tab(label: "Home", href: "/"),
      ])
  }
  expectTrap(result, line: line, "ConsoleTabs tabs 1 and 3 have one href")
}

@Test func aTabOfNoHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleTabs.Tab(label: "Overview", href: "")
  }
  expectTrap(result, line: line, "ConsoleTabs.Tab href is empty")
}

@Test func aNumberFieldGivenAPatternTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleField(
      label: "Count", id: "n", control: .input(type: .number, pattern: "[0-9]+"))
  }
  expectTrap(
    result, line: line,
    "ConsoleField pattern: a number input ignores pattern (HTML's input element)")
}
