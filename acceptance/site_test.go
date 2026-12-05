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
			site.Footer{Copyright: "Copyright 2026 Example Inc.", Href: ""},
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
	for _, want := range []string{`<details class="cui-accordion-item">`, `<summary class="cui-accordion-question">When does it ship?<svg aria-hidden="true" width="17" height="17" viewBox="0 0 17 8.85">`, `<div class="cui-accordion-answer"><p>Within one business day.</p></div>`} {
		if !strings.Contains(got, want) {
			t.Errorf("site.Accordion = %q, missing %q", got, want)
		}
	}
	if wantPrefix, wantSuffix := `<details class="cui-accordion-item">`, `</div></details>`; !strings.HasPrefix(got, wantPrefix) || !strings.HasSuffix(got, wantSuffix) {
		t.Errorf("site.Accordion = %q, want its item alone, from %q to %q", got, wantPrefix, wantSuffix)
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

func TestSiteFieldWiresItsMessagesToItsInput(t *testing.T) {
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
		`<p class="cui-field-error" id="email-error"><svg aria-hidden="true" width="1.171em" height="0.995em" viewBox="0 0 1171 995">`,
		`</svg>Enter an email address.</p>`,
	} {
		if !strings.Contains(field, want) {
			t.Errorf("site.Field = %q, missing %q", field, want)
		}
	}
}

// @external: a browser reads <meta charset> before the title and scales the page by the viewport
func TestSitePageWritesTheDocumentAroundItsParts(t *testing.T) {
	got, err := renderHTML(site.Page{Lang: "en", Title: "Home", Head: nil, Children: nil})
	if err != nil {
		t.Fatalf("site.Page.Render: %v", err)
	}
	want := `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Home</title><link rel="stylesheet" href="` + ciderui.SiteStylesheet() + `"></head><body></body></html>`
	if got != want {
		t.Errorf("site.Page = %q, want %q", got, want)
	}
}

type refused struct {
	name string
	node g.Node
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
		{"a field with no Label", site.Field{Type: site.FieldTypeText, Name: "q", Label: "", Autocomplete: "", Value: "", Error: "", Invalid: false, Help: "", Prefix: "", Attrs: nil}, "site.Field needs a Label"},
		{"an option group with no Name", site.OptionGroup{Name: "", Value: "", Options: []site.Option{{Value: "pro", Title: "Pro", Detail: ""}}, Attrs: nil}, "site.OptionGroup needs a Name"},
		{"an option group with no Options", site.OptionGroup{Name: "plan", Value: "", Options: nil, Attrs: nil}, "site.OptionGroup needs Options"},
		{"an option with no Title", site.OptionGroup{Name: "plan", Value: "", Options: []site.Option{{Value: "pro", Title: "", Detail: ""}}, Attrs: nil}, "site.OptionGroup.Options[0] needs a Title"},
		{"a page with no Lang", site.Page{Lang: "", Title: "Home", Head: nil, Children: nil}, "site.Page needs a Lang"},
		{"a page with no Title", site.Page{Lang: "en", Title: "", Head: nil, Children: nil}, "site.Page needs a Title"},
		{"a nav with no Links", site.GlobalNav{Wordmark: "Cider", Home: "/", Links: nil, AriaLabel: "Global", SkipLabel: "Skip to content", OpenAriaLabel: "Menu", CloseAriaLabel: "Close"}, "site.GlobalNav needs Links"},
		{"a nav with no AriaLabel", site.GlobalNav{Wordmark: "Cider", Home: "/", Links: []site.GlobalNavLink{{Label: "Store", Href: "/store", Post: false}}, AriaLabel: "", SkipLabel: "Skip to content", OpenAriaLabel: "Menu", CloseAriaLabel: "Close"}, "site.GlobalNav needs an AriaLabel"},
		{"a button with no Label", site.Btn{Href: "", Label: "", Icon: nil, Submit: false, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium, FullWidth: false, Attrs: nil, Class: ""}, "site.Btn needs a Label"},
		{"a field with no Name", site.Field{Type: site.FieldTypeText, Name: "", Label: "Query", Autocomplete: "", Value: "", Error: "", Invalid: false, Help: "", Prefix: "", Attrs: nil}, "site.Field needs a Name"},
		{"an option with no Value", site.OptionGroup{Name: "plan", Value: "", Options: []site.Option{{Value: "", Title: "Pro", Detail: ""}}, Attrs: nil}, "site.OptionGroup.Options[0] needs a Value"},
		{"an option group whose Value names no option", site.OptionGroup{Name: "plan", Value: "team", Options: []site.Option{{Value: "pro", Title: "Pro", Detail: ""}}, Attrs: nil}, `site.OptionGroup.Value "team" matches no option's Value`},
		{"an option group with two options of one Value", site.OptionGroup{Name: "plan", Value: "", Options: []site.Option{{Value: "pro", Title: "Pro", Detail: ""}, {Value: "pro", Title: "Pro again", Detail: ""}}, Attrs: nil}, `site.OptionGroup has two options "pro": each needs a Value of its own`},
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
		{"a site page with two links to no id", site.Page{Lang: "en", Title: "Broken", Head: nil, Children: g.Group{h.A(h.Href("#missing"), g.Text("Jump")), h.A(h.Href("#other"), g.Text("Jump"))}}, "site.Page, refused by ciderui.CheckMarkup under go test: href=\"#missing\" on <a>: this page has no id \"missing\"\nhref=\"#other\" on <a>: this page has no id \"other\""},
		{"a console page with a link to no id", console.ConsolePage{Lang: "en", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: console.ConsoleContent{Sidebar: nil, Back: nil, Title: "Broken", Detail: "", Children: h.A(h.Href("#missing"), g.Text("Jump"))}, Overlays: nil}, `console.ConsolePage, refused by ciderui.CheckMarkup under go test: href="#missing" on <a>: this page has no id "missing"`},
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
	node  g.Node
	wants []string
}

func TestSiteBtnFieldAndOptionWriteWhatTheirFieldsSay(t *testing.T) {
	cases := []written{
		{"a button that sends no form", site.Btn{Href: "", Label: "More", Icon: nil, Submit: false, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium, FullWidth: false, Attrs: nil, Class: ""}, []string{`<button class="cui-btn" type="button">More</button>`}},
		{"a button takes the page's Attrs", site.Btn{Href: "", Label: "More", Icon: nil, Submit: false, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium, FullWidth: false, Attrs: h.Disabled(), Class: ""}, []string{`<button class="cui-btn" type="button" disabled>More</button>`}},
		{"a secondary neutral button", site.Btn{Href: "", Label: "More", Icon: nil, Submit: false, Variant: site.BtnVariantSecondaryNeutral, Size: site.BtnSizeMedium, FullWidth: false, Attrs: nil, Class: ""}, []string{`<button class="cui-btn" data-variant="secondary-neutral" type="button">More</button>`}},
		{"a tel field", site.Field{Type: site.FieldTypeTel, Name: "phone", Label: "Phone", Autocomplete: "", Value: "", Error: "", Invalid: false, Help: "", Prefix: "", Attrs: nil}, []string{
			`<div class="cui-field"><input class="cui-field-input" id="phone" type="tel" name="phone" placeholder=" "><label class="cui-field-label" for="phone">Phone</label></div>`,
		}},
		{"a text field with no message", site.Field{Type: site.FieldTypeText, Name: "q", Label: "Query", Autocomplete: "off", Value: "x", Error: "", Invalid: true, Help: "", Prefix: "", Attrs: h.Required()}, []string{
			`<div class="cui-field"><input class="cui-field-input" id="q" type="text" name="q" placeholder=" " autocomplete="off" value="x" aria-invalid="true" required><label class="cui-field-label" for="q">Query</label></div>`,
		}},
		{"each option takes the page's Attrs", site.OptionGroup{Name: "plan", Value: "", Options: []site.Option{{Value: "free", Title: "Free", Detail: ""}, {Value: "pro", Title: "Pro", Detail: ""}}, Attrs: h.Required()}, []string{
			`<input class="cui-option-input" type="radio" id="plan-free" name="plan" value="free" required>`,
			`<input class="cui-option-input" type="radio" id="plan-pro" name="plan" value="pro" required>`,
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
		Name:  "plan",
		Value: "pro",
		Options: []site.Option{
			{Value: "free", Title: "Free", Detail: ""},
			{Value: "pro", Title: "Pro", Detail: "$20 / month"},
		},
		Attrs: nil,
	})
	if err != nil {
		t.Fatalf("site.OptionGroup.Render: %v", err)
	}
	want := `<div class="cui-option"><input class="cui-option-input" type="radio" id="plan-free" name="plan" value="free"><label class="cui-option-label" for="plan-free"><span class="cui-option-title">Free</span></label></div>` +
		`<div class="cui-option"><input class="cui-option-input" type="radio" id="plan-pro" name="plan" value="pro" checked><label class="cui-option-label" for="plan-pro"><span class="cui-option-title">Pro<span class="cui-option-detail">$20 / month</span></span></label></div>`
	if got != want {
		t.Errorf("site.OptionGroup = %q, want %q", got, want)
	}
}

// @external: the menu opens as a popover from the bar's button, the browser moving focus into it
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
		`<li><a class="cui-globalnav-wordmark" href="/home">Cider</a></li>`,
		`<ul class="cui-globalnav-list" id="` + site.GlobalNavMenuID + `" popover>`,
		`<li><button class="cui-globalnav-close" popovertarget="` + site.GlobalNavMenuID + `" popovertargetaction="hide" aria-label="Close" autofocus><svg aria-hidden="true" width="18" height="18" viewBox="0 0 18 18">`,
		`<button class="cui-globalnav-open" popovertarget="` + site.GlobalNavMenuID + `" aria-label="Menu"><svg aria-hidden="true" width="18" height="18" viewBox="0 0 18 18">`,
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
		page := site.Page{Lang: "en", Title: "Store", Head: nil, Children: h.Div(h.Class("cui-no-such-part"))}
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
