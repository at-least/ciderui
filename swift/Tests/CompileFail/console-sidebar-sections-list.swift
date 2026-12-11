// error: ConsoleSidebar takes section: the first and otherSections: the rest, so it has one at least
import CiderConsole

let sidebar = ConsoleSidebar(
  ariaLabel: "Console", home: "/", wordmark: "Acme", skipLabel: "Skip to Content",
  openAriaLabel: "Menu", closeAriaLabel: "Close",
  sections: [ConsoleSidebar.Section(item: ConsoleSidebar.Item(href: "/jobs", label: "Jobs"))])
