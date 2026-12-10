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
