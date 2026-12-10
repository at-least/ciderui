import CiderConsole
import CiderIcons
@_spi(Raw) import TypedHTML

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

private func bar(_ title: Words, _ x: Double, _ y: Double, _ height: Double) -> ConsoleChart.Bar {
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

/// ciderui's `headerOf`: the header examples show a header alone.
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

/// The examples that show a piece of what a part writes (the sidebar's menu, its skip link, the content's open
/// button): the `tag` element whose start tag holds `marker`, or what is inside it.
private func piece(of part: any Flow, tag: String, holding marker: String, inside: Bool = false)
  throws -> Raw
{
  let got = part.render()
  let notFound = PieceNotFound(tag: tag, marker: marker, got: got)
  guard let at = got.range(of: marker),
    let start = got.range(
      of: "<\(tag) ", options: .backwards, range: got.startIndex..<at.lowerBound),
    !got[start.upperBound..<at.lowerBound].contains(">"),
    let startTagEnd = got.range(of: ">", range: at.upperBound..<got.endIndex),
    let end = got.range(of: "</\(tag)>", range: startTagEnd.upperBound..<got.endIndex)
  else {
    throw notFound
  }
  // the first end tag closes this element only when none of its kind opens inside it
  let content = got[startTagEnd.upperBound..<end.lowerBound]
  guard !content.contains("<\(tag) "), !content.contains("<\(tag)>") else { throw notFound }
  let html = inside ? content : got[start.lowerBound..<end.upperBound]
  return Raw(
    reason: "markup the part rendered, cut to the piece the example shows", html: String(html))
}

private struct PieceNotFound: Error {
  let tag: String
  let marker: String
  let got: String
}

/// The sidebar the sidebar's examples draw.
private func crashCartSidebar() -> ConsoleSidebar {
  sidebar(
    current: "#issues",
    footer: [
      Form(
        action: "#sign-out", method: .post,
        children: [ConsoleButton(label: "Sign Out", action: .submit(), variant: .plain)])
    ],
    ConsoleSidebar.Section(
      item: ConsoleSidebar.Item(href: "#projects", label: "All Projects", icon: Lucide.layoutGrid),
      otherItems: [ConsoleSidebar.Item(href: "#issues", label: "All Issues", icon: Lucide.bug)]),
    [
      ConsoleSidebar.Section(
        title: "Projects", item: ConsoleSidebar.Item(href: "#shop", label: "Shop"),
        otherItems: [ConsoleSidebar.Item(href: "#demo", label: "Demo Shop")]),
      ConsoleSidebar.Section(
        item: ConsoleSidebar.Item(href: "#alerts", label: "Alerts", icon: Lucide.bell)),
    ])
}

private let contentBefore =
  #"<div class="cui-console-content"><main id="main" class="cui-console-content-main" tabindex="-1">"#
private let contentAfter = "</main></div>"

/// What a markdown renderer writes, a `<pre>`'s lines kept.
private func prose(_ markdown: String) -> [any Flow] {
  [
    div(
      [Kit.page, "max-w-xl"],
      [ConsoleProse(children: [Raw(reason: "a markdown renderer's HTML", html: markdown)])])
  ]
}

private struct ControlRow: Sendable {
  let id: String
  let name: String
  let own: Bool
}

let consoleExamples: [Example] = [
  Example(console: "badge", id: "badges") {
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
  Example(console: "banner", id: "banner") {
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
  Example(console: "banner", id: "colors") {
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
  Example(console: "btn", id: "variants") {
    [
      row([
        button("Compare"), button("Resolve", .filled), button("See All", .plain),
        button("Delete", destructive: true), button("Delete Project", .filled, destructive: true),
        button("Remove", .plain, destructive: true),
      ])
    ]
  },
  Example(console: "btn", id: "sizes") {
    [row([button("Small", size: .small), button("Medium"), button("Large", size: .large)])]
  },
  Example(console: "btn", id: "disabled") {
    [
      row([
        button("Compare", disabled: true), button("Resolve", .filled, disabled: true),
        button("See All", .plain, disabled: true),
        button("Delete", destructive: true, disabled: true),
      ])
    ]
  },
  // an icon button is the kit's classes on a button (decision 55), which only the kit can write, as ciderui's
  // own test writes it: Kit is internal here as there
  Example(console: "btn", id: "icon") {
    [
      Button(
        type: .button, class: [Kit.btn, Kit.btnIcon], aria: ARIA(label: "Copy"),
        children: [Lucide.copy()])
    ]
  },
  Example(console: "btn", id: "alone") {
    [P(children: [button("Compare")])]
  },
  Example(console: "btn", id: "row") {
    [
      div(
        ["flex", "w-[300px]"],
        [
          Input(type: .text, class: ["flex-1"], aria: ARIA(label: "Prompt")),
          button("Generate Again"),
        ])
    ]
  },
  Example(console: "btn", id: "aria-disabled") {
    [
      ConsoleButton(
        label: "See All", action: .link("#all"), aria: ARIA(disabled: true))
    ]
  },
  Example(console: "btn", id: "icon-sizes") {
    [
      div(
        ["flex", "gap-3"],
        [
          Button(
            type: .button, class: [Kit.btn, Kit.btnIcon], aria: ARIA(label: "Copy"),
            dataset: [DataAttribute(name: "size", value: "sm")], children: [Lucide.copy()]),
          Button(
            type: .button, class: [Kit.btn, Kit.btnIcon], aria: ARIA(label: "Copy"),
            dataset: [DataAttribute(name: "size", value: "lg")], children: [Lucide.copy()]),
        ])
    ]
  },
  Example(console: "card", id: "list") {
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
  Example(console: "chart", id: "chart") {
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
  Example(console: "chart", id: "card") {
    [
      div(
        [Kit.page, "max-w-xl"],
        [
          ConsoleCard(children: [
            ConsoleChart(
              ariaLabel: "Events: 46, peak 24 in one day",
              scale: ConsoleChart.Scale(peak: "peak 24 · Oct 27", half: "12"),
              axis: ConsoleChart.Axis(start: "Oct 22", end: "Oct 28"), plot: plot(),
              bars: [
                bar("Oct 22: 8", 3, 95, 45), bar("Oct 24: 14", 89, 61, 79),
                bar("Oct 27: 24", 175, 4, 136),
              ])
          ])
        ])
    ]
  },
  Example(console: "chart", id: "empty") {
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
  Example(console: "checkbox", id: "checkbox") {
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
  Example(console: "code", id: "code") {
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
  Example(console: "content", id: "content") {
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
  Example(console: "content", id: "rhythm") {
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
  Example(console: "dialog", id: "dialog") {
    [
      ConsoleButton(label: "Ignore…", action: .command("show-modal", for: "ignore")),
      ConsoleDialog(
        id: "ignore", title: "Ignore 3 issues?",
        children: [p("Ignored issues come back when the condition you choose is met.")],
        action: ConsoleButton(label: "Cancel", action: .submit()),
        otherActions: [ConsoleButton(label: "Ignore", action: .submit(), variant: .filled)]),
    ]
  },
  Example(console: "disclosure", id: "disclosure") {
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
  Example(console: "dl", id: "dl") {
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
  Example(console: "empty", id: "small") {
    [
      ConsoleEmptyState(
        size: .small, title: "No Data", detail: "Nothing was reported in this period.")
    ]
  },
  Example(console: "empty", id: "large") {
    [
      ConsoleEmptyState(
        size: .large, title: "No Projects", detail: "Create a project to get a DSN for your app.")
    ]
  },
  Example(console: "field", id: "fields") {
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
  Example(console: "field", id: "select") {
    [
      ConsoleField(
        label: "Level", id: "level",
        control: .select(options: [
          Option(text: "Any Level"), Option(text: "Fatal"), Option(text: "Error"),
        ]), name: "level")
    ]
  },
  Example(console: "header", id: "page") {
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
  Example(console: "header", id: "section") {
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
  Example(console: "header", id: "back") {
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
  Example(console: "link", id: "link") {
    [div([Kit.page], [P(children: [textLink("#all", "See All")])])]
  },
  Example(console: "list", id: "list") {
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
  Example(console: "list", id: "content") {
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
  Example(console: "menu", id: "menu") {
    [
      div(
        [Kit.menu],
        [
          try piece(
            of: crashCartSidebar(), tag: "div", holding: "cui-console-sidebar-body", inside: true)
        ]
      )
    ]
  },
  Example(console: "menu", id: "long") {
    [
      div(
        ["w-48"],
        [
          div(
            [Kit.menu],
            [
              try piece(
                of: ConsoleSidebar(
                  ariaLabel: "CrashCart", home: "#home", wordmark: "CrashCart",
                  skipLabel: "Skip to Content", openAriaLabel: "Menu", closeAriaLabel: "Close",
                  section: ConsoleSidebar.Section(
                    item: ConsoleSidebar.Item(
                      href: "#a", label: "App Store Product Page Optimization"))),
                tag: "div", holding: "cui-console-sidebar-body", inside: true)
            ])
        ])
    ]
  },
  Example(console: "message", id: "message") {
    [
      div(
        [Kit.page, "max-w-md"],
        [
          message("Saved."), message("The batch could not be saved. Try again.", error: true),
          message(""),
        ])
    ]
  },
  Example(console: "page", id: "page") {
    [
      div(
        [Kit.page, "grid", "gap-2", "p-6"],
        [
          H2(class: [ConsoleTypeStyle.h4Emph.class], children: ["Acquisition"]),
          p("First-time downloads fell 44% over the last 90 days."),
        ])
    ]
  },
  // a type rung is a utility: a variant composes with one, and a plain utility wins over one (type.css)
  Example(console: "page", id: "composes") {
    [
      div(
        [Kit.page],
        [
          P(
            id: "variant", class: [ConsoleTypeStyle.body.class, "md:cui-console-h1"],
            children: ["v"]),
          P(id: "plain", class: [ConsoleTypeStyle.h1.class, "text-[20px]"], children: ["p"]),
        ])
    ]
  },
  Example(console: "page", id: "type") {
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
  Example(console: "prose", id: "long") {
    [
      div(
        [Kit.page, "w-[200px]"],
        [
          ConsoleProse(children: [
            Raw(
              reason: "a markdown renderer's HTML",
              html:
                "<ul><li>claude: at com.example.store.backup.BackupScheduler$RetryingUploader.uploadSnapshotToColdStorage(BackupScheduler.kt:412)</li></ul>"
            )
          ])
        ])
    ]
  },
  Example(console: "prose", id: "card") {
    [
      div(
        [Kit.page],
        [
          ConsoleCard(children: [
            ConsoleProse(children: [
              Raw(reason: "a markdown renderer's HTML", html: "<pre><code>x</code></pre>")
            ])
          ])
        ])
    ]
  },
  Example(console: "prose", id: "part") {
    [div([Kit.page], [ConsoleProse(children: [P(children: [textLink("#", "Open")])])])]
  },
  Example(console: "prose", id: "prose") {
    prose(
      """
      <p>Deploy 41 of <b>shop</b> 2.4.0 (commit 9f3c2a1) at 2026-11-16 09:12 UTC. <a href="#">Open the deploy</a>.</p>
      <p>Compared with the previous release 2.3.2 over the hour before the deploy.</p>
      <h2>Verdict</h2>
      <p>The crash in <code>Cart.total()</code> started with this release.</p>
      <ul><li>412 users met it.</li><li>iOS 18.2 holds most of it.</li></ul>
      <h3>Operations judged together</h3>
      <ol><li>Open the cart.</li><li>Check out.</li></ol>
      <table><thead><tr><th>Operation</th><th>Before</th><th>After</th></tr></thead><tbody><tr><td>GET /cart</td><td>120 ms</td><td>480 ms</td></tr><tr><td>POST /checkout</td><td>210 ms</td><td>230 ms</td></tr></tbody></table>
      """)
  },
  Example(console: "prose", id: "code") {
    prose(
      """
      <p>The deploy brought <code>git log 4e1a0b2..9f3c2a1</code>.</p>
      <pre><code>Thread 0 Crashed:
      0   Shop                 0x0000000100a4c2f8 Cart.total() + 120 (Cart.swift:42)
      1   Shop                 0x0000000100a4b1d0 CheckoutView.body.getter + 88 (CheckoutView.swift:17)</code></pre>
      <blockquote><p>Text a client sent, as it came.</p><p>Read it as data.</p></blockquote>
      <hr>
      <p>The rest is left out.</p>
      """)
  },
  Example(console: "section", id: "section") {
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
  Example(console: "sidebar", id: "open") {
    [
      div(
        [Kit.page],
        [
          try piece(
            of: ConsoleContent(sidebar: crashCartSidebar(), title: "Issues"), tag: "button",
            holding: "cui-console-sidebar-open"),
          crashCartSidebar(),
        ])
    ]
  },
  Example(console: "sidebar", id: "sidebar") { [div([Kit.page], [crashCartSidebar()])] },
  Example(console: "skip", id: "skip") {
    [
      try piece(of: crashCartSidebar(), tag: "a", holding: "cui-console-skip"),
      div([Kit.page], [Main(id: "main", tabindex: -1, children: ["The page"])]),
    ]
  },
  Example(console: "status", id: "status") {
    [div([Kit.page], [status("No response", .warning)])]
  },
  Example(console: "status", id: "detail") {
    [div([Kit.page], [status("No response", .warning, detail: "Timed out · 10 s")])]
  },
  Example(console: "status", id: "colors") {
    [
      div(
        [Kit.page, "flex", "flex-col", "gap-3"],
        [
          status("Plenty left", .success), status("Under half", .warning),
          status("Under a quarter", .error), status("Not yet used", .info),
        ])
    ]
  },
  // a checkbox that is a cell's own control selects its row; one inside a cell's dialog is that control's
  Example(console: "table", id: "controls") {
    [
      div(
        [Kit.page],
        [
          ConsoleTable(
            column: ConsoleTableColumn(label: "Select") { (row: ControlRow) in
              row.own
                ? ConsoleCheckbox(
                  label: "", name: "project", value: row.id, checked: true,
                  aria: ARIA(label: "Select \(row.name)")) : nil
            },
            otherColumns: [
              ConsoleTableColumn(label: "Project") { $0.name },
              ConsoleTableColumn(label: "Actions") { (row: ControlRow) in
                row.own
                  ? nil
                  : Div(children: [
                    ConsoleButton(
                      label: "Edit…", action: .command("show-modal", for: "edit-\(row.id)"),
                      variant: .plain),
                    ConsoleDialog(
                      id: "edit-\(row.id)", title: "Edit \(row.name)",
                      children: [
                        ConsoleCheckbox(label: "ops", name: "team", value: "ops", checked: true)
                      ], action: ConsoleButton(label: "Save", action: .submit(), variant: .filled)),
                  ])
              },
            ],
            rows: [
              ControlRow(id: "shop", name: "Shop App", own: false),
              ControlRow(id: "orders", name: "Orders API", own: true),
            ])
        ])
    ]
  },
  // a linked row's other controls take their own pointer: a button in one row, a link in the next, so the
  // link's touch target, 44pt round its line, does not reach over the button of a stacked row
  Example(console: "table", id: "linked") {
    [
      ConsoleTable(
        column: ConsoleTableColumn(label: "Project") { (_: Int) in
          ConsoleTableCell(href: "#shop", label: "Shop App")
        },
        otherColumns: [
          ConsoleTableColumn(label: "Actions") { row in
            row == 0 ? ConsoleButton(label: "Edit…", action: .button(), variant: .plain) : nil
          },
          ConsoleTableColumn(label: "Docs") { row in row == 1 ? textLink("#docs", "Docs") : nil },
        ],
        rows: [0, 1])
    ]
  },

  Example(console: "table", id: "stack") { [jobsTable()] },
  Example(console: "table", id: "table") {
    [
      ConsoleTable(
        column: ConsoleTableColumn(label: "Version") { (release: Release) in
          ConsoleTableCell(href: release.href, label: release.version, detail: release.platform)
        },
        otherColumns: [
          ConsoleTableColumn(label: "Released") { $0.released },
          ConsoleTableColumn(label: "Crashes", figure: true) { $0.crashes },
        ],
        rows: [
          Release(
            href: "#v1", version: "2025.10.16", platform: "iOS", released: "Oct 16", crashes: "86"),
          Release(
            href: "#v2", version: "2026.04.24", platform: "iOS", released: "Apr 24", crashes: "18"),
          Release(href: nil, version: "2.12", platform: "iOS", released: "Jan 3", crashes: "11"),
        ])
    ]
  },
  Example(console: "table", id: "selected") {
    [
      ConsoleTable(
        column: ConsoleTableColumn(label: "Select") { (issue: Issue) in
          ConsoleCheckbox(
            label: "", name: "issue", value: issue.value, checked: issue.selected,
            aria: ARIA(label: "Select \(issue.name)"))
        },
        otherColumns: [
          ConsoleTableColumn(label: "Issue") {
            ConsoleTableCell(href: $0.href, label: $0.name, detail: $0.place)
          },
          ConsoleTableColumn(label: "Events", figure: true) { $0.events },
          ConsoleTableColumn(label: "Last Seen", figure: true) { $0.lastSeen },
        ],
        rows: [
          Issue(
            value: "npe", href: "#npe", name: "NullPointerException",
            place: "CartFragment in renderItems", events: "348", lastSeen: "3h ago",
            selected: true),
          Issue(
            value: "abrt", href: "#abrt", name: "SIGABRT",
            place: "CheckoutViewController.total.getter", events: "281", lastSeen: "3h ago",
            selected: false),
        ])
    ]
  },
  Example(console: "tabs", id: "many") {
    [
      ConsoleTabs(
        ariaLabel: "Project", tab: ConsoleTabs.Tab(label: "Overview", href: "#overview"),
        otherTabs: [
          ConsoleTabs.Tab(label: "Issues", href: "#issues"),
          ConsoleTabs.Tab(label: "Timeline", href: "#timeline"),
          ConsoleTabs.Tab(label: "Releases", href: "#releases"),
          ConsoleTabs.Tab(label: "Jobs", href: "#jobs"),
          ConsoleTabs.Tab(label: "Settings", href: "#settings"),
        ], current: "#overview")
    ]
  },
  Example(console: "tabs", id: "tabs") {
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

struct Version {
  let href: URLValue
  let name: String
  let crashes: String
}

struct Release {
  let href: URLValue?
  let version: String
  let platform: String
  let released: String
  let crashes: String
}

struct Issue {
  let value: String
  let href: URLValue
  let name: String
  let place: String
  let events: String
  let lastSeen: String
  let selected: Bool
}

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
