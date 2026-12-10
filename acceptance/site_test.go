package acceptance

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/at-least/ciderui/go/site"
	"github.com/newlix/thtml"
)

func words(text string) []thtml.Phrasing { return []thtml.Phrasing{thtml.Text(text)} }

func para(text string) thtml.P { return thtml.P{Children: words(text)} }

func flow(nodes ...thtml.Flow) []thtml.Flow { return nodes }

func TestSitePageRendersDocumentWithSiteStylesheetAndChecksMarkup(t *testing.T) {
	doc := site.Page{
		Lang:  "zh-Hant",
		Title: "Store",
		Head:  []thtml.Metadata{thtml.Link{Rel: []thtml.Rel{thtml.RelStylesheet}, Href: "/store.css"}},
		Children: []thtml.Flow{
			site.GlobalNav{
				Wordmark:       "Cider",
				Home:           "/",
				Links:          []site.GlobalNavLink{{Label: "Products", Href: "/products", Post: false}},
				AriaLabel:      "Global",
				SkipLabel:      "Skip to content",
				OpenAriaLabel:  "Open menu",
				CloseAriaLabel: "Close menu",
			},
			thtml.Main{ID: "main", Tabindex: new(-1), Children: flow(para("Welcome"))},
			site.Footer{Copyright: "Copyright 2026 Example Inc.", Href: ""},
		},
	}
	got, err := renderHTML(doc)
	if err != nil {
		t.Fatalf("site.Page.Render: %v", err)
	}
	sheetAt := strings.Index(got, `href="`+string(ciderui.SiteStylesheet())+`"`)
	ownAt := strings.Index(got, `href="/store.css"`)
	if sheetAt < 0 || ownAt <= sheetAt || !strings.Contains(got, `<html lang="zh-Hant">`) || !strings.Contains(got, `<title>Store</title>`) {
		t.Errorf("site.Page = %q, want lang zh-Hant, title Store, and %s before /store.css", got, ciderui.SiteStylesheet())
	}
	if problems := ciderui.CheckMarkup(got); len(problems) > 0 {
		t.Errorf("CheckMarkup(site.Page) = %q, want nil", problems)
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
		`<a href="#main" class="cui-btn cui-skip">Skip to content</a>`,
		`id="cui-globalnav-menu"`,
		`<a href="/store" class="cui-globalnav-link">Store</a>`,
		`<button form="cui-globalnav-post-2" type="submit" class="cui-globalnav-link">Sign Out</button>`,
		`<form action="/signout" method="post" hidden="hidden" id="cui-globalnav-post-2"></form>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("site.GlobalNav = %q, missing %q", got, want)
		}
	}
}

func TestSiteFooterAndRibbonRenderContentAndRefuseMissingCopyright(t *testing.T) {
	footer, err := renderHTML(site.Footer{Copyright: "Example Inc.", Href: ""})
	if err != nil {
		t.Fatalf("site.Footer.Render: %v", err)
	}
	if !strings.Contains(footer, `<p class="cui-footer-copyright">Example Inc.</p>`) {
		t.Errorf("site.Footer = %q, want cui-footer-copyright with Example Inc.", footer)
	}
	gotPanic, panicked, err := renderPanic(site.Footer{Copyright: "", Href: ""})
	if err != nil {
		t.Fatalf("site.Footer{Copyright: \"\"}.Render: %v", err)
	}
	if want := "site.Footer needs a Copyright"; !panicked || gotPanic != want {
		t.Errorf("site.Footer{Copyright: \"\"} = (%q, panicked=%v), want (%q, panicked=true)", gotPanic, panicked, want)
	}

	ribbon, err := renderHTML(site.Ribbon{Children: words("Free shipping.")})
	if err != nil {
		t.Fatalf("site.Ribbon.Render: %v", err)
	}
	wantRibbon := `<div class="cui-ribbon"><div class="cui-ribbon-content"><p>Free shipping.</p></div></div>`
	if ribbon != wantRibbon {
		t.Errorf("site.Ribbon = %q, want %q", ribbon, wantRibbon)
	}
}

func TestSiteBtnRendersLinksButtonsAndVariantsOnThePagesElement(t *testing.T) {
	linkBtn, err := renderHTML(site.Btn[thtml.A]{
		Element:   thtml.A{Href: "/buy", Class: []thtml.Class{"mt-2"}, ARIA: thtml.ARIA{Current: thtml.AriaCurrentPage}},
		Label:     "Buy",
		Icon:      lucide.Check,
		Variant:   site.BtnVariantSecondary,
		Size:      site.BtnSizeLarge,
		FullWidth: true,
	})
	if err != nil {
		t.Fatalf("site.Btn(link).Render: %v", err)
	}
	for _, want := range []string{`class="cui-btn cui-btn-full-width mt-2"`, `data-size="lg"`, `data-variant="secondary"`, `href="/buy"`, `aria-current="page"`, `</svg>Buy</a>`} {
		if !strings.Contains(linkBtn, want) {
			t.Errorf("site.Btn(link) = %q, missing %q", linkBtn, want)
		}
	}

	submitBtn, err := renderHTML(site.Btn[thtml.Button]{
		Element:   thtml.Button{Type: thtml.ButtonTypeSubmit},
		Label:     "Place Order",
		Icon:      nil,
		Variant:   site.BtnVariantPrimary,
		Size:      site.BtnSizeMedium,
		FullWidth: false,
	})
	if err != nil {
		t.Fatalf("site.Btn(submit).Render: %v", err)
	}
	wantSubmit := `<button type="submit" class="cui-btn">Place Order</button>`
	if submitBtn != wantSubmit {
		t.Errorf("site.Btn(submit) = %q, want %q", submitBtn, wantSubmit)
	}
}

func TestSiteBtnRefusesWhatItWritesItselfOnThePagesElement(t *testing.T) {
	cases := []refused{
		{"a button whose element has children", site.Btn[thtml.Button]{Element: builtApart(thtml.Button{Children: words("Buy")}), Label: "Buy", Icon: nil, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium, FullWidth: false}, "site.Btn writes its Element's Children itself: leave Children out, and set what the part's own fields offer"},
		{"a link whose element has children", site.Btn[thtml.A]{Element: builtApart(thtml.A{Href: "/buy", Children: words("Buy")}), Label: "Buy", Icon: nil, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium, FullWidth: false}, "site.Btn writes its Element's Children itself: leave Children out, and set what the part's own fields offer"},
		{"a link whose element writes data-variant", site.Btn[thtml.A]{Element: thtml.A{Href: "/buy", Dataset: thtml.Dataset{"variant": "x"}}, Label: "Buy", Icon: nil, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium, FullWidth: false}, "site.Btn writes data-variant itself: leave it out of Dataset"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, panicked, err := renderPanic(tc.node)
			if err != nil {
				t.Fatalf("%s.Render: %v", tc.name, err)
			}
			if !panicked || got != tc.want {
				t.Errorf("%s = (%q, panicked=%v), want (%q, panicked=true)", tc.name, got, panicked, tc.want)
			}
		})
	}
}

func TestSiteAccordionRendersItems(t *testing.T) {
	got, err := renderHTML(site.Accordion{
		Items: []site.AccordionItem{{Title: "When does it ship?", Children: flow(para("Within one business day."))}},
	})
	if err != nil {
		t.Fatalf("site.Accordion.Render: %v", err)
	}
	for _, want := range []string{`<details class="cui-accordion-item">`, `<summary class="cui-accordion-title">When does it ship?<svg viewBox="0 0 17 8.85" width="17" height="17" aria-hidden="true">`, `<div class="cui-accordion-answer"><p>Within one business day.</p></div>`} {
		if !strings.Contains(got, want) {
			t.Errorf("site.Accordion = %q, missing %q", got, want)
		}
	}
	if wantPrefix, wantSuffix := `<details class="cui-accordion-item">`, `</div></details>`; !strings.HasPrefix(got, wantPrefix) || !strings.HasSuffix(got, wantSuffix) {
		t.Errorf("site.Accordion = %q, want its item alone, from %q to %q", got, wantPrefix, wantSuffix)
	}
}

// an error present when the page loads is announced only as an alert: a status announces changes
func TestMessagesAreAnAlertOnErrorAndAStatusOtherwise(t *testing.T) {
	for _, tc := range []struct {
		name string
		node thtml.Node
		want string
	}{
		{"site.Message", site.Message[thtml.P]{Element: para("Sent."), Error: false}, `<p class="cui-message" role="status">Sent.</p>`},
		{"site.Message of an error", site.Message[thtml.P]{Element: para("Expired."), Error: true}, `<p class="cui-message" role="alert" data-state="error">Expired.</p>`},
		{"site.Message of blocks and an error", site.Message[thtml.Div]{Element: thtml.Div{Children: flow(para("Expired."))}, Error: true}, `<div class="cui-message" role="alert" data-state="error"><p>Expired.</p></div>`},
		{"console.ConsoleMessage of a line and an error", console.ConsoleMessage[thtml.P]{Element: para("Not saved."), Error: true}, `<p class="cui-console-message" role="alert" data-state="error">Not saved.</p>`},
		{"console.ConsoleMessage", console.ConsoleMessage[thtml.Div]{Element: thtml.Div{Children: flow(para("Saved."))}, Error: false}, `<div class="cui-console-message" role="status"><p>Saved.</p></div>`},
		{"console.ConsoleMessage of an error", console.ConsoleMessage[thtml.Div]{Element: thtml.Div{Children: flow(para("Not saved."))}, Error: true}, `<div class="cui-console-message" role="alert" data-state="error"><p>Not saved.</p></div>`},
	} {
		got, err := renderHTML(tc.node)
		if err != nil {
			t.Fatalf("%s.Render: %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestSiteFieldWiresItsMessagesToItsInput(t *testing.T) {
	field, err := renderHTML(site.Field{
		Type:    site.FieldTypeEmail,
		Input:   thtml.Input{Name: "email", Autocomplete: []thtml.Autocomplete{thtml.AutocompleteEmail}, Value: new("bad"), Required: true},
		Label:   "Email",
		Error:   "Enter an email address.",
		Invalid: false,
		Help:    "Receipts go here.",
		Prefix:  "@",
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
		`<p class="cui-field-error" id="email-error"><svg viewBox="0 0 1171 995" width="1.171em" height="0.995em" aria-hidden="true">`,
		`</svg>Enter an email address.</p>`,
	} {
		if !strings.Contains(field, want) {
			t.Errorf("site.Field = %q, missing %q", field, want)
		}
	}
}

// a browser reads <meta charset> before the title and scales the page by the viewport
func TestSitePageWritesTheDocumentAroundItsParts(t *testing.T) {
	got, err := renderHTML(site.Page{Lang: "en", Title: "Home", Head: nil, Children: nil})
	if err != nil {
		t.Fatalf("site.Page.Render: %v", err)
	}
	want := `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Home</title><link href="` + string(ciderui.SiteStylesheet()) + `" rel="stylesheet"></head><body></body></html>`
	if got != want {
		t.Errorf("site.Page = %q, want %q", got, want)
	}
}

type refused struct {
	name string
	node thtml.Node
	want string
}

func TestSitePartsRefuseABlankRequiredField(t *testing.T) {
	nav := func(change func(*site.GlobalNav)) site.GlobalNav {
		shown := site.GlobalNav{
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
		change(&shown)
		return shown
	}
	cases := []refused{
		{"a nav with no Home", nav(func(shown *site.GlobalNav) { shown.Home = "" }), "site.GlobalNav needs a Home"},
		{"a nav with no Wordmark", nav(func(shown *site.GlobalNav) { shown.Wordmark = "" }), "site.GlobalNav needs a Wordmark"},
		{"a nav with no SkipLabel", nav(func(shown *site.GlobalNav) { shown.SkipLabel = "" }), "site.GlobalNav needs a SkipLabel"},
		{"a nav with no OpenAriaLabel", nav(func(shown *site.GlobalNav) { shown.OpenAriaLabel = "" }), "site.GlobalNav needs an OpenAriaLabel"},
		{"a nav with no CloseAriaLabel", nav(func(shown *site.GlobalNav) { shown.CloseAriaLabel = "" }), "site.GlobalNav needs a CloseAriaLabel"},
		{"a nav whose second link has no Label", nav(func(shown *site.GlobalNav) { shown.Links[1].Label = "" }), "site.GlobalNav.Links[1] needs a Label"},
		{"a nav whose second link has no Href", nav(func(shown *site.GlobalNav) { shown.Links[1].Href = "" }), "site.GlobalNav.Links[1] needs an Href"},
		{"a field with no Label", site.Field{Type: site.FieldTypeText, Input: thtml.Input{Name: "q"}, Label: "", Error: "", Invalid: false, Help: "", Prefix: ""}, "site.Field needs a Label"},
		{"an option group with no Name", site.OptionGroup{Input: thtml.Input{}, Value: "", Options: []site.Option{{Value: "pro", Title: "Pro", Detail: ""}}}, "site.OptionGroup.Input needs a Name"},
		{"a page with no Lang", site.Page{Lang: "", Title: "Home", Head: nil, Children: nil}, "site.Page needs a Lang"},
		{"a nav with no Links", site.GlobalNav{Wordmark: "Cider", Home: "/", Links: nil, AriaLabel: "Global", SkipLabel: "Skip to content", OpenAriaLabel: "Menu", CloseAriaLabel: "Close"}, "site.GlobalNav needs Links"},
		{"a nav with no AriaLabel", site.GlobalNav{Wordmark: "Cider", Home: "/", Links: []site.GlobalNavLink{{Label: "Store", Href: "/store", Post: false}}, AriaLabel: "", SkipLabel: "Skip to content", OpenAriaLabel: "Menu", CloseAriaLabel: "Close"}, "site.GlobalNav needs an AriaLabel"},
		{"a button with no Label", site.Btn[thtml.Button]{Element: thtml.Button{}, Label: "", Icon: nil, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium, FullWidth: false}, "site.Btn needs a Label"},
		{"a field with no Name", site.Field{Type: site.FieldTypeText, Input: thtml.Input{}, Label: "Query", Error: "", Invalid: false, Help: "", Prefix: ""}, "site.Field.Input needs a Name"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, panicked, err := renderPanic(tc.node)
			if err != nil {
				t.Fatalf("%s.Render: %v", tc.name, err)
			}
			if !panicked || got != tc.want {
				t.Errorf("%s = (%q, panicked=%v), want (%q, panicked=true)", tc.name, got, panicked, tc.want)
			}
		})
	}
}

func TestPagesPanicWithEveryProblemCheckMarkupReports(t *testing.T) {
	cases := []refused{
		{"a site page with two classes the kit lacks", site.Page{Lang: "en", Title: "Broken", Head: nil, Children: flow(thtml.A{Href: "/a", Class: []thtml.Class{"cui-bnt"}, Children: words("Jump")}, thtml.A{Href: "/b", Class: []thtml.Class{"cui-lsit"}, Children: words("Jump")})}, "site.Page, refused by ciderui.CheckMarkup under go test: " + `<a class="cui-bnt">: class "cui-bnt": the site stylesheet this page links has no such class; did you mean cui-btn` + "\n" + `<a class="cui-lsit">: class "cui-lsit": the site stylesheet this page links has no such class; did you mean cui-list`},
		{"a console page with a class the kit lacks", console.ConsolePage{Lang: "en", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: console.ConsoleContent{Sidebar: nil, Back: nil, Title: "Broken", Detail: "", Children: flow(thtml.A{Href: "/a", Class: []thtml.Class{"cui-bnt"}, Children: words("Jump")})}, Overlays: nil}, "console.ConsolePage, refused by ciderui.CheckMarkup under go test: " + `<a class="cui-bnt">: class "cui-bnt": the console stylesheet this page links has no such class`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, panicked, err := renderPanic(tc.node)
			if err != nil {
				t.Fatalf("%s.Render: %v", tc.name, err)
			}
			if !panicked || got != tc.want {
				t.Errorf("%s = (%q, panicked=%v), want (%q, panicked=true)", tc.name, got, panicked, tc.want)
			}
		})
	}
}

type written struct {
	name  string
	node  thtml.Node
	wants []string
}

func TestSiteBtnFieldAndOptionWriteWhatTheirFieldsSay(t *testing.T) {
	button := func(element thtml.Button, variant site.BtnVariant) site.Btn[thtml.Button] {
		return site.Btn[thtml.Button]{Element: element, Label: "More", Icon: nil, Variant: variant, Size: site.BtnSizeMedium, FullWidth: false}
	}
	cases := []written{
		{"a button that sends no form", button(thtml.Button{}, site.BtnVariantPrimary), []string{`<button type="button" class="cui-btn">More</button>`}},
		{"a button keeps the page's element", button(thtml.Button{Disabled: true}, site.BtnVariantPrimary), []string{`<button disabled type="button" class="cui-btn">More</button>`}},
		{"a button keeps the page's data-*", button(thtml.Button{Dataset: thtml.Dataset{"track": "more"}}, site.BtnVariantSecondary), []string{`<button type="button" class="cui-btn" data-track="more" data-variant="secondary">More</button>`}},
		{"a secondary neutral button", button(thtml.Button{}, site.BtnVariantSecondaryNeutral), []string{`<button type="button" class="cui-btn" data-variant="secondary-neutral">More</button>`}},
		{"a tel field", site.Field{Type: site.FieldTypeTel, Input: thtml.Input{Name: "phone"}, Label: "Phone", Error: "", Invalid: false, Help: "", Prefix: ""}, []string{
			`<div class="cui-field"><input name="phone" placeholder=" " type="tel" class="cui-field-input" id="phone"><label for="phone" class="cui-field-label">Phone</label></div>`,
		}},
		{"a text field with no message", site.Field{Type: site.FieldTypeText, Input: thtml.Input{Name: "q", Autocomplete: []thtml.Autocomplete{thtml.AutocompleteOff}, Value: new("x"), Required: true}, Label: "Query", Error: "", Invalid: true, Help: "", Prefix: ""}, []string{
			`<div class="cui-field"><input autocomplete="off" name="q" placeholder=" " required type="text" value="x" class="cui-field-input" id="q" aria-invalid="true"><label for="q" class="cui-field-label">Query</label></div>`,
		}},
		{"a group of no Value checks none, though an option's Value is empty", site.OptionGroup{Input: thtml.Input{Name: "gift"}, Value: "", Options: []site.Option{{Value: "", Title: "No gift wrap", Detail: ""}}}, []string{
			`<input name="gift" type="radio" value="" class="cui-option-input" id="gift-0">`,
		}},
		{"each option keeps the page's input", site.OptionGroup{Input: thtml.Input{Name: "plan", Required: true}, Value: "", Options: []site.Option{{Value: "free", Title: "Free", Detail: ""}, {Value: "pro", Title: "Pro", Detail: ""}}}, []string{
			`<input name="plan" required type="radio" value="free" class="cui-option-input" id="plan-0">`,
			`<input name="plan" required type="radio" value="pro" class="cui-option-input" id="plan-1">`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := renderHTML(tc.node)
			if err != nil {
				t.Fatalf("%s.Render: %v", tc.name, err)
			}
			for _, want := range tc.wants {
				if !strings.Contains(got, want) {
					t.Errorf("%s = %q, missing %q", tc.name, got, want)
				}
			}
		})
	}
}

func TestSiteOptionGroupWritesItsTilesAndNoElementOfItsOwn(t *testing.T) {
	got, err := renderHTML(site.OptionGroup{
		Input: thtml.Input{Name: "plan"},
		Value: "pro",
		Options: []site.Option{
			{Value: "free", Title: "Free", Detail: ""},
			{Value: "pro", Title: "Pro", Detail: "$20 / month"},
		},
	})
	if err != nil {
		t.Fatalf("site.OptionGroup.Render: %v", err)
	}
	want := `<div class="cui-option"><input name="plan" type="radio" value="free" class="cui-option-input" id="plan-0"><label for="plan-0" class="cui-option-label"><span class="cui-option-title">Free</span></label></div>` +
		`<div class="cui-option"><input checked name="plan" type="radio" value="pro" class="cui-option-input" id="plan-1"><label for="plan-1" class="cui-option-label"><span class="cui-option-title">Pro<span class="cui-option-detail">$20 / month</span></span></label></div>`
	if got != want {
		t.Errorf("site.OptionGroup = %q, want %q", got, want)
	}
}

// the menu opens as a popover from the bar's button, the browser moving focus into it
func TestSiteGlobalNavMenuIsAPopoverTheBarButtonOpens(t *testing.T) {
	nav := site.GlobalNav{
		Wordmark:       "Cider",
		Home:           "/home",
		Links:          []site.GlobalNavLink{{Label: "Store", Href: "/store", Post: false}},
		AriaLabel:      "Global",
		SkipLabel:      "Skip to content",
		OpenAriaLabel:  "Menu",
		CloseAriaLabel: "Close",
	}
	cases := []written{{"the global nav", nav, []string{
		`<nav class="cui-globalnav" aria-label="Global">`,
		`<li><a href="/home" class="cui-globalnav-wordmark">Cider</a></li>`,
		`<ul class="cui-globalnav-list" id="cui-globalnav-menu" popover="auto">`,
		`<li><button popovertarget="cui-globalnav-menu" popovertargetaction="hide" autofocus class="cui-globalnav-close" aria-label="Close"><svg viewBox="0 0 18 18" width="18" height="18" aria-hidden="true">`,
		`<button popovertarget="cui-globalnav-menu" class="cui-globalnav-open" aria-label="Menu"><svg viewBox="0 0 18 18" width="18" height="18" aria-hidden="true"><path d="M2 5H16" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"></path><path d="M2 12H16" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"></path></svg></button>`,
	}}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := renderHTML(tc.node)
			if err != nil {
				t.Fatalf("%s.Render: %v", tc.name, err)
			}
			for _, want := range tc.wants {
				if !strings.Contains(got, want) {
					t.Errorf("%s = %q, missing %q", tc.name, got, want)
				}
			}
		})
	}
}

func TestSiteFooterIsAFooterElementAroundItsLegalRow(t *testing.T) {
	cases := []written{
		{"the footer", site.Footer{Copyright: "Example Inc.", Href: ""}, []string{`<footer class="cui-footer"><div class="cui-footer-content"><div class="cui-footer-legal"><p class="cui-footer-copyright">Example Inc.</p></div></div></footer>`}},
		{"the footer's line as a link", site.Footer{Copyright: "Example Inc.", Href: "/company/"}, []string{`<p class="cui-footer-copyright"><a href="/company/">Example Inc.</a></p>`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := renderHTML(tc.node)
			if err != nil {
				t.Fatalf("%s.Render: %v", tc.name, err)
			}
			for _, want := range tc.wants {
				if !strings.Contains(got, want) {
					t.Errorf("%s = %q, missing %q", tc.name, got, want)
				}
			}
		})
	}
}

func TestSitePageACheckMarkupRefusesIsServedAsEOFWithNothingWritten(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// longer than the server's buffer, so a page written before its refusal would reach the client
		page := site.Page{Lang: "en", Title: "Store", Head: nil, Children: flow(para(strings.Repeat("Welcome. ", 2000)), thtml.Div{Class: []thtml.Class{"cui-no-such-part"}})}
		if err := page.Render(w); err != nil {
			t.Errorf("site.Page.Render() to the server's writer = %v, want a panic before any write", err)
		}
	}))
	defer server.Close()
	response, err := http.Get(server.URL + "/")
	if err == nil {
		response.Body.Close()
		t.Fatalf("GET a refused page = status %d, want no response", response.StatusCode)
	}
	if !errors.Is(err, io.EOF) {
		t.Errorf("GET a refused page = %v, want EOF", err)
	}
}

// a value built apart from the literal that uses it, which thtml's analyzer cannot follow, is refused as the part
// renders: the part's own value would replace the page's in silence
func TestSitePartsRefuseWhatTheyWriteOnAnElementBuiltApart(t *testing.T) {
	writes := func(part, element, field string) string {
		return part + " writes its " + element + "'s " + field + " itself: leave " + field + " out, and set what the part's own fields offer"
	}
	field := func(input thtml.Input) site.Field {
		return site.Field{Type: site.FieldTypeText, Input: input, Label: "Query", Error: "", Invalid: false, Help: "", Prefix: ""}
	}
	options := func(input thtml.Input) site.OptionGroup {
		return site.OptionGroup{Input: input, Value: "", Options: []site.Option{{Value: "pro", Title: "Pro", Detail: ""}}}
	}
	cases := []refused{
		{"a list whose element has children", site.Dl{Element: builtApart(thtml.Dl{Children: []thtml.DlChild{thtml.Dt{}}}), Items: nil}, writes("site.Dl", "Element", "Children")},
		{"a field whose input has a type", field(builtApart(thtml.Input{Name: "q", Type: thtml.InputTypeSearch})), writes("site.Field", "Input", "Type")},
		{"a field whose input has an id", field(builtApart(thtml.Input{Name: "q", ID: "query"})), writes("site.Field", "Input", "ID")},
		{"a field whose input has a placeholder", field(builtApart(thtml.Input{Name: "q", Placeholder: "Search"})), writes("site.Field", "Input", "Placeholder")},
		{"a field whose input is described", field(builtApart(thtml.Input{Name: "q", ARIA: thtml.ARIA{Describedby: []thtml.ID{"hint"}}})), writes("site.Field", "Input", "ARIA.Describedby")},
		{"a field whose input is invalid", field(builtApart(thtml.Input{Name: "q", ARIA: thtml.ARIA{Invalid: thtml.True}})), writes("site.Field", "Input", "ARIA.Invalid")},
		{"a message line with a role", site.Message[thtml.P]{Element: builtApart(thtml.P{Role: thtml.RoleNote}), Error: false}, writes("site.Message", "Element", "Role")},
		{"a message block with a role", site.Message[thtml.Div]{Element: builtApart(thtml.Div{Role: thtml.RoleNote}), Error: false}, writes("site.Message", "Element", "Role")},
		{"an option group whose input has a type", options(builtApart(thtml.Input{Name: "plan", Type: thtml.InputTypeCheckbox})), writes("site.OptionGroup", "Input", "Type")},
		{"an option group whose input has an id", options(builtApart(thtml.Input{Name: "plan", ID: "plan"})), writes("site.OptionGroup", "Input", "ID")},
		{"an option group whose input has a value", options(builtApart(thtml.Input{Name: "plan", Value: new("pro")})), writes("site.OptionGroup", "Input", "Value")},
		{"an option group whose input is checked", options(builtApart(thtml.Input{Name: "plan", Checked: true})), writes("site.OptionGroup", "Input", "Checked")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, panicked, err := renderPanic(tc.node)
			if err != nil {
				t.Fatalf("%s.Render: %v", tc.name, err)
			}
			if !panicked || got != tc.want {
				t.Errorf("%s = (%q, panicked=%v), want (%q, panicked=true)", tc.name, got, panicked, tc.want)
			}
		})
	}
}

func TestSiteDlLinkAndProseWriteTheirClassOnThePagesElement(t *testing.T) {
	for _, tc := range []struct {
		name string
		node thtml.Node
		want string
	}{
		{"site.Dl", site.Dl{Element: thtml.Dl{Class: []thtml.Class{"max-w-md"}}, Items: []site.DlItem{{Term: "Order", Details: flow(para("W123"))}, {Term: "Total", Details: flow(para("$20"))}}}, `<dl class="cui-dl max-w-md"><div><dt>Order</dt><dd><p>W123</p></dd></div><div><dt>Total</dt><dd><p>$20</p></dd></div></dl>`},
		{"site.Link", site.Link{Element: thtml.A{Href: "/help", Class: []thtml.Class{"font-bold"}, Children: words("Help")}}, `<a href="/help" class="cui-link font-bold">Help</a>`},
		{"site.Prose", site.Prose{Children: flow(para("Made in Taiwan."))}, `<div class="cui-prose"><p>Made in Taiwan.</p></div>`},
	} {
		got, err := renderHTML(tc.node)
		if err != nil {
			t.Fatalf("%s.Render: %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, got, tc.want)
		}
	}
}
