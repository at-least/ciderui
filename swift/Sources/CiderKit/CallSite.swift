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

  /// Decision 94: a value the page gave, checked as the element taking it would, before the part builds one, so the trap
  /// names `parameter`, the part and the label a caller writes ("GlobalNav skipLabel"); nil passes.
  package func check(_ words: Words?, named parameter: String) {
    words?.check(named: parameter, fileID: fileID, line: line)
  }

  package func check(_ id: ID?, named parameter: String) {
    id?.check(named: parameter, fileID: fileID, line: line)
  }

  package func check(_ name: FormName?, named parameter: String) {
    name?.check(named: parameter, fileID: fileID, line: line)
  }

  package func check(_ tag: LanguageTag, named parameter: String) {
    tag.check(named: parameter, fileID: fileID, line: line)
  }

  /// Decision 96: a page's script data on a part, refused where its name is one the part writes, whether it writes it
  /// this time or not, as the part's stylesheet would draw it. `setters` maps each such name to the parameter that
  /// writes it, which the refusal names (decision 115).
  package func scriptData(
    name: StaticString, value: String, typeName: String, owner: String, setters: [String: String]
  ) -> DataAttribute {
    let text = name.description
    let setter = setters[text]
    require(
      setter == nil,
      "\(typeName) name \"\(text)\": data-\(text) is \(owner)'s own, set by \(setter ?? ""); give the page's script a name of its own"
    )
    return DataAttribute(name: name, value: value, fileID: fileID, line: line)
  }

  /// Each class checked as TypedHTML's elements would (`check(_:named:)`), then for the kit's own (decision 80).
  package func requirePageClasses(
    _ classes: [Class], named parameter: String, isKits: (Class) -> Bool, vocabulary: String
  ) {
    for name in classes {
      name.check(named: parameter, fileID: fileID, line: line)
      require(
        !isKits(name),
        "\(parameter) \"\(name.name)\": the class is the kit's, written by its parts: give a class of the page's own, or \(vocabulary)'s"
      )
    }
  }
}
