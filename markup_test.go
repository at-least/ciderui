package ciderui

import (
	"slices"
	"testing"
)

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
			if got := checkMarkup(kit, row.set, scanHTML(row.html)); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want no problem", row.html, got)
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
			want: []string{`<button class="cui-btn">: data-size="xl": cui-btn takes data-size "lg" or "sm", or none for its default`},
		},
		{
			name: "a value beyond a class's that has no default",
			html: `<div class="cui-console-banner" data-color="purple"></div>`,
			want: []string{`<div class="cui-console-banner">: data-color="purple": cui-console-banner takes data-color "error" or "info"`},
		},
		{
			name: "an attribute on an element whose classes take none",
			html: `<a class="cui-console-plain" data-size="sm"></a>`,
			want: []string{`<a class="cui-console-plain">: data-size="sm": none of its classes takes data-size`},
		},
		{
			name: "the left side of a child rule",
			html: `<div class="cui-console-shelf" data-tone="cold"></div>`,
			want: []string{`<div class="cui-console-shelf">: data-tone="cold": cui-console-shelf takes data-tone "warm", or none for its default`},
		},
		{
			name: "the right side of a child rule",
			html: `<div class="cui-console-icon" data-size="lg"></div>`,
			want: []string{`<div class="cui-console-icon">: data-size="lg": cui-console-icon takes data-size "sm", or none for its default`},
		},
		{
			name: "one side's attribute is not the other side's",
			html: `<div class="cui-console-icon" data-tone="warm"></div>`,
			want: []string{`<div class="cui-console-icon">: data-tone="warm": none of its classes takes data-tone; cui-console-icon takes data-size "sm"`},
		},
		{
			name: "a value a rule under a media query selects",
			html: `<div class="cui-console-tile" data-align="center"></div>`,
			want: []string{`<div class="cui-console-tile">: data-align="center": cui-console-tile takes data-align "end" or "start", or none for its default`},
		},
		{
			name: "the left side of a descendant rule",
			html: `<div class="cui-console-list" data-density="cozy"></div>`,
			want: []string{`<div class="cui-console-list">: data-density="cozy": cui-console-list takes data-density "compact", or none for its default`},
		},
		{
			name: "the right side of a descendant rule",
			html: `<div class="cui-console-row" data-size="lg"></div>`,
			want: []string{`<div class="cui-console-row">: data-size="lg": cui-console-row takes data-size "sm", or none for its default`},
		},
		{
			name: "a value beyond a utility's that both stylesheets hold",
			html: `<span class="cui-kicker" data-tone="cold">x</span>`,
			want: []string{`<span class="cui-kicker">: data-tone="cold": cui-kicker takes data-tone "warm", or none for its default`},
		},
		{
			name: "a value with a comma in it, quoted, before a selector list's comma",
			html: `<span class="cui-console-pill" data-tone="a"></span>`,
			want: []string{`<span class="cui-console-pill">: data-tone="a": cui-console-pill takes data-tone "a,b", or none for its default`},
		},
		{
			name: "the second class of a rule on two, a value beyond the one the rule selects on the first",
			html: `<div class="cui-console-chip" data-kind="old"></div>`,
			want: []string{`<div class="cui-console-chip">: data-kind="old": cui-console-chip takes data-kind "new", or none for its default`},
		},
		{
			name: "one class of an :is(), a value beyond the one its rule selects",
			html: `<i class="cui-console-dial" data-turn="full"></i>`,
			want: []string{`<i class="cui-console-dial">: data-turn="full": cui-console-dial takes data-turn "half", or none for its default`},
		},
		{
			name: "a class :has() names, a value beyond the one its rule selects",
			html: `<i class="cui-console-lid" data-turn="full"></i>`,
			want: []string{`<i class="cui-console-lid">: data-turn="full": cui-console-lid takes data-turn "half", or none for its default`},
		},
		{
			name: "a value with a space, another value",
			html: `<p class="cui-console-note" data-kind="v"></p>`,
			want: []string{`<p class="cui-console-note">: data-kind="v": cui-console-note takes data-kind "v w", or none for its default`},
		},
		{
			name: "a value a rule under a container query selects, another value",
			html: `<div class="cui-console-slot" data-align="start"></div>`,
			want: []string{`<div class="cui-console-slot">: data-align="start": cui-console-slot takes data-align "end", or none for its default`},
		},
		{
			name: "a value neither of two classes takes, each named in one message",
			html: `<div class="cui-console-tag cui-console-chip" data-tone="cold"></div>`,
			want: []string{`<div class="cui-console-tag cui-console-chip">: data-tone="cold": cui-console-tag takes data-tone "warm", or none for its default; cui-console-chip takes data-tone "warm", or none for its default`},
		},
		{
			name: "the selector after a list's comma",
			html: `<span class="cui-console-dot" data-state="off"></span>`,
			want: []string{`<span class="cui-console-dot">: data-state="off": cui-console-dot takes data-state "on", or none for its default`},
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := checkMarkup(kit, row.set, scanHTML(row.html)); !slices.Equal(got, row.want) {
				t.Errorf("checkMarkup(%s) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}

// the kit's facts are derived from maps, whose order differs between derivations: one derivation alone names a
// class's attributes in order half the time
func TestCheckMarkupNamesTheAttributesAClassTakesInOrder(t *testing.T) {
	t.Parallel()

	const html = `<div class="cui-console-box" data-color="error"></div>`
	want := []string{`<div class="cui-console-box">: data-color="error": none of its classes takes data-color; cui-console-box takes data-flag; cui-console-box takes data-mode "compact"`}
	for range 20 {
		if got := checkMarkup(syntheticKit(t), setBoth, scanHTML(html)); !slices.Equal(got, want) {
			t.Fatalf("checkMarkup(%s) = %q, want %q", html, got, want)
		}
	}
}
