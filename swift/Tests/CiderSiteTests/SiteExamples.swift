import CiderIcons
import Foundation
import Testing
@_spi(Raw) import TypedHTML

@testable import CiderSite

/// One of ciderui's example files and what the Swift parts write for it, given the inputs ciderui's Go test gives its
/// part (go/site/*_test.go, `example.Check`).
struct SiteExample: Sendable, CustomTestStringConvertible {
  let part: String
  let id: String
  /// The page's nodes, written one after another.
  let nodes: @Sendable () throws -> [any Flow]

  var path: String {
    "components/site/\(part)/examples/\(id).html"
  }

  var testDescription: String {
    "\(part)/\(id)"
  }
}

/// The nodes with each part the page check cannot see inside (decision 6) replaced by what it writes, so a test checks
/// all of an example's markup.
func walkable(_ nodes: [any Flow]) -> [any Flow] {
  nodes.flatMap { node -> [any Flow] in
    if let field = node as? Field { return field.pieces }
    if let nav = node as? GlobalNav { return nav.pieces }
    if let list = node as? SiteDl { return list.pieces }
    return [node]
  }
}

private func buy(variant: BtnVariant? = nil, size: BtnSize? = nil) -> Btn<A> {
  Btn(label: "Buy", action: .link("#buy"), variant: variant, size: size)
}

private func nav(_ last: GlobalNavLink) -> GlobalNav {
  GlobalNav(
    wordmark: "Cider", home: "/", link: GlobalNavLink(label: "Store", action: .link("/store")),
    otherLinks: [
      GlobalNavLink(label: "Laptops", action: .link("/laptops")),
      GlobalNavLink(label: "Tablets", action: .link("/tablets")), last,
    ], ariaLabel: "Global", skipLabel: "Skip to Content", openAriaLabel: "Menu",
    closeAriaLabel: "Close")
}

/// The inside of a prose example, the markdown's HTML a site passes as `Raw`, as ciderui's test reads it.
private func proseInside(_ example: String) throws -> [any Flow] {
  let file = trimmed(try ciderUIFile("components/site/prose/examples/\(example).html"))
  let inner = String(file.dropFirst(#"<div class="cui-prose">"#.count).dropLast("</div>".count))
  return [Prose(children: [Raw(reason: "markdown's HTML, the example's own", html: inner)])]
}

/// Every example ciderui's Go tests render, in their order (go/site's accordion, btn, field, footer, globalnav, option,
/// parts and ribbon tests).
let siteExamples: [SiteExample] = [
  SiteExample(part: "accordion", id: "accordion") {
    [
      Accordion(items: [
        AccordionItem(
          title: "How long does delivery take?",
          children: [P(children: [Text("Add your address at checkout to see a delivery date.")])]),
        AccordionItem(
          title: "Can I collect my order in person?",
          children: [P(children: [Text("Yes. Pick a store when you check out.")])]),
      ])
    ]
  },
  SiteExample(part: "btn", id: "default") { [buy()] },
  SiteExample(part: "btn", id: "full-width") {
    [Btn(label: "Buy", action: .link("#buy"), fullWidth: true)]
  },
  SiteExample(part: "btn", id: "full-width-button") {
    [Btn(label: "Buy", action: .button(), fullWidth: true)]
  },
  SiteExample(part: "btn", id: "icon") {
    [Btn(label: "Added", action: .button(), icon: Lucide.check)]
  },
  SiteExample(part: "btn", id: "sizes") { [buy(), buy(size: .large)] },
  SiteExample(part: "btn", id: "variants") {
    [buy(), buy(variant: .secondary), buy(variant: .secondaryNeutral)]
  },
  SiteExample(part: "btn", id: "disabled") {
    [
      Btn(label: "Buy", action: .button(disabled: true)),
      Btn(label: "Buy", action: .button(disabled: true), variant: .secondary),
    ]
  },
  SiteExample(part: "btn", id: "dark") {
    [
      Section(
        class: [Scheme.dark.class],
        children: [
          Btn(label: "Learn more", action: .link("#learn"), size: .large),
          buy(variant: .secondary, size: .large),
        ])
    ]
  },
  SiteExample(part: "field", id: "field") {
    [Field(name: "email", type: .email, label: "Email", autocomplete: "email")]
  },
  SiteExample(part: "field", id: "filled") {
    [
      Field(
        name: "zip", type: .text, label: "ZIP Code", value: "10001", autocomplete: "postal-code")
    ]
  },
  SiteExample(part: "field", id: "error") {
    [
      Field(
        name: "recipient", type: .email, label: "Recipient Email Address", autocomplete: "email",
        validity: .error("Please enter a valid email address."))
    ]
  },
  SiteExample(part: "field", id: "disabled") {
    [Field(name: "sender", type: .text, label: "Sender Name", autocomplete: "name", disabled: true)]
  },
  SiteExample(part: "field", id: "prefix") {
    [Field(name: "amount", type: .text, label: "Other Amount", prefix: "$")]
  },
  SiteExample(part: "field", id: "help") {
    [
      Field(
        name: "account", type: .email, label: "Account Email", autocomplete: "email",
        help: "The same one you use in the app.")
    ]
  },
  SiteExample(part: "footer", id: "footer") {
    [SiteFooter(copyright: "Example Inc.", href: "/company/")]
  },
  SiteExample(part: "globalnav", id: "globalnav") {
    [nav(GlobalNavLink(label: "Support", action: .link("/support")))]
  },
  SiteExample(part: "globalnav", id: "post") {
    [nav(GlobalNavLink(label: "Sign Out", action: .post("/signout")))]
  },
  SiteExample(part: "option", id: "option") {
    [OptionGroup(name: "storage", value: nil, options: [SiteOption(value: "256", title: "256GB")])]
  },
  SiteExample(part: "option", id: "checked") {
    [
      OptionGroup(
        name: "model", value: "pro",
        options: [SiteOption(value: "pro", title: "Cider Phone 3", detail: "6.3-inch display")])
    ]
  },
  SiteExample(part: "link", id: "inline") {
    [
      P(children: [
        Text("Read the "), SiteLink(href: "#guide", children: [Text("guide")]), Text(" first."),
      ])
    ]
  },
  SiteExample(part: "message", id: "message") {
    [
      Div(
        class: ["max-w-[460px]"],
        children: [
          Message(content: .line([Text("We sent a code to 0912 345 678.")])),
          Message(content: .line([Text("That code has expired. Ask for a new one.")]), error: true),
          Message(content: .line([])),
        ])
    ]
  },
  SiteExample(part: "dl", id: "dl") {
    [
      SiteDl(
        items: [
          DlItem(term: "Order", details: [Text("W123456789")]),
          DlItem(term: "Placed", details: [Text("12 November 2026")]),
          DlItem(term: "Paid With", details: [Text("Visa ending in 4242")]),
          DlItem(term: "Receipt", details: [Text("receipts@example.com")]),
        ], class: ["max-w-[692px]"])
    ]
  },
  SiteExample(part: "prose", id: "prose") { try proseInside("prose") },
  SiteExample(part: "prose", id: "code") { try proseInside("code") },
  SiteExample(part: "skip", id: "skip") {
    [
      Skip(label: "Skip to Content", site: CallSite(fileID: #fileID, line: #line)),
      Main(id: "main", tabindex: -1, children: [Text("The page")]),
    ]
  },
  SiteExample(part: "ribbon", id: "ribbon") {
    [
      Ribbon(children: [
        Text("Pre-order Cider Phone Fold now. Already have one saved for pre-order? "),
        SiteLink(href: "#checkout", children: [Text("Check out now")]),
      ])
    ]
  },
]
