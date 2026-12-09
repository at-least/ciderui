package acceptance

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/at-least/ciderui"
)

type markupCase struct {
	name, html string
	want       []string
}

type pageDoc struct {
	stylesheet, body string
}

func page(doc pageDoc) string {
	return `<!doctype html><html><head><link rel="stylesheet" href="` + doc.stylesheet + `"></head><body>` + doc.body + `</body></html>`
}

func sitePage(body string) string {
	return page(pageDoc{stylesheet: string(ciderui.SiteStylesheet()), body: body})
}

func TestEveryExamplePasses(t *testing.T) {
	paths, err := filepath.Glob("../components/*/*/examples/*.html")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) <= 50 {
		t.Fatalf("%d examples read", len(paths))
	}
	for _, path := range paths {
		html, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if problems := ciderui.CheckMarkup(string(html)); len(problems) > 0 {
			t.Errorf("%s: %q", path, problems)
		}
	}
}

func TestCheckMarkupRefusesAClassTheKitLacks(t *testing.T) {
	cases := []markupCase{
		{"a misspelt class of a part names the nearest class", `<li class="cui-list-detial">a</li>`, []string{`<li class="cui-list-detial">: class "cui-list-detial": ciderui has no such class; did you mean cui-list-detail`}},
		{"a class of a part with none near names its part's classes", `<li class="cui-list-zzzzzz">a</li>`, []string{`<li class="cui-list-zzzzzz">: class "cui-list-zzzzzz": ciderui has no such class; the cui-list classes are cui-list, cui-list-aside, cui-list-detail, cui-list-row and cui-list-title`}},
		{"a class of a part of one class with none near names that class", `<span class="cui-console-tab-zzzzzz">a</span>`, []string{`<span class="cui-console-tab-zzzzzz">: class "cui-console-tab-zzzzzz": ciderui has no such class; the only cui-console-tab class is cui-console-tab`}},
		{"the prefix alone", `<p class="cui-">a</p>`, []string{`<p class="cui-">: class "cui-": ciderui has no such class; did you mean cui-dl`}},
		{"a misspelt class among others, lines between them", "<p>a</p><b class=\"cui-console-badge\n\tcui-console-badg mt-1\">a</b>", []string{"<b class=\"cui-console-badge\\n\\tcui-console-badg mt-1\">: class \"cui-console-badg\": ciderui has no such class; did you mean cui-console-badge"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ciderui.CheckMarkup(tc.html); !slices.Equal(got, tc.want) {
				t.Errorf("CheckMarkup(%s)\nreported %q\nwant     %q", tc.html, got, tc.want)
			}
		})
	}
}

func TestCheckMarkupNamesTheNearestClass(t *testing.T) {
	cases := []markupCase{
		{"three edits away", `<span class="cui-console-bnagx">a</span>`, []string{`<span class="cui-console-bnagx">: class "cui-console-bnagx": ciderui has no such class`}},
		{"two letters replaced", `<span class="cui-console-bxxge">a</span>`, []string{`<span class="cui-console-bxxge">: class "cui-console-bxxge": ciderui has no such class; did you mean cui-console-badge`}},
		{"two letters too many", `<span class="cui-console-baddgee">a</span>`, []string{`<span class="cui-console-baddgee">: class "cui-console-baddgee": ciderui has no such class; did you mean cui-console-badge`}},
		{"two letters missing", `<span class="cui-console-bge">a</span>`, []string{`<span class="cui-console-bge">: class "cui-console-bge": ciderui has no such class; did you mean cui-console-badge`}},
		{"a class after other letters", `<a class="cui-cui-btn">a</a>`, []string{`<a class="cui-cui-btn">: class "cui-cui-btn": ciderui has no such class`}},
		{"on a page, not the other set's nearest", page(pageDoc{stylesheet: string(ciderui.ConsoleStylesheet()), body: `<a class="cui-bnt">a</a>`}), []string{`<a class="cui-bnt">: class "cui-bnt": the console stylesheet this page links has no such class`}},
		{"on a page, not the other set's part", page(pageDoc{stylesheet: string(ciderui.ConsoleStylesheet()), body: `<li class="cui-list-zzzzzz">a</li>`}), []string{`<li class="cui-list-zzzzzz">: class "cui-list-zzzzzz": the console stylesheet this page links has no such class`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ciderui.CheckMarkup(tc.html); !slices.Equal(got, tc.want) {
				t.Errorf("CheckMarkup(%s)\nreported %q\nwant     %q", tc.html, got, tc.want)
			}
		})
	}
}

// cui-console-tab and cui-console-tabs are one edit from it; a
// map's order differs between calls, so one call alone passes half the time
func TestCheckMarkupNamesTheFirstByNameOfTwoClassesAsNear(t *testing.T) {
	want := []string{`<b class="cui-console-tabz">: class "cui-console-tabz": ciderui has no such class; did you mean cui-console-tab`}
	for range 20 {
		if got := ciderui.CheckMarkup(`<b class="cui-console-tabz">a</b>`); !slices.Equal(got, want) {
			t.Fatalf("CheckMarkup reported %q\nwant     %q", got, want)
		}
	}
}

func TestCheckMarkupNamesASlotsUtility(t *testing.T) {
	var cases []markupCase
	for _, prefix := range []string{"text", "bg", "border", "outline", "decoration", "fill", "stroke", "ring", "divide", "accent", "caret"} {
		class := prefix + "-(--cui-c-console-brand-label-primary)"
		cases = append(cases, markupCase{"a --color-* slot under " + prefix, `<p class="` + class + `">a</p>`, []string{`<p class="` + class + `">: class "` + class + `": write ` + prefix + `-link, the set's name for this color`}})
	}
	cases = append(cases, []markupCase{
		{"a --color-* slot, under two variants and with an opacity", `<hr class="dark:md:border-(--cui-c-console-neutral-border-tertiary)/50">`, []string{`<hr class="dark:md:border-(--cui-c-console-neutral-border-tertiary)/50">: class "dark:md:border-(--cui-c-console-neutral-border-tertiary)/50": write dark:md:border-divider/50, the set's name for this color`}},
		{"a site page's slot", page(pageDoc{stylesheet: string(ciderui.SiteStylesheet()) + `"><link rel="stylesheet" href="/own.css`, body: `<p class="text-(--cui-c-text-2)">a</p>`}), []string{`<p class="text-(--cui-c-text-2)">: class "text-(--cui-c-text-2)": write text-secondary, the set's name for this color`}},
		{"a site page's error slot", page(pageDoc{stylesheet: string(ciderui.SiteStylesheet()) + `"><link rel="stylesheet" href="/own.css`, body: `<p class="text-(--cui-c-error)">a</p>`}), []string{`<p class="text-(--cui-c-error)">: class "text-(--cui-c-error)": write text-error, the set's name for this color`}},
		{"a console page's error slot", page(pageDoc{stylesheet: string(ciderui.ConsoleStylesheet()) + `"><link rel="stylesheet" href="/own.css`, body: `<p class="text-(--cui-c-console-error-label-primary)">a</p>`}), []string{`<p class="text-(--cui-c-console-error-label-primary)">: class "text-(--cui-c-console-error-label-primary)": write text-error, the set's name for this color`}},
		{"a ground's slot", `<div class="bg-(--cui-c-console-card)">a</div>`, []string{`<div class="bg-(--cui-c-console-card)">: class "bg-(--cui-c-console-card)": write bg-alt, the set's name for this color`}},
		{"a fragment's site slot", `<p class="text-(--cui-c-text-2)">a</p>`, []string{`<p class="text-(--cui-c-text-2)">: class "text-(--cui-c-text-2)": write text-secondary, the set's name for this color`}},
		{"a slot left open", `<p class="text-(--cui-c-text-2">a</p>`, nil},
		{"a slot with no utility name, under a variant and with an opacity", `<p class="md:text-(--cui-c-console-brand-label-secondary)/50">a</p>`, nil},
		{"a text color's slot as a ground, which no utility names", `<p class="bg-(--cui-c-console-neutral-label-secondary)">a</p>`, nil},
		{"the other set's slot on a console page", page(pageDoc{stylesheet: string(ciderui.ConsoleStylesheet()) + `"><link rel="stylesheet" href="/own.css`, body: `<p class="text-(--cui-c-text-2)">a</p>`}), nil},
		{"the other set's slot on a page", page(pageDoc{stylesheet: string(ciderui.SiteStylesheet()) + `"><link rel="stylesheet" href="/own.css`, body: `<p class="text-(--cui-c-console-neutral-label-secondary)">a</p>`}), nil},
	}...)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ciderui.CheckMarkup(tc.html); !slices.Equal(got, tc.want) {
				t.Errorf("CheckMarkup(%s)\nreported %q\nwant     %q", tc.html, got, tc.want)
			}
		})
	}
}

func TestCheckMarkupRefusesADataValueNoRuleSelects(t *testing.T) {
	cases := []markupCase{
		{"each class that takes the attribute", `<div class="cui-console-btn cui-console-empty" data-size="xl">a</div>`, []string{`<div class="cui-console-btn cui-console-empty">: data-size="xl": cui-console-btn takes data-size "lg" or "sm", or none for its default; cui-console-empty takes data-size "lg" or "sm"`}},
		{"a value of an attribute a nested rule selects", `<span class="cui-console-chart-scale" data-at="quarter">a</span>`, []string{`<span class="cui-console-chart-scale">: data-at="quarter": cui-console-chart-scale takes data-at "half", or none for its default`}},
		{"an attribute its class does not take names each it takes, by name", `<a class="cui-console-btn" data-stack>a</a>`, []string{`<a class="cui-console-btn">: data-stack: none of its classes takes data-stack; cui-console-btn takes data-color "error"; cui-console-btn takes data-size "lg" or "sm"; cui-console-btn takes data-variant "filled" or "plain"`}},

		// [data-stack] selects any value, on its own class alone
		{"a value of an attribute selected bare", `<table class="cui-console-table" data-stack="x"></table>`, nil},
		{"an attribute none of its classes takes names those they take, bare and with values", `<table class="cui-console-table cui-console-empty" data-size="sm" data-color="red"></table>`, []string{`<table class="cui-console-table cui-console-empty">: data-color="red": none of its classes takes data-color; cui-console-table takes data-stack; cui-console-empty takes data-size "lg" or "sm"`}},
		// the sidebar's look is the menu's own, so a menu takes no variant
		{"a menu's withdrawn sidebar variant", `<div class="cui-console-menu" data-variant="sidebar"></div>`, []string{`<div class="cui-console-menu">: data-variant="sidebar": none of its classes takes data-variant`}},
		{"a bare selected attribute on another class", `<div class="cui-console-card" data-stack></div>`, []string{`<div class="cui-console-card">: data-stack: none of its classes takes data-stack`}},
		{"an empty selected attribute with = on another class", `<div class="cui-console-card" data-stack=""></div>`, []string{`<div class="cui-console-card">: data-stack="": none of its classes takes data-stack`}},

		// td[data-label=""] names no class of the element
		{"an attribute only a rule that names no class of the element selects", `<td class="cui-console-table-figure" data-label="Duration">x</td>`, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ciderui.CheckMarkup(tc.html); !slices.Equal(got, tc.want) {
				t.Errorf("CheckMarkup(%s)\nreported %q\nwant     %q", tc.html, got, tc.want)
			}
		})
	}
}

func TestCheckMarkupRefusesAClassWithNoDefaultWithoutItsAttribute(t *testing.T) {
	cases := []markupCase{
		{"a banner of no color", `<div class="cui-console-banner">a</div>`, []string{`<div class="cui-console-banner">: class "cui-console-banner": write data-color "error", "info", "success" or "warning"; it has no default`}},
		{"an empty state of no size", `<div class="cui-console-empty">a</div>`, []string{`<div class="cui-console-empty">: class "cui-console-empty": write data-size "lg" or "sm"; it has no default`}},
		{"the attribute in capitals", `<div class="cui-console-empty" DATA-SIZE="sm">a</div>`, nil},
		{"on a page of the other set, the class alone", sitePage(`<div class="cui-console-banner">a</div>`), []string{`<div class="cui-console-banner">: class "cui-console-banner": a console class; this page links the site stylesheet`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ciderui.CheckMarkup(tc.html); !slices.Equal(got, tc.want) {
				t.Errorf("CheckMarkup(%s)\nreported %q\nwant     %q", tc.html, got, tc.want)
			}
		})
	}
}

// ARIA's values of each stateful attribute, in the order the problem lists them
func TestCheckMarkupRefusesAnAriaStateValueARIALacks(t *testing.T) {
	cases := []markupCase{
		{"an aria state with no class of ciderui's", `<td aria-sort="desc">a</td>`, nil},
		{"a bare aria state", `<li class="cui-console-menu-item" aria-expanded>a</li>`, []string{`<li class="cui-console-menu-item">: aria-expanded is not a value of aria-expanded ("false" or "true")`}},
	}
	for _, attr := range []struct{ name, values string }{
		{"aria-checked", `"false", "mixed" or "true"`},
		{"aria-current", `"date", "false", "location", "page", "step", "time" or "true"`},
		{"aria-disabled", `"false" or "true"`},
		{"aria-expanded", `"false" or "true"`},
		{"aria-invalid", `"false", "grammar", "spelling" or "true"`},
		{"aria-pressed", `"false", "mixed" or "true"`},
		{"aria-selected", `"false" or "true"`},
		{"aria-sort", `"ascending", "descending", "none" or "other"`},
	} {
		cases = append(cases, markupCase{"a typo in " + attr.name, `<li class="cui-console-menu-item" ` + attr.name + `="typo">a</li>`, []string{`<li class="cui-console-menu-item">: ` + attr.name + `="typo" is not a value of ` + attr.name + " (" + attr.values + ")"}})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ciderui.CheckMarkup(tc.html); !slices.Equal(got, tc.want) {
				t.Errorf("CheckMarkup(%s)\nreported %q\nwant     %q", tc.html, got, tc.want)
			}
		})
	}
}

func TestCheckMarkupReadsHTMLAsABrowserDoes(t *testing.T) {
	// the element is named by its id, where it has one, else its class
	noClass := func(element string) []string {
		return []string{element + `: class "cui-console-badg": ciderui has no such class; did you mean cui-console-badge`}
	}
	cases := []markupCase{
		{"after a comment", `<!-- a --><b class="cui-console-badg">a</b>`, noClass(`<b class="cui-console-badg">`)},
		{"a comment left open", `<!-- <b class="cui-console-badg">`, nil},
		{"a > in a comment", `<!-- a > <b class="cui-console-badg"> -->`, nil},
		{"a script that writes a closing tag", `<script>let s = '</b><a class="cui-console-badg">';</script>`, nil},
		{"a style in capitals", `<STYLE>/* <a class="cui-console-badg"> */</STYLE>`, nil},
		{"a script left open", `<SCRIPT>let s = '<a class="cui-console-badg">';`, nil},
		{"after a script closed in another case", `<SCRIPT>a</script><b class="cui-console-badg">a</b>`, noClass(`<b class="cui-console-badg">`)},
		{"after a script closed in capitals", `<script>a</SCRIPT><b class="cui-console-badg">a</b>`, noClass(`<b class="cui-console-badg">`)},
		{"after a script", `<script>a</script><b class="cui-console-badg">a</b>`, noClass(`<b class="cui-console-badg">`)},
		{"a < in text", `1 < 2 <3 <b class="cui-console-badg">a</b>`, noClass(`<b class="cui-console-badg">`)},
		{"a < at the end", `<b class="cui-console-badg">a</b><`, noClass(`<b class="cui-console-badg">`)},
		{"single quotes", `<b class='cui-console-badg'>a</b>`, noClass(`<b class="cui-console-badg">`)},
		{"no quotes, between attributes and at the tag's end", `<b id=x class=cui-console-badg>a</b>`, noClass(`<b id="x">`)},
		{"a quote left open", `<b class="cui-console-badg`, noClass(`<b class="cui-console-badg">`)},
		{"an = at the end", `<b class=`, nil},
		{"an attribute of no value before the class", `<button disabled class="cui-console-badg">a</button>`, noClass(`<button class="cui-console-badg">`)},
		{"slashes between attributes", `<img/hidden/class="cui-console-badg">`, noClass(`<img class="cui-console-badg">`)},
		{"tabs between attributes", "<b\tid=\"x\"\tclass=\"cui-console-badg\">a</b>", noClass(`<b id="x">`)},
		{"lines between attributes", "<b\nid=\"x\"\nclass=\"cui-console-badg\">a</b>", noClass(`<b id="x">`)},
		{"carriage returns between attributes", "<b\rid=\"x\"\rclass=\"cui-console-badg\">a</b>", noClass(`<b id="x">`)},
		{"form feeds between attributes", "<b\fid=\"x\"\fclass=\"cui-console-badg\">a</b>", noClass(`<b id="x">`)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ciderui.CheckMarkup(tc.html); !slices.Equal(got, tc.want) {
				t.Errorf("CheckMarkup(%s)\nreported %q\nwant     %q", tc.html, got, tc.want)
			}
		})
	}
}

func TestCheckMarkupReadsAnAttributeNameInAnyCase(t *testing.T) {
	cases := []markupCase{
		{"an aria state in capitals", `<li class="cui-console-menu-item" ARIA-CURRENT="pgae">a</li>`, []string{`<li class="cui-console-menu-item">: aria-current="pgae" is not a value of aria-current ("date", "false", "location", "page", "step", "time" or "true")`}},
		{"a data-* in capitals", `<span class="cui-console-badge" DATA-COLOR="purple">b</span>`, []string{`<span class="cui-console-badge">: data-color="purple": cui-console-badge takes data-color "error", "info", "success" or "warning", or none for its default`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ciderui.CheckMarkup(tc.html); !slices.Equal(got, tc.want) {
				t.Errorf("CheckMarkup(%s)\nreported %q\nwant     %q", tc.html, got, tc.want)
			}
		})
	}
}

func TestCheckMarkupReadsThePagesStylesheet(t *testing.T) {
	cases := []markupCase{
		{"a data-* only the other set selects is the page's own", sitePage(`<a class="cui-btn" data-color="purple">a</a>`), nil},
		{"on a site page, the site stylesheet named", sitePage(`<li class="cui-zzzzzz">a</li>`), []string{`<li class="cui-zzzzzz">: class "cui-zzzzzz": the site stylesheet this page links has no such class`}},
		{"a link in the text to a stylesheet is not the page's", `<a href="` + string(ciderui.ConsoleStylesheet()) + `">a</a><button class="cui-btn">a</button>`, nil},
		{"a site part on a console page in capitals", `<!doctype html><HTML><HEAD><LINK rel="stylesheet" href="` + string(ciderui.ConsoleStylesheet()) + `"></HEAD><BODY><button class="cui-btn">a</button></BODY></HTML>`, []string{`<button class="cui-btn">: class "cui-btn": a site class; this page links the console stylesheet`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ciderui.CheckMarkup(tc.html); !slices.Equal(got, tc.want) {
				t.Errorf("CheckMarkup(%s)\nreported %q\nwant     %q", tc.html, got, tc.want)
			}
		})
	}
}

// the browser keeps an attribute's first copy and drops the rest with no error; thtml.CheckPage's rule, which
// CheckMarkup carries
func TestCheckMarkupRefusesAnAttributeWrittenTwice(t *testing.T) {
	cases := []markupCase{
		{"each copy in another case", `<b CLASS="cui-body" id="a" Class="x">a</b>`, []string{`<b id="a">: class is written twice, and the browser keeps the first: write it once`}},
		{"a third copy is a second line", `<b class="cui-body" id="a" id="b" id="c">a</b>`, []string{`<b id="a">: id is written twice, and the browser keeps the first: write it once`, `<b id="a">: id is written twice, and the browser keeps the first: write it once`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ciderui.CheckMarkup(tc.html); !slices.Equal(got, tc.want) {
				t.Errorf("CheckMarkup(%s)\nreported %q\nwant     %q", tc.html, got, tc.want)
			}
		})
	}
}

// thtml.CheckPage's lines for an id, which CheckMarkup carries
func noID(element, attr, id string) string {
	return fmt.Sprintf("%s: %s names id %q, which no element of the page has: give the element it means that id, or name one that has it", element, attr, id)
}

func takenID(element, id, first string) string {
	return fmt.Sprintf("%s: id %q is already on %s: give each element its own id", element, id, first)
}

const emptyID = "an id is empty: leave it out, or give it a name"

func TestCheckMarkupRefusesAReferenceToNoIDOnAPage(t *testing.T) {
	cases := []markupCase{
		{"a link to the top", sitePage(`<a href="#">Top</a>`), nil},
		{"a link to #top, which scrolls to the top with no id", sitePage(`<a href="#top">Top</a>`), nil},
		{"markup after a doctype is a whole page", `<!doctype html><label for="name">Name</label>`, []string{noID("<label>", "for", "name")}},
		{"a link to another page", sitePage(`<a href="/a#b">a</a>`), nil},
		{"a value that begins with #", sitePage(`<input value="#ffffff">`), nil},
		{"each id of a list", sitePage(`<input id="a" aria-describedby="a-help a-error"><p id="a-help">h</p>`), []string{noID(`<input id="a">`, "aria-describedby", "a-error")}},
		{"a popover's button with no popover", sitePage(`<button popovertarget="menu">a</button>`), []string{noID("<button>", "popovertarget", "menu")}},
		{"a command's button", sitePage(`<button commandfor="dialog" command="show-modal">a</button>`), []string{noID("<button>", "commandfor", "dialog")}},
		{"a button's form on the page", sitePage(`<button type="submit" form="f1">Sign Out</button><form id="f1" action="/signout" method="post" hidden></form>`), nil},
		{"a button's form with no form", sitePage(`<button type="submit" form="missing">Sign Out</button>`), []string{noID("<button>", "form", "missing")}},
		{"a button's form is one id, not a list", sitePage(`<button type="submit" form="a b">Sign Out</button><form id="a"></form><form id="b"></form>`), []string{noID("<button>", "form", "a b")}},
		{"a label's for is one id, not a list", sitePage(`<label for="a b">Name</label><input id="a"><input id="b">`), []string{noID("<label>", "for", "a b")}},
		{"an output's for is a list of ids", sitePage(`<output for="a b"></output><input id="a"><input id="b">`), nil},
		{"a section labelled by no heading", sitePage(`<section aria-labelledby="t"><h2>a</h2></section>`), []string{noID("<section>", "aria-labelledby", "t")}},
		{"a controlled element", sitePage(`<button aria-controls="p">a</button>`), []string{noID("<button>", "aria-controls", "p")}},
		{"a skip link in capitals", sitePage(`<A HREF="#main">Skip</A>`), []string{noID("<a>", "href", "main")}},
		{"a page in capitals", `<!DOCTYPE html><HTML><BODY><LABEL FOR="name">Name</LABEL></BODY></HTML>`, []string{noID("<label>", "for", "name")}},
		{"an ID in capitals", sitePage(`<label for="name">Name</label><input ID="name">`), nil},
		{"a fragment's may be on the page around it", `<button popovertarget="menu">a</button><label for="name">Name</label>`, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ciderui.CheckMarkup(tc.html); !slices.Equal(got, tc.want) {
				t.Errorf("CheckMarkup(%s)\nreported %q\nwant     %q", tc.html, got, tc.want)
			}
		})
	}
}

func TestCheckMarkupRefusesAnIDTwiceOrEmptyOnAPageOrAFragment(t *testing.T) {
	cases := []markupCase{
		{"an id on two elements", sitePage(`<main id="main">a</main><section id="main">b</section>`), []string{takenID(`<section id="main">`, "main", `<main id="main">`)}},
		{"a third copy in capitals still names the first", sitePage(`<h2 class="cui-headline" id="a">1</h2><p id="a">2</p><DIV ID="a">3</DIV>`), []string{takenID(`<p id="a">`, "a", `<h2 id="a">`), takenID(`<div id="a">`, "a", `<h2 id="a">`)}},
		{"a reference to a duplicate id is not also reported missing", sitePage(`<a href="#main">Skip</a><main id="main">a</main><div id="main">b</div>`), []string{takenID(`<div id="main">`, "main", `<main id="main">`)}},
		{"an empty id is refused, not taken as a duplicate", sitePage(`<div id="">a</div><p id="">b</p>`), []string{"<div>: " + emptyID, "<p>: " + emptyID}},
		{"id written twice on one element is reported once", sitePage(`<div id="a" id="a">a</div>`), []string{`<div id="a">: id is written twice, and the browser keeps the first: write it once`}},
		{"a fragment holds an id once too", `<input id="a"><input id="a">`, []string{takenID(`<input id="a">`, "a", `<input id="a">`)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ciderui.CheckMarkup(tc.html); !slices.Equal(got, tc.want) {
				t.Errorf("CheckMarkup(%s)\nreported %q\nwant     %q", tc.html, got, tc.want)
			}
		})
	}
}

// a site page may hold several h1s; a console page's one h1 is its ConsoleContent's Title
func TestCheckMarkupHoldsOnlyAConsolePageToOneH1(t *testing.T) {
	cases := []markupCase{
		{"a site page of two h1s", sitePage(`<h1>Store</h1><h1>Mac</h1>`), nil},
		{"a fragment of two h1s", `<h1>Store</h1><h1>Mac</h1>`, nil},
		{"a console page of two h1s", page(pageDoc{stylesheet: string(ciderui.ConsoleStylesheet()), body: `<h1>Jobs</h1><h1>Builds</h1>`}), []string{"<h1>: a console page has one h1, its ConsoleContent's Title: write this title as a console.ConsoleSection's, whose heading is an h2"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ciderui.CheckMarkup(tc.html); !slices.Equal(got, tc.want) {
				t.Errorf("CheckMarkup(%s)\nreported %q\nwant     %q", tc.html, got, tc.want)
			}
		})
	}
}
