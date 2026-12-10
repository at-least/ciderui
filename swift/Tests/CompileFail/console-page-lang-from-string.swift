// error: cannot convert value of type 'String' to expected argument type 'LanguageTag'
import CiderConsole

let lang = "en"
let page = ConsolePage(
  lang: lang, content: ConsoleContent(title: "Jobs"))
