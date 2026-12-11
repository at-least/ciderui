// error: missing argument for parameter 'ariaLabel' in call
import CiderConsole

let sidebar = ConsoleSidebar(
  wordmark: "Acme", home: "/",
  section: ConsoleSidebar.Section(item: ConsoleSidebar.Item(href: "/jobs", label: "Jobs")),
  skipLabel: "Skip to Content", openAriaLabel: "Menu", closeAriaLabel: "Close")
