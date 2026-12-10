// error: extra argument 'dataset' in call
import CiderSite
import TypedHTML

let pill = PillButton(
  label: "Buy", action: .button(), dataset: [DataAttribute(name: "variant", value: "x")])
