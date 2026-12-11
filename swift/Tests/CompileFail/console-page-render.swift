// error: 'render()' is unavailable: a ConsolePage's markup is page.document.render()
import CiderConsole

let html = ConsolePage(lang: "en", content: ConsoleContent(title: "Jobs")).render()
