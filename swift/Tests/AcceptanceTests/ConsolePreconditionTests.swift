import CiderConsole
import CiderIcons
import Testing
import TypedHTML

private func writeSidebar(home: URLValue, fileID: StaticString = #fileID, line: UInt = #line) {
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
  expectTrap(result, line: line, saying: #"ConsoleButton label: Words "" are empty or whitespace"#)
}

private let emptyPeakLabelLine = #line + 2
private func writeChartOfAnEmptyPeakLabel() {
  _ = ConsoleChart(
    ariaLabel: "Events", peakLabel: { _ in "" }, axis: ConsoleChart.Axis(start: "Mon", end: "Sun"),
    bars: [ConsoleChart.Bar(title: "Mon: 1", value: 1)])
}

private let emptyColumnLine = #line + 3
private func writeTableOfAnEmptyColumn() {
  let job = ConsoleTableColumn<String>(label: "Job") { $0 }
  let empty = ConsoleTableColumn<String>(label: "") { $0 }
  _ = ConsoleTable(column: job, otherColumns: [empty], rows: [])
}

@Test func aChartsEmptyPeakLabelTrapsOnTheChartsLine() async {
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    writeChartOfAnEmptyPeakLabel()
  }
  expectTrap(
    result, line: emptyPeakLabelLine,
    saying: #"ConsoleChart peakLabel: Words "" are empty or whitespace"#)
}

@Test func aTableColumnOfNoLabelTrapsOnItsLine() async {
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    writeTableOfAnEmptyColumn()
  }
  expectTrap(
    result, line: emptyColumnLine,
    saying: #"ConsoleTableColumn label: Words "" are empty or whitespace"#)
}

@Test func aContentOfNoTitleTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleContent(title: "")
  }
  expectTrap(result, line: line, saying: #"ConsoleContent title: Words "" are empty or whitespace"#)
}

@Test func aSidebarOfNoWordmarkTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleSidebar(
      wordmark: "", home: "/",
      section: ConsoleSidebar.Section(item: ConsoleSidebar.Item(href: "/jobs", label: "Jobs")),
      ariaLabel: "Console", skipLabel: "Skip", openAriaLabel: "Menu", closeAriaLabel: "Close")
  }
  expectTrap(
    result, line: line, saying: #"ConsoleSidebar wordmark: Words "" are empty or whitespace"#)
}

@Test func aButtonGivenAKitClassTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleButton(label: "Save", action: .submit(), class: ["cui-console-btn-icon"])
  }
  expectTrap(
    result, line: line,
    saying:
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
    saying:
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
    saying:
      "ConsoleButton.ScriptData name \"color\": data-color is the button's own, set by destructive:;"
  )
}

@Test func aButtonsScriptDataOfTheConfirmDialogsTrapsNamingConfirm() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleButton.ScriptData(name: "confirm-action", value: "Delete")
  }
  expectTrap(
    result, line: line,
    saying:
      "ConsoleButton.ScriptData name \"confirm-action\": data-confirm-action is the button's own, set by confirm:;"
  )
}

extension ConsoleTableBody {
  fileprivate func table(of rows: [String]) -> ConsoleTable<String> {
    ConsoleTable(column: ConsoleTableColumn(label: "Job") { $0 }, rows: rows, body: self)
  }
}

@Test func aTablesBodyOutOfBandWithNoIDTrapsOnItsLine() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleTableBody(hx: Hx(swapOOB: .replace)).table(of: ["backup"])
  }
  expectTrap(result, line: line, saying: "Tbody's hx gives swapOOB: .replace with no id")
}

@Test func aDialogOfAnEmptyTitleTrapsNamingTheScriptsSpelling() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleDialog(id: "d", title: "", action: ConsoleButton(label: "OK", action: .submit()))
  }
  expectTrap(
    result, line: line,
    saying:
      "ConsoleDialog title is empty: a dialog whose title the page's script writes is ConsoleDialog(scriptTitledID:)"
  )
}

@Test func aDialogOfABlankTitleTrapsNamingItsParameter() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleDialog(id: "d", title: " ", action: ConsoleButton(label: "OK", action: .submit()))
  }
  expectTrap(result, line: line, saying: #"ConsoleDialog title: Words " " are empty or whitespace"#)
}

@Test func aConfirmOfEmptyWordsTrapsNamingItsParameter() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleConfirm(action: "Delete", detail: " ")
  }
  expectTrap(
    result, line: line, saying: #"ConsoleConfirm detail: Words " " are empty or whitespace"#)
}

@Test func aButtonsScriptDataOfItsSizeTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleButton.ScriptData(name: "size", value: "x")
  }
  expectTrap(
    result, line: line,
    saying: "ConsoleButton.ScriptData name \"size\": data-size is the button's own, set by size:;")
}

@Test func aBackOfNoHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleContent.Back(href: "", label: "Jobs")
  }
  expectTrap(
    result, line: line, saying: "ConsoleContent.Back href is empty: give the URL it links to")
}

@Test func aDialogIDWithASpaceTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleDialog(
      id: "con firm", title: "Delete?", action: ConsoleButton(label: "OK", action: .submit()))
  }
  expectTrap(result, line: line, saying: "ConsoleDialog id: ID \"con firm\": an id is one token")
}

@Test func aFieldOfAnEmptyIDTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleField(label: "Name", id: "", control: .input())
  }
  expectTrap(result, line: line, saying: "ConsoleField id: ID \"\": an id is one token")
}

@Test func aConsolePageOfNoLangTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsolePage(lang: "", content: ConsoleContent(title: "Jobs"))
  }
  expectTrap(
    result, line: line, saying: "ConsolePage lang: LanguageTag \"\": a language tag is BCP 47's")
}

@Test func aSidebarOfNoHomeTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    writeSidebar(home: "")
  }
  expectTrap(result, line: line, saying: "ConsoleSidebar home is empty")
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
    result, line: line, saying: "ConsoleSidebar items 1 and 2 have one href: give each its own page"
  )
}

@Test func aSidebarItemOfNoHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleSidebar.Item(href: "", label: "Jobs", icon: Lucide.bell())
  }
  expectTrap(result, line: line, saying: "ConsoleSidebar.Item href is empty")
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
  expectTrap(result, line: line, saying: "ConsoleTabs tabs 1 and 3 have one href")
}

@Test func aTabOfNoHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleTabs.Tab(label: "Overview", href: "")
  }
  expectTrap(result, line: line, saying: "ConsoleTabs.Tab href is empty")
}

@Test func aNumberFieldGivenAPatternTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleField(
      label: "Count", id: "n", control: .input(type: .number, pattern: "[0-9]+"))
  }
  expectTrap(
    result, line: line,
    saying: "ConsoleField pattern: a number input ignores pattern (HTML's input element)")
}

@Test func aCustomCommandWithoutDashesTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleButton(label: "Run", action: .command(.custom("run"), for: "job"))
  }
  expectTrap(
    result, line: line,
    saying:
      #"ConsoleButton .custom("run"): a custom command starts with "--" (HTML's button element): write .custom("--run")"#
  )
}

@Test func aFieldOfAnEmptyErrorTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleField(label: "Name", error: "", id: "name", control: .input())
  }
  expectTrap(result, line: line, saying: #"ConsoleField error: Words "" are empty or whitespace"#)
}
