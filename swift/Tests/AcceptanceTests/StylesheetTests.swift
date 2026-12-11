import CiderConsole
import CiderSite
import Testing

@Test func theSiteStylesheetIsServedAsCSSKeptForGood() {
  #expect(SiteStylesheet.contentType == "text/css; charset=utf-8")
  #expect(SiteStylesheet.cacheControl == "public, max-age=31536000, immutable")
}

@Test func theConsoleStylesheetIsServedAsCSSKeptForGood() {
  #expect(ConsoleStylesheet.contentType == "text/css; charset=utf-8")
  #expect(ConsoleStylesheet.cacheControl == "public, max-age=31536000, immutable")
}
