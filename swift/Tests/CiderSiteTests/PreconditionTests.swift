import Testing
import TypedHTML

@testable import CiderSite

// Decision 9: what no type holds traps where the part is written, the trap's line starting with the caller's place.
// In an exit test the body runs in a function the macro writes, so the place is the `#expect`'s line. Empty Words are
// TypedHTML's rule, checked by the element a part builds with the part's line (decision 18), so one test holds it here;
// each URL a part checks has its own.

/// The trap's place is `line` of this file and its message holds `words`.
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
    _ = Page(lang: "en", title: " ", stylesheet: "/site.css", children: [])
  }
  expectTrap(result, line: line, #"Words " " are empty or whitespace"#)
}

/// A field's id is its input's id and name, so TypedHTML's rules for both hold it where the field builds the input.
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
    _ = Page(lang: "", title: "x", stylesheet: "/site.css", children: [])
  }
  expectTrap(result, line: line, #"LanguageTag "": a language tag is BCP 47's"#)
}

@Test func aPageOfNoStylesheetTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Page(lang: "en", title: "x", stylesheet: "", children: [])
  }
  expectTrap(result, line: line, "Page stylesheet is empty: give the URL it links to")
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

// A part builds its elements in its init, so TypedHTML's check of a page's value (a `Class` of two names) traps on the
// part's line where it is written, not when the page renders (decision 9).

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
