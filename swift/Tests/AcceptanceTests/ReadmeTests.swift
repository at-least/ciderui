import Testing

@Test func readmesExampleWritesWhatItSays() {
  #expect(
    html.contains(
      #"id="email" class="cui-field-input" aria-describedby="email-error" aria-invalid="true">"#))
  #expect(html.contains(#"<p id="email-error" class="cui-field-error">"#))
  #expect(page.document.check() == [])
}
