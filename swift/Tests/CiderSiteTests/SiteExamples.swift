import CiderIcons
import CiderKit
import ExampleSupport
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

private func buy(variant: PillButton.Variant? = nil, size: PillButton.Size? = nil) -> PillButton {
  PillButton(label: "Buy", action: .link("#buy"), variant: variant, size: size)
}

private func nav(_ last: GlobalNav.Link) -> GlobalNav {
  GlobalNav(
    wordmark: "Cider", home: "/", link: GlobalNav.Link(label: "Store", action: .link("/store")),
    otherLinks: [
      GlobalNav.Link(label: "Laptops", action: .link("/laptops")),
      GlobalNav.Link(label: "Tablets", action: .link("/tablets")), last,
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
        Accordion.Item(
          title: "How long does delivery take?",
          children: [P(children: ["Add your address at checkout to see a delivery date."])]),
        Accordion.Item(
          title: "Can I collect my order in person?",
          children: [P(children: ["Yes. Pick a store when you check out."])]),
      ])
    ]
  },
  SiteExample(part: "btn", id: "default") { [buy()] },
  SiteExample(part: "btn", id: "full-width") {
    [PillButton(label: "Buy", action: .link("#buy"), fullWidth: true)]
  },
  SiteExample(part: "btn", id: "full-width-button") {
    [PillButton(label: "Buy", action: .button(), fullWidth: true)]
  },
  SiteExample(part: "btn", id: "icon") {
    [PillButton(label: "Added", action: .button(), icon: Lucide.check())]
  },
  SiteExample(part: "btn", id: "sizes") { [buy(), buy(size: .large)] },
  SiteExample(part: "btn", id: "variants") {
    [buy(), buy(variant: .secondary), buy(variant: .secondaryNeutral)]
  },
  SiteExample(part: "btn", id: "disabled") {
    [
      PillButton(label: "Buy", action: .button(disabled: true)),
      PillButton(label: "Buy", action: .button(disabled: true), variant: .secondary),
    ]
  },
  SiteExample(part: "btn", id: "dark") {
    [
      Section(
        class: [Scheme.dark.class],
        children: [
          PillButton(label: "Learn more", action: .link("#learn"), size: .large),
          buy(variant: .secondary, size: .large),
        ])
    ]
  },
  SiteExample(part: "field", id: "field") {
    [TextField(name: "email", type: .email, label: "Email", autocomplete: "email")]
  },
  SiteExample(part: "field", id: "filled") {
    [
      TextField(
        name: "zip", type: .text, label: "ZIP Code", value: "10001", autocomplete: "postal-code")
    ]
  },
  SiteExample(part: "field", id: "error") {
    [
      TextField(
        name: "recipient", type: .email, label: "Recipient Email Address", autocomplete: "email",
        validity: .error("Please enter a valid email address."))
    ]
  },
  SiteExample(part: "field", id: "disabled") {
    [
      TextField(
        name: "sender", type: .text, label: "Sender Name", autocomplete: "name", disabled: true)
    ]
  },
  SiteExample(part: "field", id: "prefix") {
    [TextField(name: "amount", type: .text, label: "Other Amount", prefix: "$")]
  },
  SiteExample(part: "field", id: "help") {
    [
      TextField(
        name: "account", type: .email, label: "Account Email", autocomplete: "email",
        help: "The same one you use in the app.")
    ]
  },
  SiteExample(part: "footer", id: "footer") {
    [GlobalFooter(copyright: "Example Inc.", href: "/company/")]
  },
  SiteExample(part: "globalnav", id: "globalnav") {
    [nav(GlobalNav.Link(label: "Support", action: .link("/support")))]
  },
  SiteExample(part: "globalnav", id: "post") {
    [nav(GlobalNav.Link(label: "Sign Out", action: .post("/signout")))]
  },
  SiteExample(part: "option", id: "option") {
    [
      OptionGroup(
        name: "storage", value: nil, options: [OptionGroup.Option(value: "256", title: "256GB")])
    ]
  },
  SiteExample(part: "option", id: "checked") {
    [
      OptionGroup(
        name: "model", value: "pro",
        options: [
          OptionGroup.Option(value: "pro", title: "Cider Phone 3", detail: "6.3-inch display")
        ])
    ]
  },
  SiteExample(part: "link", id: "inline") {
    [
      P(children: [
        "Read the ", TextLink(href: "#guide", children: ["guide"]), " first.",
      ])
    ]
  },
  SiteExample(part: "message", id: "message") {
    [
      Div(
        class: ["max-w-[460px]"],
        children: [
          Message(content: .line(["We sent a code to 0912 345 678."])),
          Message(content: .line(["That code has expired. Ask for a new one."]), error: true),
          Message(content: .line([])),
        ])
    ]
  },
  SiteExample(part: "dl", id: "dl") {
    [
      DescriptionList(
        items: [
          DescriptionList.Item(term: "Order", details: ["W123456789"]),
          DescriptionList.Item(term: "Placed", details: ["12 November 2026"]),
          DescriptionList.Item(term: "Paid With", details: ["Visa ending in 4242"]),
          DescriptionList.Item(term: "Receipt", details: ["receipts@example.com"]),
        ], class: ["max-w-[692px]"])
    ]
  },
  SiteExample(part: "prose", id: "prose") { try proseInside("prose") },
  SiteExample(part: "prose", id: "code") { try proseInside("code") },
  SiteExample(part: "skip", id: "skip") {
    [
      Skip(label: "Skip to Content", site: CallSite(fileID: #fileID, line: #line)),
      Main(id: "main", tabindex: -1, children: ["The page"]),
    ]
  },
  SiteExample(part: "ribbon", id: "ribbon") {
    [
      Ribbon(children: [
        "Pre-order Cider Phone Fold now. Already have one saved for pre-order? ",
        TextLink(href: "#checkout", children: ["Check out now"]),
      ])
    ]
  },
]
