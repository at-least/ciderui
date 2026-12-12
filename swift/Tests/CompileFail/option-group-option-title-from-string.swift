// error: title takes Words, not a String: pass along the Words the text was made as, or write "\(text)" for a String known never to be empty
import CiderSite

let title = "256GB"
let option = OptionGroup.Option(value: "256", title: title)
