/// Words a part requires: a label, an accessible name, a wordmark, a chart's scale (decision 18). Never empty, held
/// where the part takes them, trapping on that line. Made from a literal, interpolated or not, as TypedHTML's `ID` is, so
/// a `String` variable does not stand for one: text a part writes whatever it is (a record's title, a cell, a term) is a
/// `String` parameter; a `String` known never to be empty is given as `"\(text)"`. Its text is internal to CiderKit:
/// a part reads it only through `CallSite.text(of:_:)`, which checks it, so no part can take Words unchecked.
public struct Words: ExpressibleByStringInterpolation, Hashable, Sendable {
  let text: String

  public init(stringLiteral text: String) {
    self.text = text
  }

  @available(
    *, unavailable,
    message: "Words are a literal: write \"\\(text)\" for a String known never to be empty"
  )
  public init(_ text: String) {
    self.text = text
  }
}
