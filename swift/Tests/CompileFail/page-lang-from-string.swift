// error: cannot convert value of type 'String' to expected argument type 'LanguageTag'
import CiderSite

let lang = "en"
let page = Page(lang: lang, title: "Store", stylesheet: "/site.css", children: [])
