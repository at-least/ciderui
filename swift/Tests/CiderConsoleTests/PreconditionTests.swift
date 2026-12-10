import CiderIcons
import Testing
import TypedHTML

@testable import CiderConsole

// Decision 9 for the console set: what no type holds traps where the part is written, the trap's line starting with
// the caller's place. In an exit test the body runs in a function the macro writes, so the place is the line in it.
// Empty Words are one rule, `CallSite.text(of:named:)`, the only way a part reads Words (decision 18), so one test holds
// it here; each URL a part checks has its own.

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

/// A sidebar of valid words and URLs but `home`; written on one line, the line the trap names.
private func sidebar(home: URLValue, fileID: StaticString = #fileID, line: UInt = #line) {
  _ = ConsoleSidebar(
    ariaLabel: "Console", home: home, wordmark: "Acme", skipLabel: "Skip", openAriaLabel: "Menu",
    closeAriaLabel: "Close",
    section: ConsoleSidebar.Section(item: ConsoleSidebar.Item(href: "/jobs", label: "Jobs")),
    fileID: fileID, line: line)
}

@Test func aButtonOfEmptyWordsTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleButton(label: "", action: .button())
  }
  expectTrap(result, line: line, "ConsoleButton label is empty: Words are never empty")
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

/// ciderui's TestConsoleBtnRefusesADataVariantOfThePages: a gray button writes no `data-variant`, and still refuses the
/// page's, here where the page's script data is written.
@Test func aButtonsScriptDataOfTheButtonsOwnNameTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleButton.ScriptData(name: "variant", value: "x")
  }
  expectTrap(
    result, line: line,
    "ConsoleButton.ScriptData name \"variant\": data-variant is the button's own, set by variant:, destructive: or size:"
  )
}

@Test func aButtonsScriptDataOfItsColorTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleButton.ScriptData(name: "color", value: "x")
  }
  expectTrap(
    result, line: line, "ConsoleButton.ScriptData name \"color\": data-color is the button's own")
}

@Test func aButtonsScriptDataOfItsSizeTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleButton.ScriptData(name: "size", value: "x")
  }
  expectTrap(
    result, line: line, "ConsoleButton.ScriptData name \"size\": data-size is the button's own")
}

@Test func aBackOfNoHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleContent.Back(href: "", label: "Jobs")
  }
  expectTrap(result, line: line, "ConsoleContent.Back href is empty: give the URL it links to")
}

/// A dialog's id is TypedHTML's `ID`, checked by `ID.extended(by:)` where the dialog derives its title's.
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
      ariaLabel: "Console", home: "/", wordmark: "Acme", skipLabel: "Skip", openAriaLabel: "Menu",
      closeAriaLabel: "Close",
      section: ConsoleSidebar.Section(item: ConsoleSidebar.Item(href: "/jobs", label: "Jobs")),
      otherSections: [
        ConsoleSidebar.Section(item: ConsoleSidebar.Item(href: "/jobs", label: "All Jobs"))
      ])
  }
  expectTrap(
    result, line: line, "ConsoleSidebar items 1 and 2 have one href: give each its own page")
}

@Test func aSidebarItemOfNoHrefTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleSidebar.Item(href: "", label: "Jobs", icon: Lucide.bell)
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

@Test func aChartBarGivenAKitClassTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = ConsoleChart.Bar(
      title: "Oct 22: 8", x: 0, y: 0, width: 1, height: 1, class: ["cui-console-chart-mark"])
  }
  expectTrap(
    result, line: line, "ConsoleChart.Bar class \"cui-console-chart-mark\": the class is the kit's")
}
