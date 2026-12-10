// error: extra argument 'aria' in call
import CiderSite
import TypedHTML

let field = Field(name: "email", type: .email, label: "Email", aria: ARIA(describedby: ["note"]))
