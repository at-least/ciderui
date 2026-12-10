import CiderIcons
import CiderKit
import ExampleSupport
import Foundation
import Testing
@_spi(Raw) import TypedHTML

@testable import CiderConsole

/// One of ciderui's console example files and what the Swift parts write for it, given the inputs ciderui's Go test
/// gives its part (go/console/*_test.go, `example.Check`).
struct ConsoleExample: Sendable, CustomTestStringConvertible {
  let part: String
  let id: String
  /// The page's nodes, written one after another.
  let nodes: @Sendable () throws -> [any Flow]

  var path: String {
    "components/console/console-\(part)/examples/\(id).html"
  }

  var testDescription: String {
    "\(part)/\(id)"
  }
}

/// The page's wrapper an example draws its parts in, its classes as the example writes them.
private func div(_ classes: [Class], _ children: [any Flow]) -> Div {
  Div(class: classes, children: children)
}

private func p(_ words: String) -> P {
  P(children: [words])
}

private func button(
  _ label: Words, _ variant: ConsoleButton.Variant? = nil, size: ConsoleButton.Size? = nil,
  destructive: Bool = false, disabled: Bool = false
) -> ConsoleButton {
  ConsoleButton(
    label: label, action: .button(disabled: disabled), variant: variant, size: size,
    destructive: destructive)
}

private func row(_ children: [any Flow]) -> Div {
  div(["flex", "flex-wrap", "items-center", "gap-3"], children)
}

private func textLink(_ href: URLValue, _ words: String) -> ConsoleLink {
  ConsoleLink(href: href, children: [words])
}

private func plot() -> ConsoleChart.Plot {
  ConsoleChart.Plot(
    viewBox: ViewBox(minX: 0, minY: 0, width: 600, height: 140), height: .number(140))
}

private func bar(_ title: String, _ x: Double, _ y: Double, _ height: Double) -> ConsoleChart.Bar {
  ConsoleChart.Bar(title: title, x: x, y: y, width: 80, height: height)
}

private func sidebar(
  current: URLValue, footer: [any Flow], _ section: ConsoleSidebar.Section,
  _ otherSections: [ConsoleSidebar.Section] = []
) -> ConsoleSidebar {
  ConsoleSidebar(
    ariaLabel: "CrashCart", home: "#home", wordmark: "CrashCart", skipLabel: "Skip to Content",
    openAriaLabel: "Menu", closeAriaLabel: "Close", footer: footer, section: section,
    otherSections: otherSections, current: current)
}

private func message(_ words: String, error: Bool = false) -> ConsoleMessage {
  ConsoleMessage(content: .line(words.isEmpty ? [] : [words]), error: error)
}

private func status(_ label: String, _ color: ConsoleColor, detail: String? = nil) -> ConsoleStatus
{
  ConsoleStatus(label: label, detail: detail, color: color)
}

/// The header a part writes, cut from its markup between `before` and `after`, as ciderui's `headerOf` does: the
/// header examples show a header alone.
private func headerOf(_ part: any Flow, _ before: String, _ after: String) throws -> Raw {
  let got = part.render()
  guard got.hasPrefix(before), got.hasSuffix(after) else {
    throw HeaderNotFound(got: got)
  }
  return Raw(
    reason: "markup the part rendered, cut to the header the example shows",
    html: String(got.dropFirst(before.count).dropLast(after.count)))
}

private struct HeaderNotFound: Error {
  let got: String
}

private let contentBefore =
  #"<div class="cui-console-content"><main id="main" class="cui-console-content-main" tabindex="-1">"#
private let contentAfter = "</main></div>"

/// The inside of a prose example, the markdown's HTML a site passes as `Raw`, as ciderui's test reads it.
private func proseInside(_ example: String) throws -> [any Flow] {
  let file = trimmed(try ciderUIFile("components/console/console-prose/examples/\(example).html"))
  let open = #"<div class="cui-console-page max-w-xl"><div class="cui-console-prose">"#
  let inner = String(file.dropFirst(open.count).dropLast("</div></div>".count))
  return [
    div(
      [Kit.page, "max-w-xl"],
      [ConsoleProse(children: [Raw(reason: "markdown's HTML, the example's own", html: inner)])])
  ]
}

/// Every example ciderui's Go tests render, in the order of its go/console test files.
let consoleExamples: [ConsoleExample] = [
  ConsoleExample(part: "badge", id: "badges") {
    [
      P(
        class: ["flex", "flex-wrap", "gap-2"],
        children: [
          ConsoleBadge(label: "Unhandled"), ConsoleBadge(label: "Info", color: .info),
          ConsoleBadge(label: "Resolved", color: .success),
          ConsoleBadge(label: "Warning", color: .warning),
          ConsoleBadge(label: "Fatal", color: .error),
        ])
    ]
  },
  ConsoleExample(part: "banner", id: "banner") {
    [
      ConsoleBanner(
        color: .warning, title: "Symbols are missing",
        body: [
          "Upload a dSYM in ", textLink("#settings", "Settings"),
          " to see function names in this crash.",
        ],
        actions: [ConsoleButton(label: "Upload dSYM", action: .link("#upload"), size: .small)])
    ]
  },
  ConsoleExample(part: "banner", id: "colors") {
    [
      div(
        ["grid", "gap-3"],
        [
          ConsoleBanner(
            color: .info,
            body: [
              "A new version of the SDK is out. Read the ",
              textLink("#release-notes", "release notes"), ".",
            ]),
          ConsoleBanner(
            color: .success,
            body: [
              "The alert channel works. See the ", textLink("#delivery-log", "delivery log"),
              ".",
            ]),
          ConsoleBanner(
            color: .error,
            body: [
              "The upload failed. ", textLink("#retry", "Try again"),
              " or check your connection.",
            ]),
        ])
    ]
  },
  ConsoleExample(part: "btn", id: "variants") {
    [
      row([
        button("Compare"), button("Resolve", .filled), button("See All", .plain),
        button("Delete", destructive: true), button("Delete Project", .filled, destructive: true),
        button("Remove", .plain, destructive: true),
      ])
    ]
  },
  ConsoleExample(part: "btn", id: "sizes") {
    [row([button("Small", size: .small), button("Medium"), button("Large", size: .large)])]
  },
  ConsoleExample(part: "btn", id: "disabled") {
    [
      row([
        button("Compare", disabled: true), button("Resolve", .filled, disabled: true),
        button("See All", .plain, disabled: true),
        button("Delete", destructive: true, disabled: true),
      ])
    ]
  },
  // an icon button is the kit's classes on a button (ciderui decision 55), which only the kit can write, as ciderui's
  // own test writes it: Kit is internal here as there
  ConsoleExample(part: "btn", id: "icon") {
    [
      Button(
        type: .button, class: [Kit.btn, Kit.btnIcon], aria: ARIA(label: "Copy"),
        children: [Lucide.copy()])
    ]
  },
  ConsoleExample(part: "card", id: "list") {
    [
      ConsoleCard(
        title: ["Crashes by App Version"],
        actions: [ConsoleButton(label: "See All", action: .link("#all"), variant: .plain)],
        children: [
          ConsoleTable(
            column: ConsoleTableColumn(label: "Version") { (version: Version) in
              ConsoleTableCell(href: version.href, label: version.name)
            },
            otherColumns: [ConsoleTableColumn(label: "Crashes", figure: true) { $0.crashes }],
            rows: [
              Version(href: "#v1", name: "2025.10.16 (iOS)", crashes: "86"),
              Version(href: "#v2", name: "2026.04.24 (iOS)", crashes: "18"),
            ])
        ])
    ]
  },
  ConsoleExample(part: "chart", id: "chart") {
    [
      div(
        [Kit.page, "max-w-xl"],
        [
          ConsoleChart(
            ariaLabel: "Events: 46, peak 24 in one day",
            scale: ConsoleChart.Scale(peak: "peak 24 · Oct 27", half: "12"),
            axis: ConsoleChart.Axis(start: "Oct 22", end: "Oct 28"), plot: plot(),
            bars: [
              bar("Oct 22: 8", 3, 95, 45), bar("Oct 24: 14", 89, 61, 79),
              bar("Oct 27: 24", 175, 4, 136),
            ])
        ])
    ]
  },
  ConsoleExample(part: "chart", id: "empty") {
    [
      div(
        [Kit.page, "max-w-xl"],
        [
          ConsoleChart(
            ariaLabel: "Events: 0", empty: "No unhandled errors in this window",
            axis: ConsoleChart.Axis(start: "Oct 22", end: "Oct 28"), plot: plot(), bars: [])
        ])
    ]
  },
  ConsoleExample(part: "checkbox", id: "checkbox") {
    [
      div(
        ["grid", "gap-3"],
        [
          ConsoleCheckbox(label: "Mute this issue", name: "mute"),
          ConsoleCheckbox(label: "Notify me when it comes back", name: "notify", checked: true),
          ConsoleCheckbox(label: "Share with every project", name: "share", disabled: true),
        ])
    ]
  },
  ConsoleExample(part: "code", id: "code") {
    [
      div(
        [Kit.page, "grid", "gap-3"],
        [
          P(children: ["Type ", ConsoleCode(children: ["shop"]), " to confirm."]),
          P(children: [
            ConsoleCode(class: ["break-all"], children: ["cc_pub_7f3a9e2b41d0c8e6"])
          ]),
        ])
    ]
  },
  ConsoleExample(part: "content", id: "content") {
    [
      div(
        [Kit.page],
        [
          ConsoleContent(
            sidebar: sidebar(
              current: "#projects", footer: [],
              ConsoleSidebar.Section(
                item: ConsoleSidebar.Item(href: "#projects", label: "All Projects"),
                otherItems: [ConsoleSidebar.Item(href: "#issues", label: "All Issues")])),
            title: "All Projects",
            detail: "Every project you can see, the ones that need you first.")
        ])
    ]
  },
  ConsoleExample(part: "content", id: "rhythm") {
    [
      div(
        [Kit.page],
        [
          ConsoleContent(
            title: "Findings",
            children: [
              ConsoleSection(
                title: "Needs You", children: [p("A section’s first block."), p("Its second.")]),
              ConsoleSection(title: "Closed", children: [p("The next section’s block.")]),
            ])
        ])
    ]
  },
  ConsoleExample(part: "dialog", id: "dialog") {
    [
      ConsoleButton(label: "Ignore…", action: .command("show-modal", for: "ignore")),
      ConsoleDialog(
        id: "ignore", title: "Ignore 3 issues?",
        children: [p("Ignored issues come back when the condition you choose is met.")],
        action: ConsoleButton(label: "Cancel", action: .submit()),
        otherActions: [ConsoleButton(label: "Ignore", action: .submit(), variant: .filled)]),
    ]
  },
  ConsoleExample(part: "disclosure", id: "disclosure") {
    [
      div(
        [Kit.page, "grid", "gap-3"],
        [
          ConsoleDisclosure(
            title: "12 system frames", children: [p("libsystem_kernel.dylib __pthread_kill + 8")]),
          ConsoleDisclosure(title: "Source", children: [p("let total = items.reduce(0, +)")]),
        ])
    ]
  },
  ConsoleExample(part: "dl", id: "dl") {
    [
      ConsoleDescriptionList(items: [
        ConsoleDescriptionList.Item(term: "Release", details: ["2.4.1"]),
        ConsoleDescriptionList.Item(term: "Environment", details: ["production"]),
        ConsoleDescriptionList.Item(term: "Device", details: ["iPhone 16 Pro"]),
        ConsoleDescriptionList.Item(
          term: "Event ID", details: ["9f3c2a1e6b7d4c8fa0e5d1b2c3a49f87"]),
      ])
    ]
  },
  ConsoleExample(part: "empty", id: "small") {
    [
      ConsoleEmptyState(
        size: .small, title: "No Data", detail: "Nothing was reported in this period.")
    ]
  },
  ConsoleExample(part: "empty", id: "large") {
    [
      ConsoleEmptyState(
        size: .large, title: "No Projects", detail: "Create a project to get a DSN for your app.")
    ]
  },
  ConsoleExample(part: "field", id: "fields") {
    [
      div(
        ["grid", "max-w-80", "gap-4"],
        [
          ConsoleField(label: "Project Name", id: "project", control: .input(value: "Shop")),
          ConsoleField(
            label: "Search", id: "search",
            control: .input(placeholder: "is:unresolved level:error")),
          ConsoleField(
            label: "Webhook URL", error: "Enter a URL that starts with https://.", id: "url",
            control: .input(value: "htp:/example")),
          ConsoleField(
            label: "DSN", id: "dsn", control: .input(value: "https://key@crashcart.test/1"),
            disabled: true),
          ConsoleField(
            label: "Note", id: "note",
            control: .textarea(placeholder: "What did you decide?", rows: 3)),
        ])
    ]
  },
  ConsoleExample(part: "field", id: "select") {
    [
      ConsoleField(
        label: "Level", id: "level",
        control: .select(options: [
          Option(text: "Any Level"), Option(text: "Fatal"), Option(text: "Error"),
        ]), name: "level")
    ]
  },
  ConsoleExample(part: "header", id: "page") {
    [
      div(
        [Kit.page, "max-w-4xl"],
        [
          try headerOf(
            ConsoleContent(title: "Issues", detail: "New and regressed issues in this project."),
            contentBefore, contentAfter),
          p("The page’s content."),
        ])
    ]
  },
  ConsoleExample(part: "header", id: "section") {
    [
      div(
        [Kit.page, "max-w-4xl"],
        [
          try headerOf(
            ConsoleSection(
              title: "Alerts", detail: "Who hears about a new issue, and how.", children: []),
            #"<section class="cui-console-section">"#, "</section>"),
          p("The section’s content."),
        ])
    ]
  },
  ConsoleExample(part: "header", id: "back") {
    [
      div(
        [Kit.page, "max-w-4xl"],
        [
          try headerOf(
            ConsoleContent(
              back: ConsoleContent.Back(href: "#needs-you", label: "Needs You"),
              title: "Checkout times out"), contentBefore, contentAfter)
        ])
    ]
  },
  ConsoleExample(part: "link", id: "link") {
    [div([Kit.page], [P(children: [textLink("#all", "See All")])])]
  },
  ConsoleExample(part: "list", id: "list") {
    [
      div(
        ["max-w-md"],
        [
          ConsoleList(rows: [
            ConsoleList.Row(title: "Shop App", detail: "8 open issues · crash-free 99.2%"),
            ConsoleList.Row(title: "Orders API", detail: "2 open issues"),
            ConsoleList.Row(title: "nightly-backup", detail: "Last run 4 hours ago"),
          ])
        ])
    ]
  },
  ConsoleExample(part: "list", id: "content") {
    [
      div(
        ["max-w-md"],
        [
          ConsoleList(rows: [
            ConsoleList.Row(
              title: "nightly-backup", detail: "Last run 4 hours ago",
              children: [P(class: ["mt-2"], children: [button("Pause")])])
          ])
        ])
    ]
  },
  ConsoleExample(part: "message", id: "message") {
    [
      div(
        [Kit.page, "max-w-md"],
        [
          message("Saved."), message("The batch could not be saved. Try again.", error: true),
          message(""),
        ])
    ]
  },
  ConsoleExample(part: "page", id: "type") {
    [
      div(
        [Kit.page],
        ConsoleTypeStyle.allCases.map { rung in
          P(
            class: [rung.class],
            children: [String(rung.class.name.dropFirst("cui-console-".count))])
        })
    ]
  },
  ConsoleExample(part: "prose", id: "prose") { try proseInside("prose") },
  ConsoleExample(part: "prose", id: "code") { try proseInside("code") },
  ConsoleExample(part: "section", id: "section") {
    [
      div(
        [Kit.page, "max-w-4xl"],
        [
          ConsoleSection(
            title: "Alerts", detail: "Who hears about a new issue, and how.",
            children: [p("A section’s first block."), p("Its second.")])
        ])
    ]
  },
  ConsoleExample(part: "sidebar", id: "sidebar") {
    [
      sidebar(
        current: "#issues",
        footer: [
          Form(
            action: "#sign-out", method: .post,
            children: [ConsoleButton(label: "Sign Out", action: .submit(), variant: .plain)])
        ],
        ConsoleSidebar.Section(
          item: ConsoleSidebar.Item(
            href: "#projects", label: "All Projects", icon: Lucide.layoutGrid),
          otherItems: [ConsoleSidebar.Item(href: "#issues", label: "All Issues", icon: Lucide.bug)]),
        [
          ConsoleSidebar.Section(
            title: "Projects", item: ConsoleSidebar.Item(href: "#shop", label: "Shop"),
            otherItems: [ConsoleSidebar.Item(href: "#demo", label: "Demo Shop")]),
          ConsoleSidebar.Section(
            item: ConsoleSidebar.Item(href: "#alerts", label: "Alerts", icon: Lucide.bell)),
        ])
    ]
  },
  ConsoleExample(part: "status", id: "status") {
    [div([Kit.page], [status("No response", .warning)])]
  },
  ConsoleExample(part: "status", id: "detail") {
    [div([Kit.page], [status("No response", .warning, detail: "Timed out · 10 s")])]
  },
  ConsoleExample(part: "status", id: "colors") {
    [
      div(
        [Kit.page, "flex", "flex-col", "gap-3"],
        [
          status("Plenty left", .success), status("Under half", .warning),
          status("Under a quarter", .error), status("Not yet used", .info),
        ])
    ]
  },
  ConsoleExample(part: "table", id: "stack") { [jobsTable()] },
  ConsoleExample(part: "tabs", id: "tabs") {
    [
      ConsoleTabs(
        ariaLabel: "Project", tab: ConsoleTabs.Tab(label: "Overview", href: "#overview"),
        otherTabs: [
          ConsoleTabs.Tab(label: "Issues", href: "#issues"),
          ConsoleTabs.Tab(label: "Releases", href: "#releases"),
        ], current: "#overview")
    ]
  },
]

/// A record of the card example's table: an app version and its crashes.
struct Version {
  let href: URLValue
  let name: String
  let crashes: String
}

/// A record of the table example: a job, its schedule, its runs and when its pause ends, nil when it is not paused.
struct Job {
  let href: URLValue
  let name: String
  let schedule: String
  let runs: String
  let pausedUntil: String?
}

let jobs = [
  Job(
    href: "#backup", name: "nightly-backup", schedule: "every 5 minutes", runs: "142",
    pausedUntil: nil),
  Job(
    href: "#mailer", name: "report-mailer", schedule: "17 3 * * *", runs: "9", pausedUntil: "Nov 2"),
]

/// The table of jobs the table's example draws, its last cell of the first row saying nothing.
func jobsTable() -> ConsoleTable<Job> {
  ConsoleTable(
    column: ConsoleTableColumn(label: "Job") { ConsoleTableCell(href: $0.href, label: $0.name) },
    otherColumns: [
      ConsoleTableColumn(label: "Schedule") { $0.schedule },
      ConsoleTableColumn(label: "Runs", figure: true) { $0.runs },
      ConsoleTableColumn(label: "Paused until") { $0.pausedUntil },
    ],
    rows: jobs)
}
