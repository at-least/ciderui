import CiderIcons
import CiderKit
import TypedHTML

/// A checkbox and its words: its input's `name` (a `FormName`, as checkboxes of one name are many, decision 10),
/// `value`, state, `id`, `class`, `aria` and `hx` are the page's; its
/// type and its drawn box are the part's. Its label is data, written empty when empty.
public struct ConsoleCheckbox: PhrasingPart {
  public let content: [any Phrasing]

  public init(
    label: String, name: FormName, value: String? = nil, checked: Bool = false,
    disabled: Bool = false, required: Bool = false, id: ID? = nil, class: [Class] = [],
    aria: ARIA? = nil, hx: Hx? = nil, fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requirePageClasses(`class`, "ConsoleCheckbox")
    content = [
      Label(
        class: [Kit.checkbox],
        children: [
          Input(
            checked: checked, disabled: disabled, name: name, required: required, type: .checkbox,
            value: value, id: id, class: [Kit.checkboxInput] + `class`, aria: aria, hx: hx,
            fileID: fileID, line: line),
          Span(
            class: [Kit.checkboxBox], aria: ARIA(hidden: true, fileID: fileID, line: line),
            children: [
              Lucide.check(fileID: fileID, line: line), Lucide.minus(fileID: fileID, line: line),
            ], fileID: fileID, line: line),
          label,
        ], fileID: fileID, line: line)
    ]
  }
}
