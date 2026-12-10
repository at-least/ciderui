import Testing
import TypedHTML

@testable import CiderSite

@Test func aPageWritesTheDocumentAroundItsParts() {
  let page = Page(
    lang: "zh-Hant", title: "Store", stylesheet: "/ciderui/site.css",
    head: [Link(href: "/site.css", rel: "stylesheet")],
    children: [Main(id: "main", tabindex: -1, children: [Ribbon(children: [Text("Hi")])])])
  #expect(
    page.document.render()
      == #"<!DOCTYPE html><html lang="zh-Hant"><head><meta charset="utf-8"><title>Store</title><meta name="viewport" content="width=device-width, initial-scale=1"><link href="/ciderui/site.css" rel="stylesheet"><link href="/site.css" rel="stylesheet"></head><body><main id="main" tabindex="-1"><div class="cui-ribbon"><div class="cui-ribbon-content"><p>Hi</p></div></div></main></body></html>"#
  )
  #expect(page.document.check() == [])
}

/// Decision 11: a refusal of the page check about an element a part built names the line that wrote the part.
@Test func aRefusalInsideAPartNamesTheSitesLine() {
  let line = #line + 1
  let footer = SiteFooter(copyright: "Example Inc.", href: "#nowhere")
  let page = Document(lang: "en", head: Head(title: "x"), body: Body(children: [footer]))
  #expect(
    page.check().map(\.description) == [
      "CiderSiteTests/PageTests.swift:\(line): body > footer > div > div > p > a: href \"#nowhere\" names an id no element has: give the element it means id \"nowhere\", or link elsewhere"
    ])
}
