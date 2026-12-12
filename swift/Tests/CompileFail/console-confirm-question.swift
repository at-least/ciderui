// error: the question is htmx's hx-confirm, on the asking element's hx: Hx(confirm:), which asks through the browser's confirm() where the page's script is not loaded; ConsoleConfirm holds what the page's dialog reads beside it
import CiderConsole

let ask = ConsoleConfirm(question: "Delete job 12?", action: "Delete")
