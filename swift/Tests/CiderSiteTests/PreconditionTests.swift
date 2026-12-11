import Testing
import TypedHTML

@testable import CiderSite

// An exit test's trap names its `#expect` line: the macro moves the body into a function of its own.

private func expectTrap(
  _ result: ExitTest.Result?, line: Int, _ words: String,
  sourceLocation: SourceLocation = #_sourceLocation
) {
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(
    stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)",
    sourceLocation: sourceLocation)
  #expect(stderr.contains(words), "stderr: \(stderr)", sourceLocation: sourceLocation)
}

@Test func aPillOfEmptyWordsTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = PillButton(label: "", action: .button())
  }
  expectTrap(result, line: line, #"Words "" are empty or whitespace"#)
}

@Test func aPageOfNoTitleTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Page(lang: "en", title: " ", main: [])
  }
  expectTrap(result, line: line, #"Words " " are empty or whitespace"#)
}

@Test func aTextFieldOfAnEmptyIDTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = TextField(id: "", type: .email, label: "Email")
  }
  expectTrap(result, line: line, #"FormName "": a form control's name is not empty"#)
}

@Test func aTextFieldIDWithASpaceTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = TextField(id: "e mail", type: .email, label: "Email", help: "Once a month.")
  }
  expectTrap(result, line: line, "ID \"e mail\": an id is one token")
}

@Test func aTextFieldOfEmptyHelpTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = TextField(id: "email", type: .email, label: "Email", help: "")
  }
  expectTrap(result, line: line, #"Words "" are empty or whitespace"#)
}

@Test func aTextFieldOfAnEmptyPrefixTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = TextField(id: "amount", label: "Amount", prefix: " ")
  }
  expectTrap(result, line: line, #"Words " " are empty or whitespace"#)
}

@Test func aPagesMainClassOfTheKitsTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Page(lang: "en", title: "Store", main: [], mainClass: ["cui-btn"])
  }
  expectTrap(result, line: line, #"Page main class "cui-btn": the class is the kit's"#)
}

@Test func aGlobalNavOfNoHomeTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = GlobalNav(
      wordmark: "Cider", home: "", link: GlobalNav.Link(label: "Store", action: .link("/store")),
      ariaLabel: "Global", skipLabel: "Skip", openAriaLabel: "Menu", closeAriaLabel: "Close")
  }
  expectTrap(result, line: line, "GlobalNav home is empty: give the URL it links to")
}

@Test func aGlobalNavLinkOfNoURLTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = GlobalNav.Link(label: "Sign Out", action: .post(""))
  }
  expectTrap(result, line: line, "GlobalNav.Link action's URL is empty: give the URL it links to")
}

@Test func anOptionGroupNameWithASpaceTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = OptionGroup(
      name: "stor age", value: nil, options: [OptionGroup.Option(value: "256", title: "256GB")])
  }
  expectTrap(result, line: line, "ID \"stor age\": an id is one token")
}

@Test func aPageOfNoLangTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Page(lang: "", title: "x", main: [])
  }
  expectTrap(result, line: line, #"LanguageTag "": a language tag is BCP 47's"#)
}

@Test func aPartGivenAKitClassTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = PillButton(label: "Buy", action: .button(), class: ["cui-btn-full-width"])
  }
  expectTrap(
    result, line: line,
    #"PillButton class "cui-btn-full-width": the class is the kit's, written by its parts"#)
}

@Test func aPillsClassOfTwoNamesTrapsUnrendered() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = PillButton(label: "Buy", action: .button(), class: ["a b"])
  }
  expectTrap(result, line: line, #"Class "a b": a Class is one class name"#)
}

@Test func aDescriptionListsClassOfTwoNamesTrapsUnrendered() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = DescriptionList(items: [], class: ["a b"])
  }
  expectTrap(result, line: line, #"Class "a b": a Class is one class name"#)
}

@Test func aTextLinksClassOfTwoNamesTrapsUnrendered() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = TextLink(href: "/x", class: ["a b"], children: ["x"])
  }
  expectTrap(result, line: line, #"Class "a b": a Class is one class name"#)
}

@Test func aMessagesClassOfTwoNamesTrapsUnrendered() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Message(content: .line([]), class: ["a b"])
  }
  expectTrap(result, line: line, #"Class "a b": a Class is one class name"#)
}

@Test func aPillsScriptDataOfThePillsOwnNameTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = PillButton.ScriptData(name: "variant", value: "x")
  }
  expectTrap(
    result, line: line,
    "PillButton.ScriptData name \"variant\": data-variant is the pill's own, set by variant:; give the page's script a name of its own"
  )
}

@Test func aPillsScriptDataOfItsSizeTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = PillButton.ScriptData(name: "size", value: "x")
  }
  expectTrap(
    result, line: line,
    "PillButton.ScriptData name \"size\": data-size is the pill's own, set by size:;")
}
