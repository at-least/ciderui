import CiderSite
import Testing
import TypedHTML

@Test func aPillOfEmptyWordsTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = PillButton(label: "", action: .button())
  }
  expectTrap(result, line: line, saying: #"PillButton label: Words "" are empty or whitespace"#)
}

@Test func aPageOfNoTitleTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Page(lang: "en", title: " ", main: [])
  }
  expectTrap(result, line: line, saying: #"Page title: Words " " are empty or whitespace"#)
}

@Test func aTextFieldOfAnEmptyIDTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = TextField(id: "", type: .email, label: "Email")
  }
  expectTrap(result, line: line, saying: #"TextField id: ID "": an id is one token"#)
}

@Test func aTextFieldIDWithASpaceTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = TextField(id: "e mail", type: .email, label: "Email", help: "Once a month.")
  }
  expectTrap(result, line: line, saying: "TextField id: ID \"e mail\": an id is one token")
}

@Test func aTextFieldOfEmptyHelpTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = TextField(id: "email", type: .email, label: "Email", help: "")
  }
  expectTrap(result, line: line, saying: #"TextField help: Words "" are empty or whitespace"#)
}

@Test func aTextFieldOfAnEmptyPrefixTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = TextField(id: "amount", label: "Amount", prefix: " ")
  }
  expectTrap(result, line: line, saying: #"TextField prefix: Words " " are empty or whitespace"#)
}

@Test func aPagesMainClassOfTheKitsTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Page(lang: "en", title: "Store", main: [], mainClass: ["cui-btn"])
  }
  expectTrap(result, line: line, saying: #"Page mainClass "cui-btn": the class is the kit's"#)
}

@Test func aGlobalNavOfNoHomeTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = GlobalNav(
      wordmark: "Cider", home: "", link: GlobalNav.Link(label: "Store", action: .link("/store")),
      ariaLabel: "Global", skipLabel: "Skip", openAriaLabel: "Menu", closeAriaLabel: "Close")
  }
  expectTrap(result, line: line, saying: "GlobalNav home is empty: give the URL it links to")
}

@Test func aGlobalNavLinkOfNoURLTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = GlobalNav.Link(label: "Sign Out", action: .post(""))
  }
  expectTrap(
    result, line: line, saying: "GlobalNav.Link action's URL is empty: give the URL it links to")
}

@Test func anOptionGroupNameWithASpaceTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = OptionGroup(
      name: "stor age", value: nil, options: [OptionGroup.Option(value: "256", title: "256GB")])
  }
  expectTrap(result, line: line, saying: "OptionGroup name: ID \"stor age\": an id is one token")
}

@Test func anOptionOfAnEmptyTitleTrapsOnItsLine() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = OptionGroup.Option(value: "256", title: "")
  }
  expectTrap(
    result, line: line, saying: #"OptionGroup.Option title: Words "" are empty or whitespace"#)
}

@Test func anOptionOfAnEmptyDetailTrapsOnItsLine() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = OptionGroup.Option(value: "256", title: "256GB", detail: " ")
  }
  expectTrap(
    result, line: line, saying: #"OptionGroup.Option detail: Words " " are empty or whitespace"#)
}

@Test func aTextFieldOfAnEmptyErrorTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = TextField(id: "invoice", label: "Invoice", validity: .error(""))
  }
  expectTrap(result, line: line, saying: #"TextField validity: Words "" are empty or whitespace"#)
}

@Test func aPageOfNoLangTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Page(lang: "", title: "x", main: [])
  }
  expectTrap(result, line: line, saying: #"Page lang: LanguageTag "": a language tag is BCP 47's"#)
}

@Test func aPartGivenAKitClassTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = PillButton(label: "Buy", action: .button(), class: ["cui-btn-full-width"])
  }
  expectTrap(
    result, line: line,
    saying: #"PillButton class "cui-btn-full-width": the class is the kit's, written by its parts"#)
}

@Test func aPillsClassOfTwoNamesTrapsUnrendered() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = PillButton(label: "Buy", action: .button(), class: ["a b"])
  }
  expectTrap(
    result, line: line, saying: #"PillButton class: Class "a b": a Class is one class name"#)
}

@Test func aDescriptionListsClassOfTwoNamesTrapsUnrendered() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = DescriptionList(items: [], class: ["a b"])
  }
  expectTrap(
    result, line: line, saying: #"DescriptionList class: Class "a b": a Class is one class name"#)
}

@Test func aTextLinksClassOfTwoNamesTrapsUnrendered() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = TextLink(href: "/x", class: ["a b"], children: ["x"])
  }
  expectTrap(result, line: line, saying: #"TextLink class: Class "a b": a Class is one class name"#)
}

@Test func aMessagesClassOfTwoNamesTrapsUnrendered() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Message(content: .line([]), class: ["a b"])
  }
  expectTrap(result, line: line, saying: #"Message class: Class "a b": a Class is one class name"#)
}

@Test func aPillsScriptDataOfThePillsOwnNameTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = PillButton.ScriptData(name: "variant", value: "x")
  }
  expectTrap(
    result, line: line,
    saying:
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
    saying: "PillButton.ScriptData name \"size\": data-size is the pill's own, set by size:;")
}
