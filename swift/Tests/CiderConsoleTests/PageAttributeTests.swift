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
    node: ConsoleButton(label: "Open", action: .link("/open"), class: pageClass),
    want: #"class="cui-console-btn page-class""#),
  ConsoleClassCase(
    testDescription: "a checkbox",
    node: ConsoleCheckbox(label: "Mute", name: "mute", class: pageClass),
    want: #"class="cui-console-checkbox-input page-class""#),
  ConsoleClassCase(
    testDescription: "a code",
    node: P(children: [ConsoleCode(class: pageClass, children: ["k"])]),
    want: #"class="cui-console-code page-class""#),
  ConsoleClassCase(
    testDescription: "a link",
    node: P(children: [ConsoleLink(href: "/x", class: pageClass, children: ["x"])]),
    want: #"class="cui-console-link page-class""#),
  ConsoleClassCase(
    testDescription: "a dialog",
    node: ConsoleDialog(
      id: "d", title: "T", action: ConsoleButton(label: "OK", action: .submit()), class: pageClass),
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
      column: ConsoleTableColumn(label: "Job") { $0 }, rows: [String](),
      body: ConsoleTableBody(id: "jobs", class: pageClass)),
    want: #"<tbody id="jobs" class="page-class"></tbody>"#),
  ConsoleClassCase(
    testDescription: "a chart's plot and bar",
    node: ConsoleChart(
      ariaLabel: "Events: 1", axis: ConsoleChart.Axis(start: "a", end: "b"),
      plot: ConsoleChart.Plot(
        viewBox: ViewBox(minX: 0, minY: 0, width: 1, height: 1), height: .number(1),
        class: pageClass),
      bars: [ConsoleChart.Bar(title: "1", x: 0, y: 0, width: 1, height: 1, class: ["bar-class"])]),
    want:
      #"class="cui-console-chart-svg page-class"><g class="cui-console-chart-bar"><title>1</title><rect x="0" y="0" width="1" height="1" class="cui-console-chart-mark bar-class"/>"#
  ),
])
func thePagesClassFollowsTheConsoleKits(_ part: ConsoleClassCase) {
  let got = part.node.render()
  #expect(got.contains(part.want), "got: \(got)")
}

/// A button whose words the page's script writes keeps the page's id, ARIA, htmx and its script's data, after the
/// button's own `data-*` (ciderui's TestConsoleBtnKeepsThePagesDataBesideItsOwn; decision 20).
@Test func aScriptedConsoleButtonKeepsThePagesIDARIAHtmxAndScriptData() {
  let button = ConsoleButton(
    action: .button(), variant: .filled, id: "confirm", aria: ARIA(expanded: false),
    hx: Hx(request: .post("/save")),
    scriptData: [ConsoleButton.ScriptData(name: "confirm-action", value: "Delete")])
  #expect(
    button.render()
      == #"<button type="button" id="confirm" class="cui-console-btn" aria-expanded="false" hx-post="/save" data-variant="filled" data-confirm-action="Delete"></button>"#
  )
}

/// A confirmation's buttons (totality's confirm dialog) submit the dialog's form with the value its script reads back
/// as the dialog's `returnValue`.
@Test func aConsoleSubmitButtonWritesItsValue() {
  let dialog = ConsoleDialog(
    id: "confirm", title: "",
    action: ConsoleButton(label: "Cancel", action: .submit(value: "cancel")),
    otherActions: [ConsoleButton(action: .submit(value: "ok"), variant: .filled, id: "confirm-ok")])
  #expect(
    dialog.render().contains(
      #"<button type="submit" value="cancel" class="cui-console-btn">Cancel</button><button type="submit" value="ok" id="confirm-ok" class="cui-console-btn" data-variant="filled"></button>"#
    ), "got: \(dialog.render())")
}

/// Decision 19: a field wires `aria-describedby` and `aria-invalid` to its error line, and takes no ARIA of the page's.
@Test func aConsoleFieldOfAnErrorWiresItsLine() {
  let field = ConsoleField(
    label: "Invoice", error: "Too short.", id: "invoice", control: .input())
  #expect(
    field.render().contains(#"aria-describedby="invoice-error" aria-invalid="true""#),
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

/// A dialog's `aria-labelledby` and `aria-describedby` name its title and its body, the ids extending the page's.
@Test func aConsoleDialogNamesItsTitleAndBody() {
  let dialog = ConsoleDialog(
    id: "ignore", title: "Ignore 3 issues?", children: [P(children: ["They come back."])],
    action: ConsoleButton(label: "OK", action: .submit()))
  #expect(
    dialog.render().contains(
      #"<dialog id="ignore" class="cui-console-dialog" aria-describedby="ignore-body" aria-labelledby="ignore-title">"#
    ),
    "got: \(dialog.render())")
}

/// ciderui's TestCardOfATitleAloneHeadsIt: an order's card headed by its code, a link to the order.
@Test func aCardOfATitleAloneHeadsIt() {
  let card = ConsoleCard(title: [ConsoleLink(href: "/orders/A1", children: ["A1"])])
  #expect(
    card.render()
      == #"<div class="cui-console-card"><div class="cui-console-card-header"><p class="cui-console-card-title"><a href="/orders/A1" class="cui-console-link">A1</a></p></div></div>"#
  )
}

/// The console's vocabulary a page puts on its own elements is not the kit's own classes (decision 7).
@Test func aConsolePartTakesTheTypeLadderAsThePagesClass() {
  let button = ConsoleButton(
    label: "Open", action: .link("/open"), class: [ConsoleTypeStyle.small.class])
  #expect(
    button.render().contains(#"class="cui-console-btn cui-console-small""#),
    "got: \(button.render())")
}

/// A row written alone is the row the table writes, for a response that swaps it.
@Test func aRowWrittenAloneIsTheTablesRow() {
  let table = jobsTable()
  #expect(table.render().contains(table.row(jobs[1]).render()))
}
