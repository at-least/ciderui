import CiderIcons
import Testing
import TypedHTML

@testable import CiderConsole

// Decision 9 for the console set: what no type holds traps where the part is written, the trap's line starting with
// the caller's place. In an exit test the body runs in a function the macro writes, so the place is the line in it.

/// The trap's place is `line` of this file and its message holds `words`.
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

/// A sidebar of valid words, but the one a test empties; written on one line, the line the trap names.
private func sidebar(
  ariaLabel: String = "Console", home: URLValue = "/", wordmark: String = "Acme",
  skipLabel: String = "Skip", openAriaLabel: String = "Menu", closeAriaLabel: String = "Close",
  fileID: StaticString = #fileID, line: UInt = #line
) {
  _ = ConsoleSidebar(
    ariaLabel: ariaLabel, home: home, wordmark: wordmark, skipLabel: skipLabel,
    openAriaLabel: openAriaLabel, closeAriaLabel: closeAriaLabel,
    section: ConsoleMenuSection(item: ConsoleMenuItem(href: "/jobs", label: "Jobs")),
    fileID: fileID, line: line)
}

@Test func aBtnOfNoLabelAndNoIDTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleBtn(label: "", action: .button())
  }
  expectTrap(
    result, line: line, "ConsoleBtn label is empty: give the words the button shows, or an id:")
}

@Test func aBtnGivenAKitClassTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleBtn(label: "Save", action: .submit(), class: ["cui-console-btn-icon"])
  }
  expectTrap(
    result, line: line,
    "ConsoleBtn class \"cui-console-btn-icon\": the class is the kit's, written by its parts: give a class of the page's own, or ConsoleTypeStyle's"
  )
}

/// ciderui's TestConsoleBtnRefusesADataVariantOfThePages: a gray button writes no `data-variant`, and still refuses the
/// page's.
@Test func aBtnGivenTheKitsDataAttributeTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleBtn(
      label: "Save", action: .submit(),
      dataset: [
        DataAttribute(name: "job", value: #"7" data-variant="x"#),
        DataAttribute(name: "variant", value: "x"),
      ])
  }
  expectTrap(result, line: line, "ConsoleBtn writes data-variant itself: leave it out of dataset")
}

/// A value holding ` data-variant="` is a value, not the kit's attribute.
@Test func aBtnKeepsAPageValueThatSpellsTheKitsAttribute() {
  let button = ConsoleBtn(
    label: "Save", action: .button(),
    dataset: [DataAttribute(name: "note", value: #"a data-variant="x""#)])
  #expect(
    button.render().contains(#"data-note="a data-variant=&quot;x&quot;""#),
    "got: \(button.render())")
}

@Test func aChartOfNoAriaLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleChart(
      ariaLabel: "", axis: ConsoleChartAxis(start: "a", end: "b"),
      plot: ConsoleChartPlot(
        viewBox: ViewBox(minX: 0, minY: 0, width: 1, height: 1), height: .number(1)), bars: [])
  }
  expectTrap(
    result, line: line, "ConsoleChart ariaLabel is empty: give what the chart shows, in words")
}

@Test func aChartScaleOfNoPeakTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleChartScale(peak: "", half: "12")
  }
  expectTrap(result, line: line, "ConsoleChartScale peak is empty")
}

@Test func aChartAxisOfNoEndTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleChartAxis(start: "Oct 22", end: "")
  }
  expectTrap(result, line: line, "ConsoleChartAxis end is empty")
}

@Test func aBackOfNoLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleContentBack(href: "/jobs", label: "")
  }
  expectTrap(
    result, line: line,
    "ConsoleContentBack label is empty: give the name of the page this one is under")
}

@Test func aDialogIDWithASpaceTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleDialog(
      id: "con firm", title: "Delete?", action: ConsoleBtn(label: "OK", action: .submit()))
  }
  expectTrap(
    result, line: line,
    "ConsoleDialog id \"con firm\": the dialog's id, which its title's and its body's extend")
}

@Test func aDialogGivenItsOwnLabelledbyTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleDialog(
      id: "confirm", title: "Delete?", action: ConsoleBtn(label: "OK", action: .submit()),
      aria: ARIA(labelledby: ["other"]))
  }
  expectTrap(result, line: line, "aria-labelledby is set by both ARIA values joined")
}

@Test func aDisclosureOfNoTitleTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleDisclosure(title: "", children: [])
  }
  expectTrap(result, line: line, "ConsoleDisclosure title is empty")
}

@Test func anEmptyStateOfNoTitleTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleEmpty(size: .small, title: "")
  }
  expectTrap(result, line: line, "ConsoleEmpty title is empty")
}

@Test func aFieldOfNoLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleField(label: "", id: "name", control: .input())
  }
  expectTrap(result, line: line, "ConsoleField label is empty")
}

@Test func aFieldOfNoIDTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleField(label: "Name", id: "", control: .input())
  }
  expectTrap(
    result, line: line, "ConsoleField id \"\": its control's id, which its error line's extends")
}

@Test func aFieldOfAnErrorGivenItsOwnInvalidTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleField(
      label: "Name", error: "Give a name.", id: "name", control: .input(),
      aria: ARIA(invalid: .true))
  }
  expectTrap(result, line: line, "aria-invalid is set by both ARIA values joined")
}

@Test func aPageOfNoStylesheetTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsolePage(lang: "en", stylesheet: "", content: ConsoleContent(title: "Jobs"))
  }
  expectTrap(result, line: line, "ConsolePage stylesheet is empty")
}

@Test func aPageOfNoLangTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsolePage(lang: "", stylesheet: "/console.css", content: ConsoleContent(title: "Jobs"))
  }
  expectTrap(result, line: line, "LanguageTag \"\": a language tag is BCP 47's")
}

@Test func aSidebarOfNoAriaLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    sidebar(ariaLabel: "")
  }
  expectTrap(result, line: line, "ConsoleSidebar ariaLabel is empty")
}

@Test func aSidebarOfNoHomeTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    sidebar(home: "")
  }
  expectTrap(result, line: line, "ConsoleSidebar home is empty")
}

@Test func aSidebarOfNoWordmarkTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    sidebar(wordmark: "")
  }
  expectTrap(result, line: line, "ConsoleSidebar wordmark is empty")
}

@Test func aSidebarOfNoSkipLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    sidebar(skipLabel: "")
  }
  expectTrap(result, line: line, "ConsoleSidebar skipLabel is empty")
}

@Test func aSidebarOfNoOpenAriaLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    sidebar(openAriaLabel: "")
  }
  expectTrap(result, line: line, "ConsoleSidebar openAriaLabel is empty")
}

@Test func aSidebarOfNoCloseAriaLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    sidebar(closeAriaLabel: "")
  }
  expectTrap(result, line: line, "ConsoleSidebar closeAriaLabel is empty")
}

@Test func aSidebarOfTwoItemsOfOneHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleSidebar(
      ariaLabel: "Console", home: "/", wordmark: "Acme", skipLabel: "Skip", openAriaLabel: "Menu",
      closeAriaLabel: "Close",
      section: ConsoleMenuSection(item: ConsoleMenuItem(href: "/jobs", label: "Jobs")),
      otherSections: [ConsoleMenuSection(item: ConsoleMenuItem(href: "/jobs", label: "All Jobs"))])
  }
  expectTrap(
    result, line: line, "ConsoleSidebar items 1 and 2 have one href: give each its own page")
}

@Test func aMenuItemOfNoHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleMenuItem(href: "", label: "Jobs", icon: Lucide.bell)
  }
  expectTrap(result, line: line, "ConsoleMenuItem href is empty")
}

@Test func aMenuItemOfNoLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleMenuItem(href: "/jobs", label: "")
  }
  expectTrap(result, line: line, "ConsoleMenuItem label is empty")
}

@Test func tabsOfNoAriaLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleTabs(ariaLabel: "", tab: ConsoleTab(label: "Overview", href: "/"))
  }
  expectTrap(result, line: line, "ConsoleTabs ariaLabel is empty")
}

@Test func tabsOfTwoTabsOfOneHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleTabs(
      ariaLabel: "Project", tab: ConsoleTab(label: "Overview", href: "/"),
      otherTabs: [
        ConsoleTab(label: "Issues", href: "/issues"), ConsoleTab(label: "Home", href: "/"),
      ])
  }
  expectTrap(result, line: line, "ConsoleTabs tabs 1 and 3 have one href")
}

@Test func aTabOfNoLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleTab(label: "", href: "/")
  }
  expectTrap(result, line: line, "ConsoleTab label is empty")
}

@Test func aTabOfNoHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleTab(label: "Overview", href: "")
  }
  expectTrap(result, line: line, "ConsoleTab href is empty")
}

@Test func aTableColumnOfNoLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleTableColumn(label: "")
  }
  expectTrap(result, line: line, "ConsoleTableColumn label is empty")
}

@Test func aTableRowOfAnotherNumberOfCellsTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleTable(
      column: ConsoleTableColumn(label: "Job"), otherColumns: [ConsoleTableColumn(label: "Runs")],
      rows: [
        ConsoleTableRow(cells: [Text("backup"), Text("142")]),
        ConsoleTableRow(cells: [Text("mailer")]),
      ])
  }
  expectTrap(
    result, line: line,
    "ConsoleTableRow has 1 cells for 2 columns: give a cell for each column, nil for one that says nothing"
  )
}

@Test func aRowWrittenAloneOfAnotherNumberOfCellsTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = jobsTable().row(ConsoleTableRow(cells: [Text("mailer")]))
  }
  expectTrap(result, line: line, "ConsoleTableRow has 1 cells for 4 columns")
}

@Test func aChartBarGivenAKitClassTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleChartBar(
      title: "Oct 22: 8", x: 0, y: 0, width: 1, height: 1, class: ["cui-console-chart-mark"])
  }
  expectTrap(
    result, line: line, "ConsoleChartBar class \"cui-console-chart-mark\": the class is the kit's")
}

@Test func aBackOfNoHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleContentBack(href: "", label: "Jobs")
  }
  expectTrap(
    result, line: line,
    "ConsoleContentBack href is empty: give the URL of the page this one is under")
}

@Test func aChartAxisOfNoStartTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleChartAxis(start: "", end: "Oct 28")
  }
  expectTrap(result, line: line, "ConsoleChartAxis start is empty")
}

@Test func aChartScaleOfNoHalfTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleChartScale(peak: "24", half: "")
  }
  expectTrap(result, line: line, "ConsoleChartScale half is empty")
}

@Test func aDialogOfABodyGivenItsOwnDescribedbyTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleDialog(
      id: "confirm", title: "Delete?", children: [Text("It goes.")],
      action: ConsoleBtn(label: "OK", action: .submit()), aria: ARIA(describedby: ["other"]))
  }
  expectTrap(result, line: line, "aria-describedby is set by both ARIA values joined")
}

@Test func aFieldOfAnErrorGivenItsOwnDescribedbyTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleField(
      label: "Name", error: "Give a name.", id: "name", control: .input(),
      aria: ARIA(describedby: ["hint"]))
  }
  expectTrap(result, line: line, "aria-describedby is set by both ARIA values joined")
}

/// ciderui's TestMessageRefusesADataStateOfThePages, on a message that is no error and writes none.
@Test func aMessageGivenTheKitsDataStateTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleMessage(content: .line([]), dataset: [DataAttribute(name: "state", value: "error")])
  }
  expectTrap(result, line: line, "ConsoleMessage writes data-state itself: leave it out of dataset")
}
