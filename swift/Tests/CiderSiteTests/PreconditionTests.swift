import Testing
import TypedHTML

@testable import CiderSite

// Decision 9: what no type holds traps where the part is written, the trap's line starting with the caller's place.
// In an exit test the body runs in a function the macro writes, so the place is the `#expect`'s line.

/// A global nav of valid words, but the one a test empties; written on one line, the line the trap names.
private func nav(
  wordmark: String = "Cider", home: URLValue = "/", ariaLabel: String = "Global",
  skipLabel: String = "Skip",
  openAriaLabel: String = "Menu", closeAriaLabel: String = "Close", fileID: StaticString = #fileID,
  line: UInt = #line
) {
  _ = GlobalNav(
    wordmark: wordmark, home: home, link: GlobalNavLink(label: "Store", action: .link("/store")),
    ariaLabel: ariaLabel, skipLabel: skipLabel, openAriaLabel: openAriaLabel,
    closeAriaLabel: closeAriaLabel,
    fileID: fileID, line: line)
}

@Test func aBtnOfNoLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Btn(label: "", action: .button())
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("Btn label is empty: give the words the button shows"), "stderr: \(stderr)")
}

@Test func aFieldOfNoNameTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Field(name: "", type: .email, label: "Email")
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(stderr.contains("Field name \"\": the name is its control's id too"), "stderr: \(stderr)")
}

@Test func aFieldNameWithASpaceTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Field(name: "e mail", type: .email, label: "Email")
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("Field name \"e mail\": the name is its control's id too"), "stderr: \(stderr)")
}

@Test func aFieldOfNoLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Field(name: "email", type: .email, label: "")
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("Field label is empty: give the words the field's label shows"),
    "stderr: \(stderr)")
}

@Test func aFooterOfNoCopyrightTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = SiteFooter(copyright: "", href: nil)
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("SiteFooter copyright is empty: give the company's name the legal line shows"),
    "stderr: \(stderr)")
}

@Test func aGlobalNavOfNoWordmarkTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    nav(wordmark: "")
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(stderr.contains("GlobalNav wordmark is empty: give the site's name"), "stderr: \(stderr)")
}

@Test func aGlobalNavOfNoHomeTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    nav(home: "")
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("GlobalNav home is empty: give the URL of the site's home page"),
    "stderr: \(stderr)")
}

@Test func aGlobalNavOfNoAriaLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    nav(ariaLabel: "")
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("GlobalNav ariaLabel is empty: give the nav's accessible name"),
    "stderr: \(stderr)")
}

@Test func aGlobalNavOfNoSkipLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    nav(skipLabel: "")
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("GlobalNav skipLabel is empty: give the skip link's words"), "stderr: \(stderr)"
  )
}

@Test func aGlobalNavOfNoOpenAriaLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    nav(openAriaLabel: "")
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("GlobalNav openAriaLabel is empty: give the menu button's accessible name"),
    "stderr: \(stderr)")
}

@Test func aGlobalNavOfNoCloseAriaLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    nav(closeAriaLabel: "")
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("GlobalNav closeAriaLabel is empty: give the close button's accessible name"),
    "stderr: \(stderr)")
}

@Test func aGlobalNavLinkOfNoLabelTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = GlobalNavLink(label: "", action: .link("/store"))
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("GlobalNavLink label is empty: give the link's words"), "stderr: \(stderr)")
}

@Test func aGlobalNavLinkOfNoURLTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = GlobalNavLink(label: "Sign Out", action: .post(""))
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("GlobalNavLink action's URL is empty: give where the link goes"),
    "stderr: \(stderr)")
}

@Test func anOptionGroupOfNoNameTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = OptionGroup(name: "", value: nil, options: [])
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("OptionGroup name \"\": the name is its control's id too"), "stderr: \(stderr)")
}

@Test func aPageOfNoLangTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Page(lang: "", title: "x", stylesheet: "/site.css", children: [])
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains(#"LanguageTag "": a language tag is BCP 47's"#), "stderr: \(stderr)")
}

@Test func aPageOfNoStylesheetTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Page(lang: "en", title: "x", stylesheet: "", children: [])
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("Page stylesheet is empty: give the URL the site serves ciderui's site.css at"),
    "stderr: \(stderr)")
}

@Test func aPartGivenAKitClassTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Btn(label: "Buy", action: .button(), class: ["cui-btn-full-width"])
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains(
      #"Btn class "cui-btn-full-width": a cui- class is the kit's, written by its parts"#),
    "stderr: \(stderr)")
}

@Test func aFieldGivenItsOwnDescribedbyTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Field(
      name: "email", type: .email, label: "Email", help: "Once a month.",
      aria: ARIA(describedby: ["note"]))
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(
    stderr.contains("aria-describedby is set by both ARIA values joined"), "stderr: \(stderr)")
}

@Test func aFieldGivenItsOwnInvalidTraps() async {
  let line = #line + 1
  let result = await #expect(processExitsWith: .failure, observing: [\.standardErrorContent]) {
    _ = Field(
      name: "email", type: .email, label: "Email", validity: .invalid, aria: ARIA(invalid: .true))
  }
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(stderr.contains("CiderSiteTests/PreconditionTests.swift:\(line): "), "stderr: \(stderr)")
  #expect(stderr.contains("aria-invalid is set by both ARIA values joined"), "stderr: \(stderr)")
}
