// error: error takes Words, not a String: pass along the Words the text was made as, or write "\(text)" for a String known never to be empty
import CiderConsole

let error = "Enter a URL that starts with https://."
let field = ConsoleField(label: "Webhook URL", error: error, id: "url", control: .input())
