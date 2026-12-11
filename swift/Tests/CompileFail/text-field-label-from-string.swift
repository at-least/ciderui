// error: label takes Words, not a String: pass along the Words the text was made as, or write "\(text)" for a String known never to be empty
import CiderSite

let label = "Email"
let field = TextField(id: "email", type: .email, label: label)
