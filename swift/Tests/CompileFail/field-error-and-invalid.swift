// error: extra argument 'invalid' in call
import CiderSite

let field = Field(
  name: "email", type: .email, label: "Email", validity: .error("Wrong."), invalid: true)
