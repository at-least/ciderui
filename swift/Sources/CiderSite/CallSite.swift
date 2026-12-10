import TypedHTML

/// Where a part was written: the caller's `#fileID` and `#line`, which every part's init takes last (decision 9). A
/// part traps naming it, and passes it to each element it builds, so the page check names the site's line, not the
/// kit's (decision 11).
struct CallSite: Sendable {
  let fileID: StaticString
  let line: UInt

  /// Traps with `message` after the caller's place when `condition` is false: the caller's value is the bug.
  func require(_ condition: Bool, _ message: @autoclosure () -> String) {
    precondition(condition, message(), file: fileID, line: line)
  }

  /// Traps when `words` is empty: words only code writes (a label, an accessible name), which data never reaches
  /// (decision 9). `what` names the parameter (`Btn label`), `fix` the words it wants.
  func requireWords(_ words: String, _ what: String, _ fix: String) {
    require(!words.isEmpty, "\(what) is empty: give \(fix)")
  }

  /// Traps when `url` is empty: a link the kit draws needs somewhere to go.
  func requireURL(_ url: URLValue, _ what: String, _ fix: String) {
    require(url != "", "\(what) is empty: give \(fix)")
  }

  /// Traps when `name` is no id: empty or holding ASCII whitespace. A part makes its ids from the page's name
  /// (decision 10), so the name is held to an id's rule where the page gives it.
  func requireIDName(_ name: String, _ part: String) {
    require(
      !name.isEmpty && !name.utf8.contains(where: isASCIIWhitespace),
      "\(part) name \"\(name)\": the name is its control's id too, so one token without whitespace, such as \"email\""
    )
  }
}

private func isASCIIWhitespace(_ byte: UInt8) -> Bool {
  byte == 0x20 || byte == 0x09 || byte == 0x0A || byte == 0x0C || byte == 0x0D
}
