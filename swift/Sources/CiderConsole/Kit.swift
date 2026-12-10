import CiderKit
import TypedHTML

// Decision 7: every class and id the console set writes itself, the one file of the module a `cui-` literal may stand
// in (SourceRulesTests). `ConsoleTypeStyle` and `ConsoleScheme` are the vocabulary a page puts on its own elements.

/// The console set's classes and the id the kit names by itself (ciderui's components/console/*/*.css).
enum Kit {
  static let badge: Class = "cui-console-badge"
  static let banner: Class = "cui-console-banner"
  static let bannerTitle: Class = "cui-console-banner-title"
  static let bannerBody: Class = "cui-console-banner-body"
  static let bannerActions: Class = "cui-console-banner-actions"
  static let bannerIcon: Class = "cui-console-banner-icon"
  static let btn: Class = "cui-console-btn"
  static let btnIcon: Class = "cui-console-btn-icon"
  static let skip: Class = "cui-console-skip"
  static let card: Class = "cui-console-card"
  static let cardTitle: Class = "cui-console-card-title"
  static let cardHeader: Class = "cui-console-card-header"
  static let chart: Class = "cui-console-chart"
  static let chartGrid: Class = "cui-console-chart-grid"
  static let chartScale: Class = "cui-console-chart-scale"
  static let chartEmpty: Class = "cui-console-chart-empty"
  static let chartSVG: Class = "cui-console-chart-svg"
  static let chartMark: Class = "cui-console-chart-mark"
  static let chartBar: Class = "cui-console-chart-bar"
  static let chartPlot: Class = "cui-console-chart-plot"
  static let chartAxis: Class = "cui-console-chart-axis"
  static let checkbox: Class = "cui-console-checkbox"
  static let checkboxInput: Class = "cui-console-checkbox-input"
  static let checkboxBox: Class = "cui-console-checkbox-box"
  static let code: Class = "cui-console-code"
  static let link: Class = "cui-console-link"
  static let linkBack: Class = "cui-console-link-back"
  static let content: Class = "cui-console-content"
  static let contentMain: Class = "cui-console-content-main"
  static let dialog: Class = "cui-console-dialog"
  static let dialogTitle: Class = "cui-console-dialog-title"
  static let dialogActions: Class = "cui-console-dialog-actions"
  static let disclosure: Class = "cui-console-disclosure"
  static let disclosureSummary: Class = "cui-console-disclosure-summary"
  static let disclosureChevron: Class = "cui-console-disclosure-chevron"
  static let dl: Class = "cui-console-dl"
  static let empty: Class = "cui-console-empty"
  static let emptyIcon: Class = "cui-console-empty-icon"
  static let emptyTitle: Class = "cui-console-empty-title"
  static let emptyDetail: Class = "cui-console-empty-detail"
  static let field: Class = "cui-console-field"
  static let fieldLabel: Class = "cui-console-field-label"
  static let fieldInput: Class = "cui-console-field-input"
  static let fieldError: Class = "cui-console-field-error"
  static let select: Class = "cui-console-select"
  static let selectChevron: Class = "cui-console-select-chevron"
  static let header: Class = "cui-console-header"
  static let headerDetail: Class = "cui-console-header-detail"
  static let list: Class = "cui-console-list"
  static let listRow: Class = "cui-console-list-row"
  static let listTitle: Class = "cui-console-list-title"
  static let listDetail: Class = "cui-console-list-detail"
  static let message: Class = "cui-console-message"
  static let page: Class = "cui-console-page"
  static let prose: Class = "cui-console-prose"
  static let section: Class = "cui-console-section"
  static let sidebar: Class = "cui-console-sidebar"
  static let sidebarHeader: Class = "cui-console-sidebar-header"
  static let sidebarWordmark: Class = "cui-console-sidebar-wordmark"
  static let sidebarClose: Class = "cui-console-sidebar-close"
  static let sidebarBody: Class = "cui-console-sidebar-body"
  static let sidebarFooter: Class = "cui-console-sidebar-footer"
  static let sidebarOpen: Class = "cui-console-sidebar-open"
  static let menu: Class = "cui-console-menu"
  static let menuTitle: Class = "cui-console-menu-title"
  static let menuRule: Class = "cui-console-menu-rule"
  static let menuItem: Class = "cui-console-menu-item"
  static let menuIcon: Class = "cui-console-menu-icon"
  static let menuLabel: Class = "cui-console-menu-label"
  static let status: Class = "cui-console-status"
  static let statusMark: Class = "cui-console-status-mark"
  static let statusDetail: Class = "cui-console-status-detail"
  static let table: Class = "cui-console-table"
  static let tableLink: Class = "cui-console-table-link"
  static let tableDetail: Class = "cui-console-table-detail"
  static let tableFigure: Class = "cui-console-table-figure"
  static let tabs: Class = "cui-console-tabs"
  static let tab: Class = "cui-console-tab"

  /// Every class above, which a test holds to ciderui's stylesheets.
  static let classes: [Class] = [
    badge, banner, bannerTitle, bannerBody, bannerActions, bannerIcon, btn, btnIcon, skip, card,
    cardTitle, cardHeader, chart, chartGrid, chartScale, chartEmpty, chartSVG, chartMark, chartBar,
    chartPlot, chartAxis, checkbox, checkboxInput, checkboxBox, code, link, linkBack, content,
    contentMain, dialog, dialogTitle, dialogActions, disclosure, disclosureSummary,
    disclosureChevron, dl, empty, emptyIcon, emptyTitle, emptyDetail, field, fieldLabel, fieldInput,
    fieldError, select, selectChevron, header, headerDetail, list, listRow, listTitle, listDetail,
    message, page, prose, section, sidebar, sidebarHeader, sidebarWordmark, sidebarClose,
    sidebarBody, sidebarFooter, sidebarOpen, menu, menuTitle, menuRule, menuItem, menuIcon,
    menuLabel, status, statusMark, statusDetail, table, tableLink, tableDetail, tableFigure, tabs,
    tab,
  ]

  /// A page has one sidebar, so its id is the kit's.
  static let sidebarID: ID = "cui-console-sidebar"

  /// The chart's grid, two lines across its plot at its top and its middle: through `Raw`, as TypedHTML's `Line` takes
  /// numbers and the grid's ends are `100%` and `50%` of a box with no viewBox (decision 16).
  static let chartGridMarkup =
    #"<svg class=""# + chartGrid.name
    + #"" aria-hidden="true"><line x1="0" y1="0" x2="100%" y2="0"></line><line x1="0" y1="50%" x2="100%" y2="50%"></line></svg>"#

  /// Whether `name` is in the kit's namespace and not the type ladder a page may write.
  static func isKits(_ name: Class) -> Bool {
    name.name.hasPrefix("cui-") && !ConsoleTypeStyle.allCases.map(\.class).contains(name)
  }

  static func typeClass(_ style: ConsoleTypeStyle) -> Class {
    switch style {
    case .h1Plus: "cui-console-h1-plus"
    case .h1PlusEmph: "cui-console-h1-plus-emph"
    case .h1: "cui-console-h1"
    case .h1Emph: "cui-console-h1-emph"
    case .h2: "cui-console-h2"
    case .h3: "cui-console-h3"
    case .h3Emph: "cui-console-h3-emph"
    case .h4: "cui-console-h4"
    case .h4Emph: "cui-console-h4-emph"
    case .h5: "cui-console-h5"
    case .h5Emph: "cui-console-h5-emph"
    case .h6: "cui-console-h6"
    case .h6Emph: "cui-console-h6-emph"
    case .body: "cui-console-body"
    case .bodyEmph: "cui-console-body-emph"
    case .small: "cui-console-small"
    case .smallEmph: "cui-console-small-emph"
    case .xs: "cui-console-xs"
    case .xsEmph: "cui-console-xs-emph"
    case .mono: "cui-console-mono"
    }
  }

  static func schemeClass(_ scheme: ConsoleScheme) -> Class {
    switch scheme {
    case .light: "cui-light"
    }
  }
}

extension CallSite {
  /// Traps on a page's class of the kit's own (decision 4).
  func requirePageClasses(_ classes: [Class], _ part: String) {
    requirePageClasses(classes, part, isKits: Kit.isKits, vocabulary: "ConsoleTypeStyle")
  }
}

/// The console's type ladder (console-page.css), a rung a page puts on its own text: its name is a size, not a
/// heading's level. `P(class: [ConsoleTypeStyle.h4.class], …)`.
public enum ConsoleTypeStyle: CaseIterable, Sendable {
  case h1Plus
  case h1PlusEmph
  case h1
  case h1Emph
  case h2
  case h3
  case h3Emph
  case h4
  case h4Emph
  case h5
  case h5Emph
  case h6
  case h6Emph
  case body
  case bodyEmph
  case small
  case smallEmph
  case xs
  case xsEmph
  case mono

  public var `class`: Class {
    Kit.typeClass(self)
  }
}

/// A console page's colors, which follow the system's appearance by default (ciderui decision 35): `.light` holds the
/// page light, its `<html>`'s class.
public enum ConsoleScheme: CaseIterable, Sendable {
  case light

  var `class`: Class {
    Kit.schemeClass(self)
  }
}
