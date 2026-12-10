// error: extra argument 'aria' in call
import CiderSite
import TypedHTML

let field = TextField(
  name: "email", type: .email, label: "Email", help: "Once a month.",
  aria: ARIA(describedby: ["note"]))
