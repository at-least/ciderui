import CiderIcons
import CiderKit
import Testing
import TypedHTML

@testable import CiderConsole

private func content(title: String, wordmark: Words) -> ConsoleContent {
  ConsoleContent(
    sidebar: ConsoleSidebar(
      ariaLabel: "Console", home: "/", wordmark: wordmark, skipLabel: "Skip to Content",
      openAriaLabel: "Menu", closeAriaLabel: "Close",
      section: ConsoleSidebar.Section(
        item: ConsoleSidebar.Item(href: "/jobs", label: "Jobs", icon: Lucide.clock)),
      current: "/jobs"),
    title: title)
}

@Test func aConsolePageWritesTheDocumentAroundItsContent() {
  let page = ConsolePage(
    lang: "en", stylesheet: "/ciderui/console.css",
    head: [Link(href: "/site.css", rel: "stylesheet")],
    content: ConsoleContent(title: "Jobs"))
  #expect(
    page.document.render()
      == #"<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Jobs</title><meta name="viewport" content="width=device-width, initial-scale=1"><link href="/ciderui/console.css" rel="stylesheet"><link href="/site.css" rel="stylesheet"></head><body class="cui-console-page"><div class="cui-console-content"><main id="main" class="cui-console-content-main" tabindex="-1"><header class="cui-console-header"><h1 class="cui-console-h2">Jobs</h1></header></main></div></body></html>"#
  )
  #expect(page.document.check() == [])
}

/// ciderui decision 57: the title names the site after the page, unless the page is the site's own.
@Test func aConsolePagesTitleNamesTheSiteAfterThePage() {
  let jobs = ConsolePage(
    lang: "en", stylesheet: "/c.css", content: content(title: "Jobs", wordmark: "Acme"))
  let home = ConsolePage(
    lang: "en", stylesheet: "/c.css", content: content(title: "Acme", wordmark: "Acme"))
  #expect(jobs.document.render().contains("<title>Jobs - Acme</title>"))
  #expect(home.document.render().contains("<title>Acme</title>"))
}

/// A whole page of a sidebar, a dialog its button opens and a table passes TypedHTML's page check: the skip link and
/// the open button find `#main` and the sidebar, the button its dialog.
@Test func aConsolePageOfEveryKindOfReferencePassesThePageCheck() {
  let page = ConsolePage(
    lang: "en", stylesheet: "/c.css", scheme: .light,
    content: ConsoleContent(
      sidebar: content(title: "Jobs", wordmark: "Acme").sidebar, title: "Jobs",
      children: [
        ConsoleSection(
          title: "All",
          children: [
            ConsoleTable(
              column: ConsoleTableColumn(label: "Job") {
                ConsoleTableCell(href: "/jobs/7", label: $0)
              },
              rows: ["backup"]),
            ConsoleButton(label: "Delete…", action: .command("show-modal", for: "delete")),
          ])
      ]),
    overlays: [
      ConsoleDialog(
        id: "delete", title: "Delete the job?",
        action: ConsoleButton(label: "Delete", action: .submit()))
    ])
  #expect(page.document.render().hasPrefix(#"<!DOCTYPE html><html class="cui-light" lang="en">"#))
  #expect(page.document.check() == [])
}

/// Decision 11: a refusal of the page check about an element a part built names the line that wrote it, here the back
/// link's own value.
@Test func aRefusalInsideAConsolePartNamesTheSitesLine() {
  let line = #line + 1
  let back = ConsoleContent.Back(href: "#nowhere", label: "Jobs")
  let content = ConsoleContent(back: back, title: "Job")
  let page = Document(lang: "en", head: Head(title: "x"), body: Body(children: [content]))
  #expect(
    page.check().map(\.description) == [
      "CiderConsoleTests/PageTests.swift:\(line): body > div > main#main > header > a: href \"#nowhere\" names an id no element has: give the element it means id \"nowhere\", or link elsewhere"
    ])
}
