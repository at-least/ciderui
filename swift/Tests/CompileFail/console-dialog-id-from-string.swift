// error: cannot convert value of type 'String' to expected argument type 'ID'
import CiderConsole

let id = "confirm"
let dialog = ConsoleDialog(
  id: id, title: "Delete?", action: ConsoleButton(label: "OK", action: .submit()))
