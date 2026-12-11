// error: prefix takes Words, not a String: pass along the Words the text was made as, or write "\(text)" for a String known never to be empty
import CiderSite

let currency = "$"
let field = TextField(id: "amount", label: "Amount", prefix: currency)
