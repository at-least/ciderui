// error: icon takes a Lucide function uncalled, as Lucide.bell: the menu calls it with its own class
import CiderConsole
import CiderIcons

let item = ConsoleSidebar.Item(href: "/alerts", label: "Alerts", icon: Lucide.bell())
