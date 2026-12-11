// error: ConsoleSidebar requires section: the first ConsoleSidebar.Section(title:item:), otherSections: the rest
import CiderConsole

let sidebar = ConsoleSidebar(
  ariaLabel: "Console", home: "/", wordmark: "Acme", skipLabel: "Skip to Content",
  openAriaLabel: "Menu", closeAriaLabel: "Close")
