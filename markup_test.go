package ciderui

import (
	"slices"
	"testing"
)

func TestASCIILowerLowercasesTheCapitalLettersOfASCIIAlone(t *testing.T) {
	t.Parallel()

	cases := []struct {
		input string
		want  string
	}{
		{input: "div", want: "div"},
		{input: "DIV", want: "div"},
		{input: "DATA-Color", want: "data-color"},
		{input: "Z", want: "z"},
		{input: "ſcript", want: "ſcript"},
		{input: "Klass", want: "Klass"},
	}
	for _, tc := range cases {
		if got := asciiLower(tc.input); got != tc.want {
			t.Errorf("asciiLower(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestScanHTMLReadsStartTagsAsABrowserDoes(t *testing.T) {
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

// rules each built stylesheet holds, as the root's stylesheets give both: one names a class of one set, in the form Tailwind builds
const syntheticSharedCSS = `@layer base{.cui-btn,.cui-console-box{outline:0}.cui-btn[data-touch=wide]{min-height:44px}}` +
	`@layer utilities{.cui-body{font-size:17px}.cui-kicker{font-weight:500}.cui-kicker[data-tone=warm]{letter-spacing:.02em}.max-w-\[460px\]{max-width:460px}}`

// a kit small enough that each rule checkMarkup applies shows in a row's message alone, where the
// kit's own sheets hold several in one rule; checkMarkup takes it where CheckMarkup reads the kit
func syntheticKit(t *testing.T) facts {
	t.Helper()
	kit, err := deriveFacts(kitSources{
		siteHref:    "/s.css",
		consoleHref: "/c.css",
		siteCSS: `/*! a comment's apostrophe */@layer theme{:root,:host{--font-mono:ui-monospace, "Courier New"}}` + syntheticSharedCSS +
			`@layer components{.cui-btn[data-size=sm],.cui-btn[data-size=lg]{display:inline-flex}}` +
			`@font-face{font-family:Inter;src:url(fonts/Inter.woff2)format("woff2")}` +
			`:root{--cui-set-text-secondary:var(--cui-c-text-2);--cui-set-bg-alt:var(--cui-c-shared);--cui-set-divider:var(--cui-c-divider)}`,
		consoleCSS: syntheticSharedCSS + `@layer components{` +
			`.cui-console-banner[data-color=error],.cui-console-banner[data-color=info]{display:flex}` +
			`.cui-console-empty[data-size=sm]{gap:0}` +
			`.cui-console-box[data-flag],.cui-console-box[data-mode=compact]{display:block}` +
			`.cui-console-box[data-mode=compact]{padding:0}` +
			`.cui-console-box[data-flag] :where(td:not([data-label]),td[data-label=""]):before{content:"}"}` +
			`.cui-console-box :where(a:not([class*=cui-])):lang(zh){color:red}` +
			`.cui-console-box:has(>.cui-console-lid[data-turn=half]) a:not(.cui-console-plain){color:red}` +
			`.cui-console-note[data-kind=v\ w]{color:red}` +
			`.cui-console-slot::slotted(.cui-console-ghost){color:red}` +
			`@container (min-width:28rem){.cui-console-tile:nth-child(2):dir(rtl):is(.cui-console-slot)[data-align=end]{gap:0}}` +
			`@property --tw-align{syntax:"*";inherits:false;initial-value:0}` +
			`.cui-console-shelf[data-tone=warm]>.cui-console-icon[data-size=sm]{display:block}` +
			`.cui-console-tag[data-kind=new]:where(.cui-console-chip[data-tone=warm]){border:0}` +
			`:is(.cui-console-knob,.cui-console-dial)[data-turn=half]{rotate:180deg}` +
			`@media (width<640px){.cui-console-tile[data-align=start]{gap:0}}` +
			`.cui-console-list[data-density=compact] .cui-console-row[data-size=sm]{display:flex}` +
			`.cui-console-pill[data-tone="a,b"],.cui-console-dot[data-state=on]{outline:0}}` +
			`@keyframes cui-turn{to{rotate:360deg}}` +
			`:root{--cui-set-text-secondary:var(--cui-c-console-2);--cui-set-bg-alt:var(--cui-c-shared);--cui-set-divider:var(--cui-c-console-div)}`,
		themeCSS: `/* a comment's apostrophe */
			@custom-variant dark (&:where(.cui-dark, .cui-dark *));
			@theme { --breakpoint-md: 735px; }
			@theme inline {
				--font-sans: var(--cui-font);
				--text-color-secondary: var(--cui-set-text-secondary);
				--background-color-alt: var(--cui-set-bg-alt);
				--color-divider: var(--cui-set-divider);
			}`,
	})
	if err != nil {
		t.Fatalf("deriveFacts on the synthetic kit: %v", err)
	}
	return kit
}

type markupRow struct {
	name string
	set  sheetSet
	page bool
	html string
	want []string
}

func TestCheckMarkupPassesAKitPartWithTheValuesItsRulesSelect(t *testing.T) {
	t.Parallel()

	kit := syntheticKit(t)
	for _, row := range []markupRow{
		{name: "a part with a value its rule selects, and a data-* of the page's own", html: `<button class="cui-btn" data-size="sm" data-custom="ignored">ok</button>`, want: nil},
		{name: "a part whose rule selects any value", html: `<div class="cui-console-box" data-flag="anything"></div>`, want: nil},
		{name: "an element both of a compound rule's classes are on", html: `<div class="cui-console-tag cui-console-chip" data-kind="new" data-tone="warm"></div>`, want: nil},
		{name: "a value a compound rule selects through its first class alone", html: `<div class="cui-console-tag" data-tone="warm"></div>`, want: nil},
		{name: "a utility", html: `<p class="cui-kicker cui-body">x</p>`, want: nil},
		{name: "a utility both stylesheets hold, on a site page", set: setSite, html: `<p class="cui-body">x</p>`, want: nil},
		{name: "a utility both stylesheets hold, on a console page", set: setConsole, html: `<p class="cui-body">x</p>`, want: nil},
		{name: "a class a rule names inside :has() or :not() alone, with the value the rule selects", html: `<i class="cui-console-lid" data-turn="half"></i>`, want: nil},

		{name: "a value with a space, as the build escapes it", html: `<p class="cui-console-note" data-kind="v w"></p>`, want: nil},
		{name: "a value a rule under a container query selects, on a variant's class, in either direction", html: `<div class="cui-console-slot" data-align="end"></div>`, want: nil},
		{name: "a value a rule selects on either class of an :is()", html: `<i class="cui-console-knob" data-turn="half"></i><i class="cui-console-dial" data-turn="half"></i>`, want: nil},
		{name: "a data-* a rule selects on an element with no kit class is the page's own", html: `<td class="cui-body" data-label="x" data-empty></td>`, want: nil},
		{name: "a data-* the other set's rules alone select is the page's own", set: setSite, html: `<p class="cui-body" data-color="purple">x</p>`, want: nil},
		{name: "a data-* a rule both stylesheets hold selects on the other set's class is the page's own", set: setConsole, html: `<p class="cui-body" data-touch="x">x</p>`, want: nil},
		{name: "a color the page names by the set's utility", set: setConsole, html: `<p class="text-secondary bg-alt">x</p>`, want: nil},
		{name: "a color utility of another slot than the set's", set: setConsole, html: `<p class="text-(--cui-mine)">x</p>`, want: nil},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.set, row.page, scanHTML(row.html)); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want no problem", row.html, got)
			}
		})
	}
}

func TestCheckMarkupNamesTheUtilityForAColorWrittenByItsSlot(t *testing.T) {
	t.Parallel()

	kit := syntheticKit(t)
	var rows []markupRow
	for _, prefix := range []string{"text", "bg", "border", "outline", "decoration", "fill", "stroke", "ring", "divide", "accent", "caret"} {
		rows = append(rows, markupRow{
			name: prefix + " of the console set's divider",
			set:  setConsole, html: `<p class="` + prefix + `-(--cui-c-console-div)">x</p>`,
			want: []string{`class "` + prefix + `-(--cui-c-console-div)" on <p class="` + prefix + `-(--cui-c-console-div)">: write ` + prefix + `-divider, the set's name for this color`},
		})
	}
	rows = append(rows,
		markupRow{
			name: "a slot with variants and an opacity, keeping both",
			set:  setConsole, html: `<p class="md:text-(--cui-c-console-2)/80">x</p>`,
			want: []string{`class "md:text-(--cui-c-console-2)/80" on <p class="md:text-(--cui-c-console-2)/80">: write md:text-secondary/80, the set's name for this color`},
		},
		markupRow{
			name: "a slot left unclosed is no slot",
			set:  setConsole, html: `<p class="text-(--cui-c-console-div">x</p>`,
			want: nil,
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
			if got := checkMarkup(kit, row.set, row.page, scanHTML(row.html)); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesTheOtherSetsClassByThePageStylesheet(t *testing.T) {
	t.Parallel()

	kit := syntheticKit(t)
	for _, row := range []markupRow{
		{
			name: "a site class on a console page",
			set:  setConsole, html: `<button class="cui-btn">Save</button>`,
			want: []string{`class "cui-btn" on <button class="cui-btn">: a site class; this page links the console stylesheet`},
		},
		{
			name: "a console class on a site page",
			set:  setSite, html: `<div class="cui-console-banner">x</div>`,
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
			if got := checkMarkup(kit, row.set, row.page, scanHTML(row.html)); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesAClassNeitherSetHoldsNamingTheNearest(t *testing.T) {
	t.Parallel()

	kit := syntheticKit(t)
	for _, row := range []markupRow{
		{
			name: "a typo in a fragment",
			html: `<button class="cui-bnt">Save</button>`,
			want: []string{`class "cui-bnt" on <button class="cui-bnt">: ciderui has no such class; did you mean cui-btn`},
		},
		{
			name: "the set's stylesheet is named on a page",
			set:  setConsole, html: `<div class="cui-console-baner"></div>`,
			want: []string{`class "cui-console-baner" on <div class="cui-console-baner">: the console stylesheet this page links has no such class; did you mean cui-console-banner`},
		},
		{
			name: "a class with a part's name and more, beyond two edits, names the part's classes",
			set:  setConsole, html: `<div class="cui-console-box-wide"></div>`,
			want: []string{`class "cui-console-box-wide" on <div class="cui-console-box-wide">: the console stylesheet this page links has no such class; the only cui-console-box class is cui-console-box`},
		},
		{
			name: "a class within two edits of the kit's and with a part's name, named as the typo",
			set:  setConsole, html: `<div class="cui-console-box-a"></div>`,
			want: []string{`class "cui-console-box-a" on <div class="cui-console-box-a">: the console stylesheet this page links has no such class; did you mean cui-console-box`},
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.set, row.page, scanHTML(row.html)); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesAClassWithNoDefaultWrittenWithoutItsAttribute(t *testing.T) {
	t.Parallel()

	kit := syntheticKit(t)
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
			name: "a class attribute written in capitals",
			html: `<div CLASS="cui-console-banner"></div>`,
			want: []string{`class "cui-console-banner" on <div class="cui-console-banner">: write data-color "error" or "info"; it has no default`},
		},
		{
			name: "a class with a default needs no attribute",
			html: `<div class="cui-console-box"></div>`,
			want: nil,
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.set, row.page, scanHTML(row.html)); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesADataValueNoRuleSelectsForItsClasses(t *testing.T) {
	t.Parallel()

	kit := syntheticKit(t)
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
			name: "an attribute on an element whose classes take none",
			html: `<a class="cui-console-plain" data-size="sm"></a>`,
			want: []string{`data-size="sm" on <a class="cui-console-plain">: none of its classes takes data-size`},
		},
		{
			name: "the left side of a child rule",
			html: `<div class="cui-console-shelf" data-tone="cold"></div>`,
			want: []string{`data-tone="cold" on <div class="cui-console-shelf">: cui-console-shelf takes data-tone "warm", or none for its default`},
		},
		{
			name: "the right side of a child rule",
			html: `<div class="cui-console-icon" data-size="lg"></div>`,
			want: []string{`data-size="lg" on <div class="cui-console-icon">: cui-console-icon takes data-size "sm", or none for its default`},
		},
		{
			name: "one side's attribute is not the other side's",
			html: `<div class="cui-console-icon" data-tone="warm"></div>`,
			want: []string{`data-tone="warm" on <div class="cui-console-icon">: none of its classes takes data-tone; cui-console-icon takes data-size "sm"`},
		},
		{
			name: "a value a rule under a media query selects",
			html: `<div class="cui-console-tile" data-align="center"></div>`,
			want: []string{`data-align="center" on <div class="cui-console-tile">: cui-console-tile takes data-align "end" or "start", or none for its default`},
		},
		{
			name: "the left side of a descendant rule",
			html: `<div class="cui-console-list" data-density="cozy"></div>`,
			want: []string{`data-density="cozy" on <div class="cui-console-list">: cui-console-list takes data-density "compact", or none for its default`},
		},
		{
			name: "the right side of a descendant rule",
			html: `<div class="cui-console-row" data-size="lg"></div>`,
			want: []string{`data-size="lg" on <div class="cui-console-row">: cui-console-row takes data-size "sm", or none for its default`},
		},
		{
			name: "a value beyond a utility's that both stylesheets hold",
			html: `<span class="cui-kicker" data-tone="cold">x</span>`,
			want: []string{`data-tone="cold" on <span class="cui-kicker">: cui-kicker takes data-tone "warm", or none for its default`},
		},
		{
			name: "a value with a comma in it, quoted, before a selector list's comma",
			html: `<span class="cui-console-pill" data-tone="a"></span>`,
			want: []string{`data-tone="a" on <span class="cui-console-pill">: cui-console-pill takes data-tone "a,b", or none for its default`},
		},
		{
			name: "the second class of a rule on two, a value beyond the one the rule selects on the first",
			html: `<div class="cui-console-chip" data-kind="old"></div>`,
			want: []string{`data-kind="old" on <div class="cui-console-chip">: cui-console-chip takes data-kind "new", or none for its default`},
		},
		{
			name: "one class of an :is(), a value beyond the one its rule selects",
			html: `<i class="cui-console-dial" data-turn="full"></i>`,
			want: []string{`data-turn="full" on <i class="cui-console-dial">: cui-console-dial takes data-turn "half", or none for its default`},
		},
		{
			name: "a class :has() names, a value beyond the one its rule selects",
			html: `<i class="cui-console-lid" data-turn="full"></i>`,
			want: []string{`data-turn="full" on <i class="cui-console-lid">: cui-console-lid takes data-turn "half", or none for its default`},
		},
		{
			name: "a value with a space, another value",
			html: `<p class="cui-console-note" data-kind="v"></p>`,
			want: []string{`data-kind="v" on <p class="cui-console-note">: cui-console-note takes data-kind "v w", or none for its default`},
		},
		{
			name: "a value a rule under a container query selects, another value",
			html: `<div class="cui-console-slot" data-align="start"></div>`,
			want: []string{`data-align="start" on <div class="cui-console-slot">: cui-console-slot takes data-align "end", or none for its default`},
		},
		{
			name: "a value neither of two classes takes, each named in one message",
			html: `<div class="cui-console-tag cui-console-chip" data-tone="cold"></div>`,
			want: []string{`data-tone="cold" on <div class="cui-console-tag cui-console-chip">: cui-console-tag takes data-tone "warm", or none for its default; cui-console-chip takes data-tone "warm", or none for its default`},
		},
		{
			name: "the selector after a list's comma",
			html: `<span class="cui-console-dot" data-state="off"></span>`,
			want: []string{`data-state="off" on <span class="cui-console-dot">: cui-console-dot takes data-state "on", or none for its default`},
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.set, row.page, scanHTML(row.html)); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesAnAriaStateValueARIALacks(t *testing.T) {
	t.Parallel()

	kit := syntheticKit(t)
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
			name: "an attribute written in capitals, named as the page wrote it",
			html: `<div class="cui-btn" ARIA-INVALID="maybe">plain</div>`,
			want: []string{`ARIA-INVALID="maybe" on <div class="cui-btn">: not a value of aria-invalid ("false", "grammar", "spelling" or "true")`},
		},
		{
			name: "on an element with no cui-* class, the page's own",
			html: `<div data-size="invalid" aria-expanded="bogus">plain</div>`,
			want: nil,
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.set, row.page, scanHTML(row.html)); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesAnAttributeWrittenTwice(t *testing.T) {
	t.Parallel()

	kit := syntheticKit(t)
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
			if got := checkMarkup(kit, row.set, row.page, scanHTML(row.html)); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesADuplicateIDOnAPage(t *testing.T) {
	t.Parallel()

	kit := syntheticKit(t)
	for _, row := range []markupRow{
		{
			name: "an id on two elements of a page",
			page: true, html: `<p id="dup"></p><p id="dup"></p>`,
			want: []string{`id="dup" on <p>: already on <p>`},
		},
		{
			name: "an id on two elements of different names, the first one named",
			page: true, html: `<p id="dup"></p><span class="cui-body" id="dup"></span>`,
			want: []string{`id="dup" on <span class="cui-body">: already on <p>`},
		},
		{
			name: "a second id on one element is no id for a reference",
			page: true, html: `<div id="a" ID="b"></div><label for="b">x</label>`,
			want: []string{`ID on <div>: written twice, and the browser keeps the first`, `for="b" on <label>: this page has no id "b"`},
		},
		{
			name: "an empty id, on each element that writes one",
			page: true, html: `<div id=""></div><p id=""></p>`,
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
			if got := checkMarkup(kit, row.set, row.page, scanHTML(row.html)); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestCheckMarkupRefusesAReferenceToAnIDThePageLacks(t *testing.T) {
	t.Parallel()

	kit := syntheticKit(t)
	for _, row := range []markupRow{
		{
			name: "an output's for is a list of ids",
			page: true, html: `<input id="a"><output for="a b"></output>`,
			want: []string{`for="a b" on <output>: this page has no id "b"`},
		},
		{
			name: "a label's for is one id",
			page: true, html: `<input id="a"><input id="b"><label for="a b"></label>`,
			want: []string{`for="a b" on <label>: this page has no id "a b"`},
		},
		{
			name: "a button's form is one id",
			page: true, html: `<input id="a"><input id="b"><button form="a b"></button>`,
			want: []string{`form="a b" on <button>: this page has no id "a b"`},
		},
		{
			name: "each id of an aria list",
			page: true, html: `<div id="ok"></div><button aria-labelledby="ok m1"></button>`,
			want: []string{`aria-labelledby="ok m1" on <button>: this page has no id "m1"`},
		},
		{
			name: "each id of an aria-describedby list, and the one aria-controls names",
			page: true, html: `<div id="ok"></div><p aria-describedby="ok m2" aria-controls="m3"></p>`,
			want: []string{`aria-describedby="ok m2" on <p>: this page has no id "m2"`, `aria-controls="m3" on <p>: this page has no id "m3"`},
		},
		{
			name: "a popover's target and a command's",
			page: true, html: `<button popovertarget="p" commandfor="c"></button>`,
			want: []string{`popovertarget="p" on <button>: this page has no id "p"`, `commandfor="c" on <button>: this page has no id "c"`},
		},
		{
			name: "a link to a fragment",
			page: true, html: `<a href="#c">go</a>`,
			want: []string{`href="#c" on <a>: this page has no id "c"`},
		},
		{
			name: "a link to the top, or to another page's fragment",
			page: true, html: `<a href="#">top</a><a href="/x#y">y</a>`,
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
			if got := checkMarkup(kit, row.set, row.page, scanHTML(row.html)); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

func TestDetectSetIsTheSetOfTheStylesheetThePageLinks(t *testing.T) {
	t.Parallel()

	kit := syntheticKit(t)
	for _, row := range []struct {
		name string
		html string
		want sheetSet
	}{
		{name: "the site stylesheet's link", html: `<link rel="stylesheet" href="/s.css">`, want: setSite},
		{name: "the console stylesheet's link", html: `<link rel="stylesheet" href="/c.css">`, want: setConsole},
		{name: "a stylesheet of the site's own", html: `<link rel="stylesheet" href="/own.css">`, want: setBoth},
		{name: "no stylesheet linked", html: `<p class="cui-btn"></p>`, want: setBoth},
		{name: "a link to a stylesheet in the text", html: `<a href="/c.css">a</a>`, want: setBoth},
		{name: "the kit's URL with a query, which is not byte for byte the kit's", html: `<link rel="stylesheet" href="/c.css?v=2">`, want: setBoth},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := detectSet(kit, scanHTML(row.html)); got != row.want {
				t.Errorf("detectSet on %s = %d, want %d", row.html, got, row.want)
			}
		})
	}
}

func TestIsPageIsTrueWhereTheMarkupHoldsAnHTMLTag(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		name string
		html string
		want bool
	}{
		{name: "an html element", html: `<html lang="en"><body></body></html>`, want: true},
		{name: "an html element in capitals, as HTML matches a tag's name", html: `<HTML><body></body></HTML>`, want: true},
		{name: "a doctype before a fragment", html: `<!doctype html><p id="a"></p>`, want: false},
		{name: "an html tag in a script's text", html: `<script>const t = "<html>";</script><p></p>`, want: false},
		{name: "an html tag in a comment", html: `<!-- <html> --><p></p>`, want: false},
		{name: "a body a page swapped in, with no html element around it", html: `<body><p id="a"></p><p id="a"></p></body>`, want: false},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := isPage(scanHTML(row.html)); got != row.want {
				t.Errorf("isPage on %s = %t, want %t", row.html, got, row.want)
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

func TestCheckMarkupPassesEachValueARIAHoldsForAStatefulAttribute(t *testing.T) {
	t.Parallel()

	kit := syntheticKit(t)
	for _, row := range []struct {
		attr   string
		values []string
	}{
		{"aria-checked", []string{"false", "mixed", "true"}},
		{"aria-current", []string{"date", "false", "location", "page", "step", "time", "true"}},
		{"aria-disabled", []string{"false", "true"}},
		{"aria-expanded", []string{"false", "true"}},
		{"aria-invalid", []string{"false", "grammar", "spelling", "true"}},
		{"aria-pressed", []string{"false", "mixed", "true"}},
		{"aria-selected", []string{"false", "true"}},
		{"aria-sort", []string{"ascending", "descending", "none", "other"}},
	} {
		for _, value := range row.values {
			html := `<div class="cui-btn" ` + row.attr + `="` + value + `">plain</div>`
			if got := checkMarkup(kit, setBoth, false, scanHTML(html)); len(got) != 0 {
				t.Errorf("checkMarkup(%s) = %q, want no problem: %s is a value ARIA holds for %s", html, got, value, row.attr)
			}
		}
	}
}

func TestEditDistanceCountsWhatItTakesToTurnOneIntoTheOther(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		source, target string
		want           int
	}{
		{"cui-btn", "cui-btn", 0},
		{"cui-btnz", "cui-btn", 1},
		{"cui-bt", "cui-btn", 1},
		{"cui-btx", "cui-btn", 1},
		{"cui-btn", "cui-console-btn", 8},
		{"ab", "b", 1},
		{"bbaa", "abba", 2},
	} {
		if got := editDistance(row.source, row.target); got != row.want {
			t.Errorf("editDistance(%q, %q) = %d, want %d", row.source, row.target, got, row.want)
		}
	}
}
