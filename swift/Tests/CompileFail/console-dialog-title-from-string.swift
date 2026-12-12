// error: title takes Words, not a String: pass along the Words the text was made as, or write "\(text)" for a String known never to be empty
import CiderConsole

let title = "Delete job 12?"
let dialog = ConsoleDialog(
  id: "confirm", title: title, action: ConsoleButton(label: "OK", action: .submit()))
