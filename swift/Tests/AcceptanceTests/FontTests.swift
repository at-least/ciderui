import CiderFonts
import Testing

@Test func aFontIsServedAsWOFF2KeptForADay() {
  #expect(Font.contentType == "font/woff2")
  #expect(Font.cacheControl == "public, max-age=86400")
}
