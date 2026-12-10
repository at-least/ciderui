import Testing
import TypedHTML

@testable import CiderConsole

// Decision 4 for the console set: the page's attributes a part takes reach the element it builds, the page's classes
// after the kit's, as ciderui's `example.PagesClass` holds for each console part that decorates the page's element.

struct ConsoleClassCase: Sendable, CustomTestStringConvertible {
  let testDescription: String
  let node: any Flow
  let want: String
}

private let pageClass: [Class] = ["page-class"]

@Test(arguments: [
  ConsoleClassCase(
    testDescription: "a link button",
    node: ConsoleBtn(label: "Open", action: .link("/open"), class: pageClass),
    want: #"class="cui-console-btn page-class""#),
  ConsoleClassCase(
    testDescription: "a checkbox",
    node: ConsoleCheckbox(label: "Mute", name: "mute", class: pageClass),
    want: #"class="cui-console-checkbox-input page-class""#),
  ConsoleClassCase(
    testDescription: "a code",
    node: P(children: [ConsoleCode(class: pageClass, children: [Text("k")])]),
    want: #"class="cui-console-code page-class""#),
  ConsoleClassCase(
    testDescription: "a link",
    node: P(children: [ConsoleLink(href: "/x", class: pageClass, children: [Text("x")])]),
    want: #"class="cui-console-link page-class""#),
  ConsoleClassCase(
    testDescription: "a dialog",
    node: ConsoleDialog(
      id: "d", title: "T", action: ConsoleBtn(label: "OK", action: .submit()), class: pageClass),
    want: #"class="cui-console-dialog page-class""#),
  ConsoleClassCase(
    testDescription: "a field",
    node: ConsoleField(label: "Name", id: "name", control: .input(), class: pageClass),
    want: #"class="cui-console-field-input page-class""#),
  ConsoleClassCase(
    testDescription: "a message", node: ConsoleMessage(content: .blocks([]), class: pageClass),
    want: #"<div class="cui-console-message page-class" role="status"></div>"#),
  ConsoleClassCase(
    testDescription: "a table's body",
    node: ConsoleTable(
      column: ConsoleTableColumn(label: "Job"), rows: [],
      body: ConsoleTableBody(id: "jobs", class: pageClass)),
    want: #"<tbody id="jobs" class="page-class"></tbody>"#),
  ConsoleClassCase(
    testDescription: "a chart's plot and bar",
    node: ConsoleChart(
      ariaLabel: "Events: 1", axis: ConsoleChartAxis(start: "a", end: "b"),
      plot: ConsoleChartPlot(
        viewBox: ViewBox(minX: 0, minY: 0, width: 1, height: 1), height: .number(1),
        class: pageClass),
      bars: [ConsoleChartBar(title: "1", x: 0, y: 0, width: 1, height: 1, class: ["bar-class"])]),
    want:
      #"class="cui-console-chart-svg page-class"><g class="cui-console-chart-bar"><title>1</title><rect x="0" y="0" width="1" height="1" class="cui-console-chart-mark bar-class"/>"#
  ),
])
func thePagesClassFollowsTheConsoleKits(_ part: ConsoleClassCase) {
  let got = part.node.render()
  #expect(got.contains(part.want), "got: \(got)")
}

@Test func aConsoleBtnKeepsThePagesIDARIAHtmxAndDataset() {
  let button = ConsoleBtn(
    label: "", action: .button(), variant: .filled, id: "confirm", aria: ARIA(expanded: false),
    hx: Hx(request: .post("/save")), dataset: [DataAttribute(name: "job", value: "7")])
  #expect(
    button.render()
      == #"<button type="button" id="confirm" class="cui-console-btn" aria-expanded="false" hx-post="/save" data-variant="filled" data-job="7"></button>"#
  )
}

/// ciderui's TestConsoleFieldKeepsThePagesOtherARIA: the page's ARIA on the control is joined to the field's (its Go
/// test's `aria-autocomplete="none"` is absence in TypedHTML, so this one gives `list`).
@Test func aConsoleFieldKeepsThePagesOtherARIA() {
  let field = ConsoleField(
    label: "Invoice", error: "Too short.", id: "invoice", control: .input(),
    aria: ARIA(autocomplete: .list))
  #expect(
    field.render().contains(
      #"aria-autocomplete="list" aria-describedby="invoice-error" aria-invalid="true""#),
    "got: \(field.render())")
}

/// A select's options, a textarea's text and an input's type are the page's control.
@Test func aConsoleFieldWritesTheControlItsChoiceNames() {
  let email = ConsoleField(
    label: "Email", id: "email", control: .input(type: .email, autocomplete: "email"))
  let note = ConsoleField(
    label: "Note", id: "note", control: .textarea(text: "Hi", rows: 2), required: true)
  #expect(
    email.render().contains(
      #"<input autocomplete="email" type="email" id="email" class="cui-console-field-input">"#),
    "got: \(email.render())")
  #expect(
    note.render().contains(
      #"<textarea required rows="2" id="note" class="cui-console-field-input">Hi</textarea>"#),
    "got: \(note.render())")
}

/// ciderui's TestDialogKeepsThePagesOtherARIA: the page's ARIA other than the dialog's own wiring is joined to it.
@Test func aConsoleDialogKeepsThePagesOtherARIA() {
  let dialog = ConsoleDialog(
    id: "ignore", title: "Ignore 3 issues?", children: [P(children: [Text("They come back.")])],
    action: ConsoleBtn(label: "OK", action: .submit()), aria: ARIA(roledescription: "confirmation"))
  #expect(
    dialog.render().contains(
      #"aria-describedby="ignore-body" aria-labelledby="ignore-title" aria-roledescription="confirmation""#
    ),
    "got: \(dialog.render())")
}

/// ciderui's TestCardOfATitleAloneHeadsIt: an order's card headed by its code, a link to the order.
@Test func aCardOfATitleAloneHeadsIt() {
  let card = ConsoleCard(title: [ConsoleLink(href: "/orders/A1", children: [Text("A1")])])
  #expect(
    card.render()
      == #"<div class="cui-console-card"><div class="cui-console-card-header"><p class="cui-console-card-title"><a href="/orders/A1" class="cui-console-link">A1</a></p></div></div>"#
  )
}

/// The console's vocabulary a page puts on its own elements is not the kit's own classes (decision 7).
@Test func aConsolePartTakesTheTypeLadderAsThePagesClass() {
  let button = ConsoleBtn(
    label: "Open", action: .link("/open"), class: [ConsoleTypeStyle.small.class])
  #expect(
    button.render().contains(#"class="cui-console-btn cui-console-small""#),
    "got: \(button.render())")
}

/// A row written alone is the row the table writes, for a response that swaps it.
@Test func aRowWrittenAloneIsTheTablesRow() {
  let table = jobsTable()
  let row = ConsoleTableRow(cells: [
    ConsoleTableCell(href: "#mailer", label: "report-mailer"), Text("17 3 * * *"), Text("9"),
    Text("Nov 2"),
  ])
  #expect(table.render().contains(table.row(row).render()))
}
