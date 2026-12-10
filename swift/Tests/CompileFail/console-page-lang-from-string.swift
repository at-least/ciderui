// error: cannot convert value of type 'String' to expected argument type 'LanguageTag'
import CiderConsole

let lang = "en"
let page = ConsolePage(
  lang: lang, stylesheet: "/console.css", content: ConsoleContent(title: "Jobs"))
