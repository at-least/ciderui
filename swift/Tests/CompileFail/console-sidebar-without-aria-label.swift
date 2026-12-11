// error: missing argument for parameter 'ariaLabel' in call
import CiderConsole

let sidebar = ConsoleSidebar(
  home: "/", wordmark: "Acme", skipLabel: "Skip to Content", openAriaLabel: "Menu",
  closeAriaLabel: "Close",
  section: ConsoleSidebar.Section(item: ConsoleSidebar.Item(href: "/jobs", label: "Jobs")))
