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

  /// Traps when `words` is empty: words only code writes (a label, an accessible name), which data never reaches
  /// (decision 9). `what` names the parameter (`Btn label`), `fix` the words it wants.
  package func requireWords(_ words: String, _ what: String, _ fix: String) {
    require(!words.isEmpty, "\(what) is empty: give \(fix)")
  }

  /// Traps when `url` is empty: a link the kit draws needs somewhere to go.
  package func requireURL(_ url: URLValue, _ what: String, _ fix: String) {
    require(url != "", "\(what) is empty: give \(fix)")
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

  /// Traps on a page's `data-*` the part writes itself, whether or not it writes it this time (a gray button writes no
  /// `data-variant`, and a page's would draw it otherwise). TypedHTML does not show a `DataAttribute`'s name, so it is
  /// read from the dataset's markup, where a value's `"` is escaped and ` data-<name>="` stands only as an attribute.
  package func requirePageData(_ dataset: [DataAttribute], _ part: String, kits names: [String]) {
    guard !dataset.isEmpty else { return }
    let written = Span(dataset: dataset).render()
    for name in names {
      require(
        !written.contains(" data-\(name)=\""),
        "\(part) writes data-\(name) itself: leave it out of dataset")
    }
  }

  /// Traps when `name` is no id: empty or holding ASCII whitespace. A part makes its ids from the page's name
  /// (decision 10), so the name is held to an id's rule where the page gives it. `what` names the parameter
  /// (`Field name`), `ids` the ids the part makes of it.
  package func requireIDName(_ name: String, _ what: String, _ ids: String) {
    require(
      !name.isEmpty && !name.utf8.contains(where: isASCIIWhitespace),
      "\(what) \"\(name)\": \(ids), so one token without whitespace, such as \"email\""
    )
  }
}

private func isASCIIWhitespace(_ byte: UInt8) -> Bool {
  byte == 0x20 || byte == 0x09 || byte == 0x0A || byte == 0x0C || byte == 0x0D
}
