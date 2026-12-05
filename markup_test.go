package ciderui

import (
	"slices"
	"testing"
)

func TestASCIIFolding(t *testing.T) {
	t.Parallel()

	cases := []struct {
		input string
		want  string
	}{
		{input: "div", want: "div"},
		{input: "DIV", want: "div"},
		{input: "DATA-Color", want: "data-color"},
		{input: "ſcript", want: "ſcript"},
		{input: "Klass", want: "Klass"},
	}
	for _, tc := range cases {
		if got := asciiLower(tc.input); got != tc.want {
			t.Errorf("asciiLower(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestScanHTML(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		html string
		want []startTag
	}{
		{
			name: "comments with gt and fake tags",
			html: `<!-- a > <b class="x"> --><SPAN CLASS="cui-a">ok</SPAN><!-- unclosed <i class="y">`,
			want: []startTag{
				{
					name:  "SPAN",
					lower: "span",
					attrs: []htmlAttr{
						{name: "CLASS", lower: "class", value: "cui-a", hasValue: true},
					},
				},
			},
		},
		{
			name: "non-tag angles doctype closing tags and trailing lt",
			html: `<!DOCTYPE html>1 < 2 <3 </p><div data-a="x&amp;y">ok</div><`,
			want: []startTag{
				{
					name:  "div",
					lower: "div",
					attrs: []htmlAttr{
						{name: "data-a", lower: "data-a", value: "x&amp;y", hasValue: true},
					},
				},
			},
		},
		{
			name: "slashes whitespace stray equals bare empty and unquoted url",
			html: "<IMG/hidden/alt=\"\"/= /src=/a/b/c.png\t\n\r\fdata-bare>",
			want: []startTag{
				{
					name:  "IMG",
					lower: "img",
					attrs: []htmlAttr{
						{name: "hidden", lower: "hidden", value: "", hasValue: false},
						{name: "alt", lower: "alt", value: "", hasValue: true},
						{name: "src", lower: "src", value: "/a/b/c.png", hasValue: true},
						{name: "data-bare", lower: "data-bare", value: "", hasValue: false},
					},
				},
			},
		},
		{
			name: "an unquoted value ends at the tag's end",
			html: `<input value=x>`,
			want: []startTag{
				{
					name:  "input",
					lower: "input",
					attrs: []htmlAttr{
						{name: "value", lower: "value", value: "x", hasValue: true},
					},
				},
			},
		},
		{
			name: "truncated unclosed quote at eof",
			html: `<b id='one' class="cui-badg`,
			want: []startTag{
				{
					name:  "b",
					lower: "b",
					attrs: []htmlAttr{
						{name: "id", lower: "id", value: "one", hasValue: true},
						{name: "class", lower: "class", value: "cui-badg", hasValue: true},
					},
				},
			},
		},
		{
			name: "truncated trailing equals at eof",
			html: `<b class=`,
			want: []startTag{
				{
					name:  "b",
					lower: "b",
					attrs: []htmlAttr{
						{name: "class", lower: "class", value: "", hasValue: true},
					},
				},
			},
		},
		{
			name: "script and style raw text skip including unicode long-s non-fold",
			html: `<SCRIPT type="module">const s = '</b></ſcript><a class="bad">';</script><STYLE>/* <i class="bad"> */</style><p>`,
			want: []startTag{
				{
					name:  "SCRIPT",
					lower: "script",
					attrs: []htmlAttr{
						{name: "type", lower: "type", value: "module", hasValue: true},
					},
				},
				{name: "STYLE", lower: "style", attrs: nil},
				{name: "p", lower: "p", attrs: nil},
			},
		},
		{
			name: "a script's own closing tag in capitals ends it where it is written",
			html: `<script>x</SCRIPT><a class="bad">y</script><p>`,
			want: []startTag{
				{name: "script", lower: "script", attrs: nil},
				{
					name:  "a",
					lower: "a",
					attrs: []htmlAttr{
						{name: "class", lower: "class", value: "bad", hasValue: true},
					},
				},
				{name: "p", lower: "p", attrs: nil},
			},
		},
		{
			name: "unclosed script skips rest of document",
			html: `<script>let a = 1;<div class="bad">`,
			want: []startTag{
				{name: "script", lower: "script", attrs: nil},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := scanHTML(tc.html)
			equal := slices.EqualFunc(got, tc.want, func(left, right startTag) bool {
				return left.name == right.name && left.lower == right.lower && slices.Equal(left.attrs, right.attrs)
			})
			if !equal {
				t.Errorf("scanHTML(%q) = %+v, want %+v", tc.html, got, tc.want)
			}
		})
	}
}

// @invariant: a kit small enough that each rule checkMarkup applies shows in a row's message alone, where the
// kit's own sheets hold several in one rule; checkMarkup takes it where CheckMarkup reads the kit
func syntheticKit() markupKit {
	return buildKit(kitSources{
		siteHref:    "/s.css",
		consoleHref: "/c.css",
		sharedCSS: []string{`@utility cui-body { font-size: 17px; }
			@utility cui-kicker { font-weight: 500; &[data-tone="warm"] { letter-spacing: .02em; } }`},
		siteCSS: []string{
			`.cui-btn[data-size="sm"], .cui-btn[data-size="lg"] { display: inline-flex; }`,
		},
		consoleCSS: []string{`
			.cui-console-banner[data-color="error"], .cui-console-banner[data-color="info"] { display: flex; }
			.cui-console-box[data-flag], .cui-console-box[data-mode="compact"] { display: block; }
			.cui-console-box[data-mode="compact"] { padding: 0; }
			.cui-console-flags:not([data-empty-only]) { opacity: 0; }
			.cui-console-strip[data-tone='warm']>.cui-console-icon[data-size="sm"] { display: block; }
			.cui-console-tag[data-kind="new"]:where(.cui-console-chip[data-tone="warm"]) { border: 0; }
			.cui-console-tile { @media (width < 640px) { &[data-align="start"] { gap: 0; } } }
			.cui-console-list[data-density="compact"] { .cui-console-row[data-size="sm"] { display: flex; } }
			.cui-console-pill[data-tone="a,b"], .cui-console-dot[data-state="on"] { outline: 0; }`},
		themeCSS: `@theme inline {
			--text-color-secondary: var(--cui-set-text-secondary);
			--background-color-alt: var(--cui-set-bg-alt);
			--color-divider: var(--cui-set-divider);
		}`,
		siteSetCSS:    `:root { --cui-set-text-secondary: var(--cui-c-text-2); --cui-set-bg-alt: var(--cui-c-shared); --cui-set-divider: var(--cui-c-divider); }`,
		consoleSetCSS: `:root { --cui-set-text-secondary: var(--cui-c-console-2); --cui-set-bg-alt: var(--cui-c-shared); --cui-set-divider: var(--cui-c-console-div); }`,
	})
}

type markupRow struct {
	name string
	html string
	want []string
}

func sitePage(body string) string {
	return `<html><head><link rel="stylesheet" href="/s.css"></head><body>` + body + `</body></html>`
}

func consolePage(body string) string {
	return `<html><head><link rel="stylesheet" href="/c.css"></head><body>` + body + `</body></html>`
}

func TestCheckMarkupPassesAKitPartWithTheValuesItsRulesSelect(t *testing.T) {
	t.Parallel()

	kit := syntheticKit()
	for _, row := range []markupRow{
		{name: "a part with a value its rule selects, and a data-* of the page's own", html: `<button class="cui-btn" data-size="sm" data-custom="ignored">ok</button>`, want: nil},
		{name: "a part whose rule selects any value", html: `<div class="cui-console-box" data-flag="anything"></div>`, want: nil},
		{name: "an element both of a compound rule's classes are on", html: `<div class="cui-console-tag cui-console-chip" data-kind="new" data-tone="warm"></div>`, want: nil},
		{name: "a value a compound rule selects through its first class alone", html: `<div class="cui-console-tag" data-tone="warm"></div>`, want: nil},
		{name: "a utility", html: `<p class="cui-kicker cui-body">x</p>`, want: nil},
		{name: "a color the page names by the set's utility", html: consolePage(`<p class="text-secondary bg-alt">x</p>`), want: nil},
		{name: "a color utility of another slot than the set's", html: consolePage(`<p class="text-(--cui-mine)">x</p>`), want: nil},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.html); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want no problem", row.html, got)
			}
		})
	}
}

func TestCheckMarkupNamesTheUtilityForAColorWrittenByItsSlot(t *testing.T) {
	t.Parallel()

	kit := syntheticKit()
	var rows []markupRow
	for _, prefix := range []string{"text", "bg", "border", "outline", "decoration", "fill", "stroke", "ring", "divide", "accent", "caret"} {
		rows = append(rows, markupRow{
			name: prefix + " of the console set's divider",
			html: consolePage(`<p class="` + prefix + `-(--cui-c-console-div)">x</p>`),
			want: []string{`class "` + prefix + `-(--cui-c-console-div)" on <p class="` + prefix + `-(--cui-c-console-div)">: write ` + prefix + `-divider, the set's name for this color`},
		})
	}
	rows = append(rows,
		markupRow{
			name: "a slot with variants and an opacity, keeping both",
			html: consolePage(`<p class="md:text-(--cui-c-console-2)/80">x</p>`),
			want: []string{`class "md:text-(--cui-c-console-2)/80" on <p class="md:text-(--cui-c-console-2)/80">: write md:text-secondary/80, the set's name for this color`},
		},
		markupRow{
			name: "a fragment takes either set's utility",
			html: `<p class="bg-(--cui-c-shared)">x</p>`,
			want: []string{`class "bg-(--cui-c-shared)" on <p class="bg-(--cui-c-shared)">: write bg-alt, the set's name for this color`},
		},
	)
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.html); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesTheOtherSetsClassByThePageStylesheet(t *testing.T) {
	t.Parallel()

	kit := syntheticKit()
	for _, row := range []markupRow{
		{
			name: "a site class on a console page",
			html: consolePage(`<button class="cui-btn">Save</button>`),
			want: []string{`class "cui-btn" on <button class="cui-btn">: a site class; this page links the console stylesheet`},
		},
		{
			name: "a console class on a site page",
			html: sitePage(`<div class="cui-console-banner">x</div>`),
			want: []string{`class "cui-console-banner" on <div class="cui-console-banner">: a console class; this page links the site stylesheet`},
		},
		{
			name: "a fragment with no stylesheet takes either set's class",
			html: `<button class="cui-btn" data-size="sm"></button><div class="cui-console-banner" data-color="info"></div>`,
			want: nil,
		},
		{
			name: "a link in the text to a stylesheet is not the page's",
			html: `<a href="/c.css">a</a><button class="cui-btn" data-size="sm">a</button>`,
			want: nil,
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.html); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesAClassNeitherSetHoldsNamingTheNearest(t *testing.T) {
	t.Parallel()

	kit := syntheticKit()
	for _, row := range []markupRow{
		{
			name: "a typo in a fragment",
			html: `<button class="cui-bnt">Save</button>`,
			want: []string{`class "cui-bnt" on <button class="cui-bnt">: ciderui has no such class; did you mean cui-btn`},
		},
		{
			name: "the set's stylesheet is named on a page",
			html: consolePage(`<div class="cui-console-baner"></div>`),
			want: []string{`class "cui-console-baner" on <div class="cui-console-baner">: the console stylesheet this page links has no such class; did you mean cui-console-banner`},
		},
		{
			name: "a class with a part's name and more, beyond two edits, names the part's classes",
			html: consolePage(`<div class="cui-console-box-wide"></div>`),
			want: []string{`class "cui-console-box-wide" on <div class="cui-console-box-wide">: the console stylesheet this page links has no such class; the only cui-console-box class is cui-console-box`},
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.html); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesAClassWithNoDefaultWrittenWithoutItsAttribute(t *testing.T) {
	t.Parallel()

	kit := syntheticKit()
	for _, row := range []markupRow{
		{
			name: "a class with no default, without its attribute",
			html: `<div class="cui-console-banner"></div>`,
			want: []string{`class "cui-console-banner" on <div class="cui-console-banner">: write data-color "error" or "info"; it has no default`},
		},
		{
			name: "the same class with its attribute",
			html: `<div class="cui-console-banner" data-color="info"></div>`,
			want: nil,
		},
		{
			name: "a class with a default needs no attribute",
			html: `<div class="cui-console-box"></div>`,
			want: nil,
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.html); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesADataValueNoRuleSelectsForItsClasses(t *testing.T) {
	t.Parallel()

	kit := syntheticKit()
	for _, row := range []markupRow{
		{
			name: "a value beyond a defaulted class's, which are sorted and named once",
			html: `<button class="cui-btn" data-size="xl"></button>`,
			want: []string{`data-size="xl" on <button class="cui-btn">: cui-btn takes data-size "lg" or "sm", or none for its default`},
		},
		{
			name: "a value beyond a class's that has no default",
			html: `<div class="cui-console-banner" data-color="purple"></div>`,
			want: []string{`data-color="purple" on <div class="cui-console-banner">: cui-console-banner takes data-color "error" or "info"`},
		},
		{
			name: "an attribute no class of the element's rule selects, naming what each takes",
			html: `<div class="cui-console-box" data-color="error"></div>`,
			want: []string{`data-color="error" on <div class="cui-console-box">: none of its classes takes data-color; cui-console-box takes data-flag; cui-console-box takes data-mode "compact"`},
		},
		{
			name: "a value a rule selects only when negated",
			html: `<div class="cui-console-flags" data-empty-only="x"></div>`,
			want: []string{`data-empty-only="x" on <div class="cui-console-flags">: cui-console-flags takes data-empty-only "", or none for its default`},
		},
		{
			name: "the left side of a descendant rule, its value single-quoted",
			html: `<div class="cui-console-strip" data-tone="cold"></div>`,
			want: []string{`data-tone="cold" on <div class="cui-console-strip">: cui-console-strip takes data-tone "warm", or none for its default`},
		},
		{
			name: "the right side of a descendant rule",
			html: `<div class="cui-console-icon" data-size="lg"></div>`,
			want: []string{`data-size="lg" on <div class="cui-console-icon">: cui-console-icon takes data-size "sm", or none for its default`},
		},
		{
			name: "one side's attribute is not the other side's",
			html: `<div class="cui-console-icon" data-tone="warm"></div>`,
			want: []string{`data-tone="warm" on <div class="cui-console-icon">: none of its classes takes data-tone; cui-console-icon takes data-size "sm"`},
		},
		{
			name: "a value a rule nested under a media query selects",
			html: `<div class="cui-console-tile" data-align="center"></div>`,
			want: []string{`data-align="center" on <div class="cui-console-tile">: cui-console-tile takes data-align "start", or none for its default`},
		},
		{
			name: "the outer rule of a nested one, selecting on its own attribute",
			html: `<div class="cui-console-list" data-density="cozy"></div>`,
			want: []string{`data-density="cozy" on <div class="cui-console-list">: cui-console-list takes data-density "compact", or none for its default`},
		},
		{
			name: "a rule nested under another",
			html: `<div class="cui-console-row" data-size="lg"></div>`,
			want: []string{`data-size="lg" on <div class="cui-console-row">: cui-console-row takes data-size "sm", or none for its default`},
		},
		{
			name: "the nested rule's attribute is not the outer rule's",
			html: `<div class="cui-console-row" data-density="compact"></div>`,
			want: []string{`data-density="compact" on <div class="cui-console-row">: none of its classes takes data-density; cui-console-row takes data-size "sm"`},
		},
		{
			name: "a value the rule nested in a utility selects",
			html: `<span class="cui-kicker" data-tone="cold">x</span>`,
			want: []string{`data-tone="cold" on <span class="cui-kicker">: cui-kicker takes data-tone "warm", or none for its default`},
		},
		{
			name: "a value with a comma in it, before a selector list's comma",
			html: `<span class="cui-console-pill" data-tone="a"></span>`,
			want: []string{`data-tone="a" on <span class="cui-console-pill">: cui-console-pill takes data-tone "a,b", or none for its default`},
		},
		{
			name: "the selector after a list's comma",
			html: `<span class="cui-console-dot" data-state="off"></span>`,
			want: []string{`data-state="off" on <span class="cui-console-dot">: cui-console-dot takes data-state "on", or none for its default`},
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.html); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesAnAriaStateValueARIALacks(t *testing.T) {
	t.Parallel()

	kit := syntheticKit()
	for _, row := range []markupRow{
		{
			name: "a value of no state",
			html: `<div class="cui-btn" aria-expanded="bogus">plain</div>`,
			want: []string{`aria-expanded="bogus" on <div class="cui-btn">: not a value of aria-expanded ("false" or "true")`},
		},
		{
			name: "a state of three values, named with or",
			html: `<div class="cui-btn" aria-pressed="maybe">plain</div>`,
			want: []string{`aria-pressed="maybe" on <div class="cui-btn">: not a value of aria-pressed ("false", "mixed" or "true")`},
		},
		{
			name: "a bare state attribute",
			html: `<div class="cui-btn" aria-expanded>plain</div>`,
			want: []string{`aria-expanded on <div class="cui-btn">: not a value of aria-expanded ("false" or "true")`},
		},
		{
			name: "on an element with no cui-* class, the page's own",
			html: `<div data-size="invalid" aria-expanded="bogus">plain</div>`,
			want: nil,
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.html); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesAnAttributeWrittenTwice(t *testing.T) {
	t.Parallel()

	kit := syntheticKit()
	for _, row := range []markupRow{
		{
			name: "in another case, on a part",
			html: `<DIV class="cui-btn" id="dup" ID="ignored">x</DIV>`,
			want: []string{`ID on <DIV class="cui-btn">: written twice, and the browser keeps the first`},
		},
		{
			name: "in the same case, on an element with no cui-* class",
			html: `<div class="page" data-x="1" data-x="2">x</div>`,
			want: []string{`data-x on <div class="page">: written twice, and the browser keeps the first`},
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.html); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesADuplicateIDOnAPage(t *testing.T) {
	t.Parallel()

	kit := syntheticKit()
	for _, row := range []markupRow{
		{
			name: "an id on two elements of a page",
			html: `<html><body><p id="dup"></p><p id="dup"></p></body></html>`,
			want: []string{`id="dup" on <p>: already on <p>`},
		},
		{
			name: "a second id on one element is no id for a reference",
			html: `<html><body><div id="a" ID="b"></div><label for="b">x</label></body></html>`,
			want: []string{`ID on <div>: written twice, and the browser keeps the first`, `for="b" on <label>: this page has no id "b"`},
		},
		{
			name: "an empty id, on each element that writes one",
			html: `<html><body><div id=""></div><p id=""></p></body></html>`,
			want: nil,
		},
		{
			name: "a fragment's two specimens",
			html: `<input id="a"><input id="a">`,
			want: nil,
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.html); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesAReferenceToAnIDThePageLacks(t *testing.T) {
	t.Parallel()

	kit := syntheticKit()
	for _, row := range []markupRow{
		{
			name: "an output's for is a list of ids",
			html: `<html><body><input id="a"><output for="a b"></output></body></html>`,
			want: []string{`for="a b" on <output>: this page has no id "b"`},
		},
		{
			name: "a label's for is one id",
			html: `<html><body><input id="a"><input id="b"><label for="a b"></label></body></html>`,
			want: []string{`for="a b" on <label>: this page has no id "a b"`},
		},
		{
			name: "a button's form is one id",
			html: `<html><body><input id="a"><input id="b"><button form="a b"></button></body></html>`,
			want: []string{`form="a b" on <button>: this page has no id "a b"`},
		},
		{
			name: "each id of an aria list",
			html: `<html><body><div id="ok"></div><button aria-labelledby="ok m1"></button></body></html>`,
			want: []string{`aria-labelledby="ok m1" on <button>: this page has no id "m1"`},
		},
		{
			name: "a popover's target and a command's",
			html: `<html><body><button popovertarget="p" commandfor="c"></button></body></html>`,
			want: []string{`popovertarget="p" on <button>: this page has no id "p"`, `commandfor="c" on <button>: this page has no id "c"`},
		},
		{
			name: "a link to a fragment",
			html: `<html><body><a href="#c">go</a></body></html>`,
			want: []string{`href="#c" on <a>: this page has no id "c"`},
		},
		{
			name: "a link to the top, or to another page's fragment",
			html: `<html><body><a href="#">top</a><a href="/x#y">y</a></body></html>`,
			want: nil,
		},
		{
			name: "a fragment's may be on the page around it",
			html: `<label for="missing">x</label>`,
			want: nil,
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.html); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestNearestClassNamesTheNearestWithinTwoEdits(t *testing.T) {
	t.Parallel()

	sorted := []string{"cui-btx", "cui-btn", "cui-console-tab", "cui-console-tabs"}
	for _, row := range []struct{ class, want string }{
		{"cui-btnz", "; did you mean cui-btn"},
		{"cui-bty", "; did you mean cui-btx"},
		{"cui-bt", "; did you mean cui-btx"},
		{"cui-console-tabz", "; did you mean cui-console-tab"},
		{"cui-console-tzz", "; did you mean cui-console-tab"},
		{"cui-console-zzz", ""},
	} {
		if got := nearestClass(row.class, sorted); got != row.want {
			t.Errorf("nearestClass(%q) = %q, want %q", row.class, got, row.want)
		}
	}
}

func TestPartClassesHintNamesTheClassesOfThePart(t *testing.T) {
	t.Parallel()

	sorted := []string{"cui-card", "cui-console-tab", "cui-console-tabs", "cui-list", "cui-list-row"}
	for _, row := range []struct{ class, want string }{
		{"cui-card-zzzzzx", "; the only cui-card class is cui-card"},
		{"cui-list-zzzzzx", "; the cui-list classes are cui-list and cui-list-row"},
		{"cui-console-tab-zzzzzx", "; the only cui-console-tab class is cui-console-tab"},
		{"cui-unknown-zzzzzx", ""},
	} {
		if got := partClassesHint(row.class, sorted); got != row.want {
			t.Errorf("partClassesHint(%q) = %q, want %q", row.class, got, row.want)
		}
	}
}

func TestRequiredDataAttrsFailOnAClassNoRuleSelectsAValueOn(t *testing.T) {
	t.Parallel()

	const head = `a part's class names a required attribute that no rule of the kit's stylesheets selects a value on: `
	const tail = ` (requiredDataAttr in markup.go): write a rule that selects one, .<class>[<attribute>="…"], or take the class out of requiredDataAttr`
	for _, row := range []struct {
		name       string
		consoleCSS string
		panicsWith string
	}{
		{
			name:       "two classes without a rule, named in order",
			consoleCSS: `.cui-console-banner[data-color="info"] { display: flex; }`,
			panicsWith: head + `cui-console-empty's data-size, cui-console-strip-mark's data-state` + tail,
		},
		{
			name:       "a rule that selects the attribute but no value",
			consoleCSS: `.cui-console-banner[data-color="info"], .cui-console-empty[data-size], .cui-console-strip-mark[data-state="on"] { display: flex; }`,
			panicsWith: head + `cui-console-empty's data-size` + tail,
		},
		{
			name:       "a rule that selects a value on each",
			consoleCSS: `.cui-console-banner[data-color="info"], .cui-console-empty[data-size="sm"], .cui-console-strip-mark[data-state="on"] { display: flex; }`,
			panicsWith: "",
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			kit := buildKit(kitSources{siteHref: "/s.css", consoleHref: "/c.css", consoleCSS: []string{row.consoleCSS}})
			got := func() (recovered any) {
				defer func() { recovered = recover() }()
				requireDataAttrs(kit.sets[setBoth])
				return nil
			}()
			if row.panicsWith == "" && got != nil || row.panicsWith != "" && got != row.panicsWith {
				t.Errorf("requireDataAttrs on a kit whose console rules are %s panicked with %v, want %q", row.consoleCSS, got, row.panicsWith)
			}
		})
	}
}
