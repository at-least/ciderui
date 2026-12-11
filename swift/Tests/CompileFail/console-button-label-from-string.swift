// error: label takes Words, not a String: pass along the Words the text was made as, or write "\(text)" for a String known never to be empty
import CiderConsole

let label = "Open"
let button = ConsoleButton(label: label, action: .button())
