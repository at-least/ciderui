import CiderKit
import TypedHTML

package enum Kit {
  package static let badge: Class = "cui-console-badge"
  package static let banner: Class = "cui-console-banner"
  package static let bannerTitle: Class = "cui-console-banner-title"
  package static let bannerBody: Class = "cui-console-banner-body"
  package static let bannerActions: Class = "cui-console-banner-actions"
  package static let bannerIcon: Class = "cui-console-banner-icon"
  package static let btn: Class = "cui-console-btn"
  package static let btnIcon: Class = "cui-console-btn-icon"
  package static let skip: Class = "cui-console-skip"
  package static let card: Class = "cui-console-card"
  package static let cardTitle: Class = "cui-console-card-title"
  package static let cardHeader: Class = "cui-console-card-header"
  package static let chart: Class = "cui-console-chart"
  package static let chartGrid: Class = "cui-console-chart-grid"
  package static let chartScale: Class = "cui-console-chart-scale"
  package static let chartEmpty: Class = "cui-console-chart-empty"
  package static let chartSVG: Class = "cui-console-chart-svg"
  package static let chartMark: Class = "cui-console-chart-mark"
  package static let chartBar: Class = "cui-console-chart-bar"
  package static let chartPlot: Class = "cui-console-chart-plot"
  package static let chartAxis: Class = "cui-console-chart-axis"
  package static let checkbox: Class = "cui-console-checkbox"
  package static let checkboxInput: Class = "cui-console-checkbox-input"
  package static let checkboxBox: Class = "cui-console-checkbox-box"
  package static let code: Class = "cui-console-code"
  package static let link: Class = "cui-console-link"
  package static let linkBack: Class = "cui-console-link-back"
  package static let content: Class = "cui-console-content"
  package static let contentMain: Class = "cui-console-content-main"
  package static let dialog: Class = "cui-console-dialog"
  package static let dialogTitle: Class = "cui-console-dialog-title"
  package static let dialogActions: Class = "cui-console-dialog-actions"
  package static let disclosure: Class = "cui-console-disclosure"
  package static let disclosureSummary: Class = "cui-console-disclosure-summary"
  package static let disclosureChevron: Class = "cui-console-disclosure-chevron"
  package static let dl: Class = "cui-console-dl"
  package static let empty: Class = "cui-console-empty"
  package static let emptyIcon: Class = "cui-console-empty-icon"
  package static let emptyTitle: Class = "cui-console-empty-title"
  package static let emptyDetail: Class = "cui-console-empty-detail"
  package static let field: Class = "cui-console-field"
  package static let fieldLabel: Class = "cui-console-field-label"
  package static let fieldInput: Class = "cui-console-field-input"
  package static let fieldError: Class = "cui-console-field-error"
  package static let select: Class = "cui-console-select"
  package static let selectChevron: Class = "cui-console-select-chevron"
  package static let header: Class = "cui-console-header"
  package static let headerDetail: Class = "cui-console-header-detail"
  package static let list: Class = "cui-console-list"
  package static let listRow: Class = "cui-console-list-row"
  package static let listTitle: Class = "cui-console-list-title"
  package static let listDetail: Class = "cui-console-list-detail"
  package static let message: Class = "cui-console-message"
  package static let page: Class = "cui-console-page"
  package static let prose: Class = "cui-console-prose"
  package static let section: Class = "cui-console-section"
  package static let sidebar: Class = "cui-console-sidebar"
  package static let sidebarHeader: Class = "cui-console-sidebar-header"
  package static let sidebarWordmark: Class = "cui-console-sidebar-wordmark"
  package static let sidebarClose: Class = "cui-console-sidebar-close"
  package static let sidebarBody: Class = "cui-console-sidebar-body"
  package static let sidebarFooter: Class = "cui-console-sidebar-footer"
  package static let sidebarOpen: Class = "cui-console-sidebar-open"
  package static let menu: Class = "cui-console-menu"
  package static let menuTitle: Class = "cui-console-menu-title"
  package static let menuRule: Class = "cui-console-menu-rule"
  package static let menuItem: Class = "cui-console-menu-item"
  package static let menuIcon: Class = "cui-console-menu-icon"
  package static let menuLabel: Class = "cui-console-menu-label"
  package static let status: Class = "cui-console-status"
  package static let statusMark: Class = "cui-console-status-mark"
  package static let statusDetail: Class = "cui-console-status-detail"
  package static let table: Class = "cui-console-table"
  package static let tableLink: Class = "cui-console-table-link"
  package static let tableDetail: Class = "cui-console-table-detail"
  package static let tableFigure: Class = "cui-console-table-figure"
  package static let tabs: Class = "cui-console-tabs"
  package static let tab: Class = "cui-console-tab"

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

  static let sidebarID: ID = "cui-console-sidebar"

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
  func requirePageClasses(_ classes: [Class], _ part: String) {
    requirePageClasses(classes, part, isKits: Kit.isKits, vocabulary: "ConsoleTypeStyle")
  }
}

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

/// nil follows the system's appearance (decision 35); `.light` holds the page light.
public enum ConsoleScheme: CaseIterable, Sendable {
  case light

  var `class`: Class {
    Kit.schemeClass(self)
  }
}
