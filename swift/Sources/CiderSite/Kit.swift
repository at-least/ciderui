import TypedHTML

// Decision 7: every class and id the kit writes itself, the one file a `cui-` literal may stand in
// (SourceRulesTests). The parts read `Kit`; a site cannot, as it is internal. `TypeStyle` and `Scheme` are the
// vocabulary a page puts on its own elements, public.

/// The site set's classes and the ids the kit names by itself (ciderui's components/site/*/*.css).
enum Kit {
  static let accordionItem: Class = "cui-accordion-item"
  static let accordionTitle: Class = "cui-accordion-title"
  static let accordionAnswer: Class = "cui-accordion-answer"
  static let btn: Class = "cui-btn"
  static let btnFullWidth: Class = "cui-btn-full-width"
  static let dl: Class = "cui-dl"
  static let field: Class = "cui-field"
  static let fieldInput: Class = "cui-field-input"
  static let fieldLabel: Class = "cui-field-label"
  static let fieldPrefix: Class = "cui-field-prefix"
  static let fieldHelp: Class = "cui-field-help"
  static let fieldError: Class = "cui-field-error"
  static let footer: Class = "cui-footer"
  static let footerContent: Class = "cui-footer-content"
  static let footerLegal: Class = "cui-footer-legal"
  static let footerCopyright: Class = "cui-footer-copyright"
  static let globalNav: Class = "cui-globalnav"
  static let globalNavContent: Class = "cui-globalnav-content"
  static let globalNavList: Class = "cui-globalnav-list"
  static let globalNavWordmark: Class = "cui-globalnav-wordmark"
  static let globalNavClose: Class = "cui-globalnav-close"
  static let globalNavLink: Class = "cui-globalnav-link"
  static let globalNavOpen: Class = "cui-globalnav-open"
  static let link: Class = "cui-link"
  static let message: Class = "cui-message"
  static let option: Class = "cui-option"
  static let optionInput: Class = "cui-option-input"
  static let optionLabel: Class = "cui-option-label"
  static let optionTitle: Class = "cui-option-title"
  static let optionDetail: Class = "cui-option-detail"
  static let prose: Class = "cui-prose"
  static let ribbon: Class = "cui-ribbon"
  static let ribbonContent: Class = "cui-ribbon-content"
  static let skip: Class = "cui-skip"

  /// Every class above, which a test holds to ciderui's stylesheets.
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

  /// Whether `name` is in the kit's namespace and not the vocabulary a page may write (`TypeStyle`, `Scheme`).
  static func isKits(_ name: Class) -> Bool {
    name.name.hasPrefix("cui-") && !TypeStyle.allCases.map(\.class).contains(name)
      && !Scheme.allCases.map(\.class).contains(name)
  }

  /// A page has one global nav, so its menu's id is the kit's.
  static let globalNavMenu: ID = "cui-globalnav-menu"

  /// The hidden form a global nav's POST link submits, by the link's place counted from 1.
  static func globalNavPost(_ place: Int) -> ID {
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
  /// Traps on a class of the kit's among the page's (ciderui's rule, which thtml's analyzer holds in Go): a part writes
  /// its own classes, so a page's `cui-` class would be a second way, or one no stylesheet defines. The public
  /// vocabulary a page puts on its own elements, `TypeStyle` and `Scheme`, passes (decision 7).
  func requirePageClasses(_ classes: [Class], _ part: String) {
    for name in classes {
      require(
        !Kit.isKits(name),
        "\(part) class \"\(name.name)\": a cui- class is the kit's, written by its parts: give a class of the page's own, or TypeStyle's or Scheme's"
      )
    }
  }
}

/// The type ladder (ciderui's type.css), a rung a page puts on its own text, on any element: its number is a size, not
/// a heading's level (ciderui decision 72). `H2(class: [TypeStyle.eyebrow.class])`.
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

/// A color scheme set on any element (ciderui rule 11): `dark` darkens it and all inside, `light` inside a dark one
/// lightens it again. `Section(class: [Scheme.dark.class], children: …)`.
public enum Scheme: CaseIterable, Sendable {
  case dark
  case light

  public var `class`: Class {
    Kit.schemeClass(self)
  }
}
