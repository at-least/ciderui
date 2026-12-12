// error: detail takes Words, not a String: pass along the Words the text was made as, or write "\(text)" for a String known never to be empty
import CiderConsole

let detail = "The job's runs are deleted too."
let ask = ConsoleConfirm(action: "Delete", detail: detail)
