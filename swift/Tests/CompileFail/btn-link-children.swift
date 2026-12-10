// error: extra argument 'children' in call
import CiderSite
import TypedHTML

let pill = Btn(label: "Buy", action: .link("#buy"), children: [Text("Buy")])
