import TypedHTML

package struct CallSite: Sendable {
  package let fileID: StaticString
  package let line: UInt

  package init(fileID: StaticString, line: UInt) {
    self.fileID = fileID
    self.line = line
  }

  package func require(_ condition: Bool, _ message: @autoclosure () -> String) {
    precondition(condition, message(), file: fileID, line: line)
  }

  package func requireURL(_ url: URLValue, named parameter: String) {
    require(url != "", "\(parameter) is empty: give the URL it links to")
  }

  /// Decision 96: a page's script data on a part, refused where its name is one the part writes (`own`), whether it
  /// writes it this time or not, as the part's stylesheet would draw it.
  package func scriptData(
    name: StaticString, value: String, type: String, owner: String, own: [String], setBy: String
  ) -> DataAttribute {
    let text = name.description
    require(
      !own.contains(text),
      "\(type) name \"\(text)\": data-\(text) is \(owner)'s own, set by \(setBy); give the page's script a name of its own"
    )
    return DataAttribute(name: name, value: value, fileID: fileID, line: line)
  }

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
