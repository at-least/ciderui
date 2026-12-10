import TypedHTML

// The kit's own support, shared by its sets: `package`, so CiderSite and CiderConsole read it and a site cannot.

/// Where a part was written: the caller's `#fileID` and `#line`, which every part's init takes last (decision 9). A
/// part traps naming it, and passes it to each element it builds, so the page check names the site's line, not the
/// kit's (decision 11).
package struct CallSite: Sendable {
  package let fileID: StaticString
  package let line: UInt

  package init(fileID: StaticString, line: UInt) {
    self.fileID = fileID
    self.line = line
  }

  /// Traps with `message` after the caller's place when `condition` is false: the caller's value is the bug.
  package func require(_ condition: Bool, _ message: @autoclosure () -> String) {
    precondition(condition, message(), file: fileID, line: line)
  }

  /// The text of `words`, trapping when they are empty (decision 18): the one rule every `Words` parameter is held to.
  /// `parameter` names it as the caller wrote it (`PillButton label`).
  package func text(of words: Words, _ parameter: String) -> String {
    require(
      !words.text.isEmpty,
      "\(parameter) is empty: Words are never empty; write the words, or leave the part out where there are none"
    )
    return words.text
  }

  /// Traps when `url` is empty: a link the kit draws needs somewhere to go.
  package func requireURL(_ url: URLValue, _ parameter: String) {
    require(url != "", "\(parameter) is empty: give the URL it links to")
  }

  /// Traps on a class of the kit's among the page's (ciderui's rule, which thtml's analyzer holds in Go): a part writes
  /// its own classes, so a page's would be a second way, or one no stylesheet defines. `isKits` is the set's own test
  /// (its Kit.swift), which passes the vocabulary a page puts on its own elements, named in `vocabulary`.
  package func requirePageClasses(
    _ classes: [Class], _ part: String, isKits: (Class) -> Bool, vocabulary: String
  ) {
    for name in classes {
      require(
        !isKits(name),
        "\(part) class \"\(name.name)\": the class is the kit's, written by its parts: give a class of the page's own, or \(vocabulary)'s"
      )
    }
  }
}
