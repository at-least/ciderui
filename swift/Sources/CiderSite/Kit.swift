import CiderKit
import TypedHTML

package enum Kit {
  package static let accordionItem: Class = "cui-accordion-item"
  package static let accordionTitle: Class = "cui-accordion-title"
  package static let accordionAnswer: Class = "cui-accordion-answer"
  package static let btn: Class = "cui-btn"
  package static let btnFullWidth: Class = "cui-btn-full-width"
  package static let dl: Class = "cui-dl"
  package static let field: Class = "cui-field"
  package static let fieldInput: Class = "cui-field-input"
  package static let fieldLabel: Class = "cui-field-label"
  package static let fieldPrefix: Class = "cui-field-prefix"
  package static let fieldHelp: Class = "cui-field-help"
  package static let fieldError: Class = "cui-field-error"
  package static let footer: Class = "cui-footer"
  package static let footerContent: Class = "cui-footer-content"
  package static let footerLegal: Class = "cui-footer-legal"
  package static let footerCopyright: Class = "cui-footer-copyright"
  package static let globalNav: Class = "cui-globalnav"
  package static let globalNavContent: Class = "cui-globalnav-content"
  package static let globalNavList: Class = "cui-globalnav-list"
  package static let globalNavWordmark: Class = "cui-globalnav-wordmark"
  package static let globalNavClose: Class = "cui-globalnav-close"
  package static let globalNavLink: Class = "cui-globalnav-link"
  package static let globalNavOpen: Class = "cui-globalnav-open"
  package static let link: Class = "cui-link"
  package static let message: Class = "cui-message"
  package static let option: Class = "cui-option"
  package static let optionInput: Class = "cui-option-input"
  package static let optionLabel: Class = "cui-option-label"
  package static let optionTitle: Class = "cui-option-title"
  package static let optionDetail: Class = "cui-option-detail"
  package static let prose: Class = "cui-prose"
  package static let ribbon: Class = "cui-ribbon"
  package static let ribbonContent: Class = "cui-ribbon-content"
  package static let skip: Class = "cui-skip"

  static let classes: [Class] = [
    accordionItem, accordionTitle, accordionAnswer, btn, btnFullWidth, dl, field, fieldInput,
    fieldLabel,
    fieldPrefix, fieldHelp, fieldError, footer, footerContent, footerLegal, footerCopyright,
    globalNav,
    globalNavContent, globalNavList, globalNavWordmark, globalNavClose, globalNavLink,
    globalNavOpen, link,
    message, option, optionInput, optionLabel, optionTitle, optionDetail, prose, ribbon,
    ribbonContent, skip,
  ]

  static func isKits(_ name: Class) -> Bool {
    name.name.hasPrefix("cui-") && !TypeStyle.allCases.map(\.class).contains(name)
      && !Scheme.allCases.map(\.class).contains(name)
  }

  static let globalNavMenu: ID = "cui-globalnav-menu"

  static func globalNavPostForm(number place: Int) -> ID {
    "cui-globalnav-post-\(place)"
  }

  static func typeClass(_ style: TypeStyle) -> Class {
    switch style {
    case .headlineElevated: "cui-headline-elevated"
    case .headline: "cui-headline"
    case .headlineReduced: "cui-headline-reduced"
    case .eyebrowElevated: "cui-eyebrow-elevated"
    case .eyebrow: "cui-eyebrow"
    case .eyebrowReduced: "cui-eyebrow-reduced"
    case .callout: "cui-callout"
    case .label: "cui-label"
    case .quote: "cui-quote"
    case .quoteReduced: "cui-quote-reduced"
    case .manifesto: "cui-manifesto"
    case .introElevated: "cui-intro-elevated"
    case .intro: "cui-intro"
    case .tout: "cui-tout"
    case .body: "cui-body"
    case .bodyTight: "cui-body-tight"
    case .bodyReduced: "cui-body-reduced"
    case .bodyReducedTight: "cui-body-reduced-tight"
    case .caption: "cui-caption"
    }
  }

  static func schemeClass(_ scheme: Scheme) -> Class {
    switch scheme {
    case .dark: "cui-dark"
    case .light: "cui-light"
    }
  }
}

extension CallSite {
  func requirePageClasses(_ classes: [Class], named parameter: String) {
    requirePageClasses(
      classes, named: parameter, isKits: Kit.isKits, vocabulary: "TypeStyle's or Scheme")
  }
}

public enum TypeStyle: CaseIterable, Sendable {
  case headlineElevated
  case headline
  case headlineReduced
  case eyebrowElevated
  case eyebrow
  case eyebrowReduced
  case callout
  case label
  case quote
  case quoteReduced
  case manifesto
  case introElevated
  case intro
  case tout
  case body
  case bodyTight
  case bodyReduced
  case bodyReducedTight
  case caption

  public var `class`: Class {
    Kit.typeClass(self)
  }
}

/// `dark` darkens the element and all inside it; `light` inside a dark one lightens it again (rule 11).
public enum Scheme: CaseIterable, Sendable {
  case dark
  case light

  public var `class`: Class {
    Kit.schemeClass(self)
  }
}
