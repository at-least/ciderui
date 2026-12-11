import TypedHTML

// Decision 107: the refusals no part's init gives `swift run generate` to read (Refusals.generated.swift's), each
// unavailable, so it is ranked below what it stands beside and taken only by the mistake its message names.

// The Go kit's names (go-last), which an agent may remember.

@available(*, unavailable, renamed: "ConsoleButton")
public typealias ConsoleBtn = ConsoleButton

@available(*, unavailable, renamed: "ConsoleDescriptionList")
public typealias ConsoleDl = ConsoleDescriptionList

@available(*, unavailable, renamed: "ConsoleEmptyState")
public typealias ConsoleEmpty = ConsoleEmptyState

@available(*, unavailable, renamed: "ConsoleContent")
public typealias ConsolePageContent = ConsoleContent

@available(*, unavailable, renamed: "ConsoleSidebar.Section")
public typealias ConsoleMenuSection = ConsoleSidebar.Section

@available(*, unavailable, renamed: "ConsoleSidebar.Item")
public typealias ConsoleMenuItem = ConsoleSidebar.Item

@available(*, unavailable, renamed: "ConsoleTabs.Tab")
public typealias ConsoleTab = ConsoleTabs.Tab

@available(*, unavailable, renamed: "ConsoleList.Row")
public typealias ConsoleListRow = ConsoleList.Row

@available(
  *, unavailable,
  message:
    "an Action is .link(\"/path\"), .button(), .submit() or .command(\"show-modal\", for: id)"
)
extension ConsoleButton.Action: ExpressibleByStringLiteral {
  public init(stringLiteral value: String) {
    fatalError("unavailable")
  }
}

extension ConsoleButton.Action {
  @available(
    *, unavailable,
    message:
      "link takes a URLValue, not a String: write .link(URLValue(text)) for a URL made at run time"
  )
  public static func link(_ href: String) -> Self {
    fatalError("unavailable")
  }

  @available(
    *, unavailable,
    message:
      "command's for takes an ID, not a String: pass along the dialog's ID, or write \"\\(text)\" for a String known to be one token"
  )
  public static func command(_ command: String, for target: String, disabled: Bool = false) -> Self
  {
    fatalError("unavailable")
  }
}

extension ConsoleButton.Variant {
  @available(*, unavailable, message: "the gray button is the default: leave variant out")
  public static var gray: Self { .filled }

  @available(
    *, unavailable,
    message:
      "secondary is the site's PillButton: a console button is gray with variant left out, or .filled or .plain"
  )
  public static var secondary: Self { .plain }

  @available(
    *, unavailable, message: "a destructive button is destructive: true, beside its variant"
  )
  public static var destructive: Self { .filled }
}

extension ConsoleButton.Size {
  @available(*, unavailable, message: "the medium button is the default: leave size out")
  public static var medium: Self { .small }
}

@available(*, unavailable, message: "a ConsoleColor is .info, .success, .warning or .error")
extension ConsoleColor: ExpressibleByStringLiteral {
  public init(stringLiteral value: String) {
    fatalError("unavailable")
  }
}

extension ConsoleColor {
  @available(
    *, unavailable,
    message:
      "neutral is no color: leave color out where a part takes none (ConsoleBadge); a banner and a status take one of .info, .success, .warning or .error"
  )
  public static var neutral: Self { .info }
}

extension ConsoleEmptyState.Size {
  @available(*, unavailable, message: "an empty state is .small or .large: none is between")
  public static var medium: Self { .small }
}

extension ConsoleField.InputKind {
  @available(*, unavailable, message: "a text input is the default: leave type out")
  public static var text: Self { .email }
}

extension ConsoleScheme {
  @available(
    *, unavailable,
    message:
      "the console follows the system's appearance with scheme left out; .light holds it light, and no scheme holds it dark"
  )
  public static var dark: Self { .light }
}

extension ConsolePage {
  @available(*, unavailable, message: "a ConsolePage's markup is page.document.render()")
  public func render() -> String {
    fatalError("unavailable")
  }

  @available(*, unavailable, message: "a ConsolePage is checked as page.document.check()")
  public func check() -> [Refusal] {
    fatalError("unavailable")
  }
}

extension ConsoleMessage.Content {
  @available(
    *, unavailable,
    message: "a line takes phrasing content: flow content is .blocks([...]), written in a <div>"
  )
  public static func line(_ children: [any Flow]) -> Self {
    fatalError("unavailable")
  }
}
