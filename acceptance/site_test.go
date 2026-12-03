package acceptance

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/at-least/ciderui/go/site"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func TestSitePageRendersDocumentWithSiteStylesheetAndChecksMarkup(t *testing.T) {
	doc := site.Page{
		Lang:  "zh-Hant",
		Title: "Store",
		Head:  h.Link(h.Rel("stylesheet"), h.Href("/store.css")),
		Children: g.Group{
			site.GlobalNav{
				Wordmark:       "Cider",
				Home:           "/",
				Links:          []site.GlobalNavLink{{Label: "Products", Href: "/products", Post: false}},
				AriaLabel:      "Global",
				SkipLabel:      "Skip to content",
				OpenAriaLabel:  "Open menu",
				CloseAriaLabel: "Close menu",
			},
			h.Main(h.ID("main"), h.TabIndex("-1"), h.P(g.Text("Welcome"))),
			site.Footer{Copyright: g.Text("Copyright 2026 Example Inc.")},
		},
	}
	got, err := renderHTML(doc)
	if err != nil {
		t.Fatalf("site.Page.Render: %v", err)
	}
	sheetAt := strings.Index(got, `href="`+ciderui.SiteStylesheet()+`"`)
	ownAt := strings.Index(got, `href="/store.css"`)
	if sheetAt < 0 || ownAt <= sheetAt || !strings.Contains(got, `<html lang="zh-Hant">`) || !strings.Contains(got, `<title>Store</title>`) {
		t.Errorf("site.Page = %q, want lang zh-Hant, title Store, and %s before /store.css", got, ciderui.SiteStylesheet())
	}
	if problems := ciderui.CheckMarkup(got); len(problems) > 0 {
		t.Errorf("CheckMarkup(site.Page) = %q, want nil", problems)
	}

	broken := site.Page{
		Lang:     "en",
		Title:    "Broken",
		Head:     nil,
		Children: h.A(h.Href("#missing"), g.Text("Jump")),
	}
	gotPanic, panicked, err := renderPanic(broken)
	if err != nil {
		t.Fatalf("site.Page(broken #missing).Render: %v", err)
	}
	if !panicked || !strings.Contains(gotPanic, `this page has no id "missing"`) {
		t.Errorf("site.Page(broken #missing) = (%q, panicked=%v), want panic containing CheckMarkup missing-id message", gotPanic, panicked)
	}
}

func TestSiteGlobalNavRendersSkipLinkMenuAndPostForms(t *testing.T) {
	nav := site.GlobalNav{
		Wordmark: "Cider",
		Home:     "/",
		Links: []site.GlobalNavLink{
			{Label: "Store", Href: "/store", Post: false},
			{Label: "Sign Out", Href: "/signout", Post: true},
		},
		AriaLabel:      "Global",
		SkipLabel:      "Skip to content",
		OpenAriaLabel:  "Menu",
		CloseAriaLabel: "Close",
	}
	got, err := renderHTML(nav)
	if err != nil {
		t.Fatalf("site.GlobalNav.Render: %v", err)
	}
	for _, want := range []string{
		`<a class="cui-btn cui-skip" href="#main">Skip to content</a>`,
		`id="` + site.GlobalNavMenuID + `"`,
		`<a class="cui-globalnav-link" href="/store">Store</a>`,
		`<button class="cui-globalnav-link" type="submit" form="cui-globalnav-post-2">Sign Out</button>`,
		`<form id="cui-globalnav-post-2" action="/signout" method="post" hidden></form>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("site.GlobalNav = %q, missing %q", got, want)
		}
	}
}

func TestSiteFooterAndRibbonRenderContentAndRefuseMissingCopyright(t *testing.T) {
	footer, err := renderHTML(site.Footer{Copyright: g.Text("Example Inc.")})
	if err != nil {
		t.Fatalf("site.Footer.Render: %v", err)
	}
	if !strings.Contains(footer, `<p class="cui-footer-copyright">Example Inc.</p>`) {
		t.Errorf("site.Footer = %q, want cui-footer-copyright with Example Inc.", footer)
	}
	gotPanic, panicked, err := renderPanic(site.Footer{Copyright: nil})
	if err != nil {
		t.Fatalf("site.Footer{Copyright: nil}.Render: %v", err)
	}
	if want := "site.Footer needs a Copyright"; !panicked || gotPanic != want {
		t.Errorf("site.Footer{Copyright: nil} = (%q, panicked=%v), want (%q, panicked=true)", gotPanic, panicked, want)
	}

	ribbon, err := renderHTML(site.Ribbon{Children: h.P(g.Text("Free shipping."))})
	if err != nil {
		t.Fatalf("site.Ribbon.Render: %v", err)
	}
	wantRibbon := `<div class="cui-ribbon"><div class="cui-ribbon-content"><p>Free shipping.</p></div></div>`
	if ribbon != wantRibbon {
		t.Errorf("site.Ribbon = %q, want %q", ribbon, wantRibbon)
	}
}

func TestSiteBtnRendersLinksButtonsVariantsAndRefusesSubmitLink(t *testing.T) {
	linkBtn, err := renderHTML(site.Btn{
		Href:      "/buy",
		Label:     "Buy",
		Icon:      lucide.Check,
		Submit:    false,
		Variant:   site.BtnVariantSecondary,
		Size:      site.BtnSizeLarge,
		FullWidth: true,
		Attrs:     h.Aria("current", "page"),
		Class:     "mt-2",
	})
	if err != nil {
		t.Fatalf("site.Btn(link).Render: %v", err)
	}
	for _, want := range []string{`<a class="cui-btn cui-btn-full-width mt-2"`, `data-variant="secondary"`, `data-size="lg"`, `href="/buy"`, `aria-current="page"`, `</svg>Buy</a>`} {
		if !strings.Contains(linkBtn, want) {
			t.Errorf("site.Btn(link) = %q, missing %q", linkBtn, want)
		}
	}

	submitBtn, err := renderHTML(site.Btn{
		Href:      "",
		Label:     "Place Order",
		Icon:      nil,
		Submit:    true,
		Variant:   site.BtnVariantPrimary,
		Size:      site.BtnSizeMedium,
		FullWidth: false,
		Attrs:     nil,
		Class:     "",
	})
	if err != nil {
		t.Fatalf("site.Btn(submit).Render: %v", err)
	}
	wantSubmit := `<button class="cui-btn" type="submit">Place Order</button>`
	if submitBtn != wantSubmit {
		t.Errorf("site.Btn(submit) = %q, want %q", submitBtn, wantSubmit)
	}

	gotPanic, panicked, err := renderPanic(site.Btn{
		Href:      "/buy",
		Label:     "Buy",
		Icon:      nil,
		Submit:    true,
		Variant:   site.BtnVariantPrimary,
		Size:      site.BtnSizeMedium,
		FullWidth: false,
		Attrs:     nil,
		Class:     "",
	})
	if err != nil {
		t.Fatalf("site.Btn(Href+Submit).Render: %v", err)
	}
	if want := "site.Btn has an Href and Submit: a link sends no form"; !panicked || gotPanic != want {
		t.Errorf("site.Btn(Href+Submit) = (%q, panicked=%v), want (%q, panicked=true)", gotPanic, panicked, want)
	}
}

func TestSiteAccordionRendersItemsAndRefusesBlankQuestion(t *testing.T) {
	got, err := renderHTML(site.Accordion{
		Items: []site.AccordionItem{{Question: "When does it ship?", Children: h.P(g.Text("Within one business day."))}},
	})
	if err != nil {
		t.Fatalf("site.Accordion.Render: %v", err)
	}
	for _, want := range []string{`<details class="cui-accordion-item">`, `<summary class="cui-accordion-question">When does it ship?<svg`, `<div class="cui-accordion-answer"><p>Within one business day.</p></div>`} {
		if !strings.Contains(got, want) {
			t.Errorf("site.Accordion = %q, missing %q", got, want)
		}
	}
	gotPanic, panicked, err := renderPanic(site.Accordion{Items: []site.AccordionItem{{Question: "", Children: nil}}})
	if err != nil {
		t.Fatalf("site.Accordion(blank Question).Render: %v", err)
	}
	if want := "site.Accordion.Items[0] needs a Question"; !panicked || gotPanic != want {
		t.Errorf("site.Accordion(blank Question) = (%q, panicked=%v), want (%q, panicked=true)", gotPanic, panicked, want)
	}

	emptyPanic, emptyPanicked, err := renderPanic(site.Accordion{Items: nil})
	if err != nil {
		t.Fatalf("site.Accordion{Items: nil}.Render: %v", err)
	}
	if want := "site.Accordion needs Items"; !emptyPanicked || emptyPanic != want {
		t.Errorf("site.Accordion{Items: nil} = (%q, panicked=%v), want (%q, panicked=true)", emptyPanic, emptyPanicked, want)
	}
}

func TestSiteFieldAndOptionWireAccessibilityAndCheckedState(t *testing.T) {
	field, err := renderHTML(site.Field{
		Type:         site.FieldTypeEmail,
		Name:         "email",
		Label:        "Email",
		Autocomplete: "email",
		Value:        "bad",
		Error:        "Enter an email address.",
		Invalid:      false,
		Help:         "Receipts go here.",
		Prefix:       "@",
		Attrs:        h.Required(),
	})
	if err != nil {
		t.Fatalf("site.Field.Render: %v", err)
	}
	for _, want := range []string{
		`type="email"`,
		`aria-invalid="true"`,
		`aria-describedby="email-prefix email-help email-error"`,
		`<span class="cui-field-prefix" id="email-prefix">@</span>`,
		`<p class="cui-field-help" id="email-help">Receipts go here.</p>`,
		`<p class="cui-field-error" id="email-error">`,
	} {
		if !strings.Contains(field, want) {
			t.Errorf("site.Field = %q, missing %q", field, want)
		}
	}

	opt, err := renderHTML(site.Option{
		Name:    "plan",
		Value:   "pro",
		Title:   "Pro",
		Detail:  "$20 / month",
		Checked: true,
		Attrs:   nil,
	})
	if err != nil {
		t.Fatalf("site.Option.Render: %v", err)
	}
	for _, want := range []string{
		`<input class="cui-option-input" type="radio" id="plan-pro" name="plan" value="pro" checked>`,
		`<label class="cui-option-label" for="plan-pro">`,
		`<span class="cui-option-detail">$20 / month</span>`,
	} {
		if !strings.Contains(opt, want) {
			t.Errorf("site.Option = %q, missing %q", opt, want)
		}
	}
}
