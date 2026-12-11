import CiderIcons
import CiderKit
import TypedHTML

public struct ConsoleCheckbox: PhrasingPart {
  public let content: [any Phrasing]

  public init(
    label: String, name: FormName, value: String? = nil, checked: Bool = false,
    disabled: Bool = false, required: Bool = false, id: ID? = nil, class: [Class] = [],
    aria: ARIA? = nil, hx: Hx? = nil, fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.check(name, named: "ConsoleCheckbox name")
    site.check(id, named: "ConsoleCheckbox id")
    site.requirePageClasses(`class`, named: "ConsoleCheckbox class")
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
