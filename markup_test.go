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
		{input: "\u212alass", want: "\u212alass"},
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
			name: "unclosed script skips rest of document",
			html: `<script><a class="bad">`,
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

func TestBuildKitCSSAndSlots(t *testing.T) {
	t.Parallel()

	built := buildKit(kitSources{
		siteHref:    "/site.css",
		consoleHref: "/console.css",
		sharedCSS: []string{
			`.cui-dark { color-scheme: dark; }
			@utility cui-title {
				font-weight: 600;
				@media (width >= 735px) {
					&[data-tone="warm"] { line-height: 1.2; }
				}
			}
			/* touch target mentioning both sets */
			@media (pointer: coarse) {
				:where(.cui-site-btn, .cui-console-btn) { position: relative; }
			}`,
		},
		siteCSS: []string{
			`@layer components {
				.cui-site-btn[data-size="lg"],
				.cui-site-btn[data-size='sm'] {
					display: inline-flex;
				}
			}`,
		},
		consoleCSS: []string{
			`@layer components {
				.cui-console-btn {
					&[data-variant="filled"],
					&:not([data-variant="plain"]) {
						color: red;
					}
				}
				/* branch isolation inside :where and :has */
				:where(.cui-console-alpha, .cui-console-beta[data-only-beta=yes]):has(> .cui-console-child[data-child="1"]):not(.cui-console-negated) {
					display: flex;
				}
				/* bare :not([data-empty-only]) alone vs paired with positive [data-any] */
				.cui-console-flags:not([data-empty-only]) { opacity: 0; }
				:where(.cui-console-flags[data-any], .cui-console-flags:not([data-any])) > span { opacity: 1; }
				/* implicit descendant nesting across @media and @starting-style */
				.cui-console-table[data-stack] {
					@media (width < 640px) {
						&, :where(tbody, tr, td) { display: block; }
						:where(td[data-cell-only]) { display: none; }
					}
					@starting-style {
						.cui-console-starting { opacity: 0; }
					}
				}
				.cui-console-banner[data-color="info"],
				.cui-console-banner[data-color="error"] { display: flex; }
				:where(.cui-console-shared-a, .cui-console-shared-b)[data-shared="on"] { display: block; }
			}
			@keyframes cui-spin { from { opacity: 0; } }
			.cui-console-unclosed-comment { opacity: 1; } /* unclosed comment`,
		},
		themeCSS: `@theme inline {
			--text-color-secondary: var(--cui-set-text-secondary);
			--text-color-ignored: var(--cui-set-non-slot);
			--background-color-alt: var(--cui-set-bg-alt);
			--color-divider: var(--cui-set-divider);
		}`,
		siteSetCSS:    `:root{--cui-set-text-secondary:var(--cui-c-text-2);--cui-set-non-slot:var(--other-token);--cui-set-bg-alt:var(--cui-c-shared);--cui-set-divider:var(--cui-c-divider)}`,
		consoleSetCSS: `:root{--cui-set-text-secondary:var(--cui-c-console-label-2);--cui-set-bg-alt:var(--cui-c-shared);--cui-set-divider:var(--cui-c-console-div)}`,
	})

	siteVocab := built.sets[setSite]
	consoleVocab := built.sets[setConsole]
	bothVocab := built.sets[setBoth]

	for _, wantClass := range []string{"cui-dark", "cui-title", "cui-site-btn"} {
		if !siteVocab.classSet[wantClass] {
			t.Errorf("siteVocab.classSet[%q] = false, want true", wantClass)
		}
	}
	if siteVocab.classSet["cui-console-btn"] || !siteVocab.otherClasses["cui-console-btn"] {
		t.Errorf("site cui-console-btn: classSet=%v otherClasses=%v, want classSet=false otherClasses=true", siteVocab.classSet["cui-console-btn"], siteVocab.otherClasses["cui-console-btn"])
	}
	if consoleVocab.classSet["cui-site-btn"] || !consoleVocab.otherClasses["cui-site-btn"] {
		t.Errorf("console cui-site-btn: classSet=%v otherClasses=%v, want classSet=false otherClasses=true", consoleVocab.classSet["cui-site-btn"], consoleVocab.otherClasses["cui-site-btn"])
	}
	for _, wantClass := range []string{"cui-console-negated", "cui-console-starting", "cui-console-unclosed-comment"} {
		if !consoleVocab.classSet[wantClass] {
			t.Errorf("consoleVocab.classSet[%q] = false, want true", wantClass)
		}
	}
	if len(bothVocab.otherClasses) != 0 {
		t.Errorf("bothVocab.otherClasses = %v, want empty", bothVocab.otherClasses)
	}

	if consoleVocab.controlledDataAttrs["data-cell-only"] {
		t.Errorf("consoleControlled[\"data-cell-only\"] = true, want false")
	}
	if siteVocab.controlledDataAttrs["data-variant"] {
		t.Errorf("siteControlled[\"data-variant\"] = true, want false")
	}
	if len(consoleVocab.classData["cui-console-alpha"]) != 0 {
		t.Errorf("cui-console-alpha specs = %+v, want empty (:where/:has isolation)", consoleVocab.classData["cui-console-alpha"])
	}

	betaSpec, ok := findDataSpec(consoleVocab.classData["cui-console-beta"], "data-only-beta")
	if !ok || !slices.Equal(betaSpec.values, []string{"yes"}) {
		t.Errorf("cui-console-beta data-only-beta = %+v (ok=%v), want values [\"yes\"]", betaSpec, ok)
	}
	btnVariant, ok := findDataSpec(consoleVocab.classData["cui-console-btn"], "data-variant")
	if !ok || !slices.Equal(btnVariant.values, []string{"filled", "plain"}) || btnVariant.noDefault {
		t.Errorf("cui-console-btn data-variant = %+v (ok=%v), want [\"filled\" \"plain\"] with default", btnVariant, ok)
	}
	emptyOnly, ok := findDataSpec(consoleVocab.classData["cui-console-flags"], "data-empty-only")
	if !ok || emptyOnly.anyValue || !slices.Equal(emptyOnly.values, []string{""}) {
		t.Errorf("cui-console-flags data-empty-only = %+v (ok=%v), want exact [\"\"]", emptyOnly, ok)
	}
	anySpec, ok := findDataSpec(consoleVocab.classData["cui-console-flags"], "data-any")
	if !ok || !anySpec.anyValue || len(anySpec.values) != 0 {
		t.Errorf("cui-console-flags data-any = %+v (ok=%v), want anyValue=true", anySpec, ok)
	}
	bannerSpec, ok := findDataSpec(consoleVocab.classData["cui-console-banner"], "data-color")
	if !ok || !bannerSpec.noDefault || bannerSpec.orQuoted != `"error" or "info"` {
		t.Errorf("cui-console-banner data-color = %+v (ok=%v), want noDefault=true and '\"error\" or \"info\"'", bannerSpec, ok)
	}
	for _, sharedClass := range []string{"cui-console-shared-a", "cui-console-shared-b"} {
		sharedSpec, found := findDataSpec(consoleVocab.classData[sharedClass], "data-shared")
		if !found || !slices.Equal(sharedSpec.values, []string{"on"}) {
			t.Errorf("%s data-shared = %+v (found=%v), want values [\"on\"]", sharedClass, sharedSpec, found)
		}
	}

	if got := siteVocab.slotUtilities[slotKey{prefix: "text", slot: "--cui-c-text-2"}]; got != "text-secondary" {
		t.Errorf("site slot text/--cui-c-text-2 = %q, want %q", got, "text-secondary")
	}
	if got := siteVocab.slotUtilities[slotKey{prefix: "text", slot: "--other-token"}]; got != "" {
		t.Errorf("site slot text/--other-token = %q, want empty (non---cui-c-* token ignored)", got)
	}
	if got := siteVocab.slotUtilities[slotKey{prefix: "bg", slot: "--cui-c-text-2"}]; got != "" {
		t.Errorf("site slot bg/--cui-c-text-2 = %q, want empty (--text-color-* has no bg utility)", got)
	}
	if got := consoleVocab.slotUtilities[slotKey{prefix: "stroke", slot: "--cui-c-console-div"}]; got != "stroke-divider" {
		t.Errorf("console slot stroke/--cui-c-console-div = %q, want %q", got, "stroke-divider")
	}
	if got := bothVocab.slotUtilities[slotKey{prefix: "bg", slot: "--cui-c-shared"}]; got != "bg-alt" {
		t.Errorf("both slot bg/--cui-c-shared = %q, want %q", got, "bg-alt")
	}

	if gotSelectors, _ := cssRules("@keyframes cui-spin { from { opacity: 0; } to { opacity: 1; } }"); len(gotSelectors) != 0 {
		t.Errorf("cssRules(@keyframes) selectors = %q, want empty", gotSelectors)
	}
}

func TestNearestClassAndHints(t *testing.T) {
	t.Parallel()

	sorted := []string{"cui-card", "cui-console-tab", "cui-console-tabs", "cui-list", "cui-list-row"}
	if got := nearestClass("cui-console-tabz", sorted); got != "; did you mean cui-console-tab" {
		t.Errorf("nearestClass(\"cui-console-tabz\") = %q, want %q", got, "; did you mean cui-console-tab")
	}
	if got := nearestClass("cui-console-tzz", sorted); got != "; did you mean cui-console-tab" {
		t.Errorf("nearestClass(\"cui-console-tzz\") = %q, want %q", got, "; did you mean cui-console-tab")
	}
	if got := nearestClass("cui-console-zzz", sorted); got != "" {
		t.Errorf("nearestClass(\"cui-console-zzz\") = %q, want empty (distance 3 exceeds maxTypoDistance)", got)
	}
	if got := nearestClass("cui-console-zzzzzz", sorted); got != "" {
		t.Errorf("nearestClass(\"cui-console-zzzzzz\") = %q, want empty", got)
	}
	if got, want := partClassesHint("cui-card-zzzzzz", sorted), "; the only cui-card class is cui-card"; got != want {
		t.Errorf("partClassesHint(\"cui-card-zzzzzz\") = %q, want %q", got, want)
	}
	if got, want := partClassesHint("cui-list-zzzzzz", sorted), "; the cui-list classes are cui-list and cui-list-row"; got != want {
		t.Errorf("partClassesHint(\"cui-list-zzzzzz\") = %q, want %q", got, want)
	}
	if got := partClassesHint("cui-unknown-zzzzzz", sorted); got != "" {
		t.Errorf("partClassesHint(\"cui-unknown-zzzzzz\") = %q, want \"\"", got)
	}
}

// @invariant: the kit loads a required attribute no rule selects a value on only to fail naming each part and
// attribute, with what to do: the author added the class to requiredDataAttr, or renamed or removed its rule
func TestRequiredDataAttrNamesThePartAndTheAttribute(t *testing.T) {
	t.Parallel()

	built := buildKit(kitSources{
		siteHref:    "/s.css",
		consoleHref: "/c.css",
		consoleCSS: []string{
			`.cui-console-banner[data-color="error"], .cui-console-banner[data-color="info"] { display: flex; }`,
		},
	})
	defer func() {
		recovered := recover()
		want := `a part's class names a required attribute that no rule of the kit's stylesheets selects a value on: cui-console-empty's data-size, cui-console-strip-mark's data-state (requiredDataAttr in markup.go): write a rule that selects one, .<class>[<attribute>="…"], or take the class out of requiredDataAttr`
		if recovered != want {
			t.Errorf("requireDataAttrs() panicked with %v, want %s", recovered, want)
		}
	}()
	requireDataAttrs(built.sets[setBoth])
	t.Error("requireDataAttrs() did not panic on a class no rule selects a value on")
}

func TestCheckMarkupSyntheticKit(t *testing.T) {
	t.Parallel()

	synthetic := buildKit(kitSources{
		siteHref:    "/s.css",
		consoleHref: "/c.css",
		sharedCSS:   []string{`@utility cui-body { font-size: 17px; }`},
		siteCSS: []string{
			`.cui-btn[data-size="sm"], .cui-btn[data-size="lg"] { display: inline-flex; }`,
		},
		consoleCSS: []string{
			`.cui-console-banner[data-color="error"], .cui-console-banner[data-color="info"] { display: flex; }
			.cui-console-box[data-flag], .cui-console-box[data-mode="compact"] { display: block; }`,
		},
		themeCSS:      `@theme inline { --text-color-secondary: var(--cui-set-text-secondary); }`,
		siteSetCSS:    `:root { --cui-set-text-secondary: var(--cui-c-text-2); }`,
		consoleSetCSS: `:root { --cui-set-text-secondary: var(--cui-c-console-2); }`,
	})

	cases := []struct {
		name string
		html string
		want []string
	}{
		{
			name: "clean fragment returns nil",
			html: `<button class="cui-btn" data-size="sm" data-custom="ignored">ok</button>`,
			want: nil,
		},
		{
			name: "section 5.0 full ordering on page",
			html: `<HTML><head><link rel="stylesheet" href="/c.css"></head><body>` +
				`<DIV class="md:text-(--cui-c-console-2)/80 cui-console-banner cui-btn" id="dup" ID="ignored" data-mode="bad" aria-expanded>` +
				`</DIV><p id="dup"></p><label for="missing">x</label></body></HTML>`,
			want: []string{
				`class "md:text-(--cui-c-console-2)/80" on <DIV class="md:text-(--cui-c-console-2)/80 cui-console-banner cui-btn">: write md:text-secondary/80, the set's name for this color`,
				`class "cui-console-banner" on <DIV class="md:text-(--cui-c-console-2)/80 cui-console-banner cui-btn">: write data-color "error" or "info"; it has no default`,
				`class "cui-btn" on <DIV class="md:text-(--cui-c-console-2)/80 cui-console-banner cui-btn">: a site class; this page links the console stylesheet`,
				`ID on <DIV class="md:text-(--cui-c-console-2)/80 cui-console-banner cui-btn">: written twice, and the browser keeps the first`,
				`data-mode="bad" on <DIV class="md:text-(--cui-c-console-2)/80 cui-console-banner cui-btn">: none of its classes takes data-mode; cui-console-banner takes data-color "error" or "info"`,
				`aria-expanded on <DIV class="md:text-(--cui-c-console-2)/80 cui-console-banner cui-btn">: not a value of aria-expanded ("false" or "true")`,
				`id="dup" on <p>: already on <DIV class="md:text-(--cui-c-console-2)/80 cui-console-banner cui-btn">`,
				`for="missing" on <label>: this page has no id "missing"`,
			},
		},
		{
			name: "no-default omits none-for-its-default alongside defaulted class",
			html: `<div class="cui-console-banner cui-console-box" data-color="purple" data-flag="anything"></div>`,
			want: []string{
				`data-color="purple" on <div class="cui-console-banner cui-console-box">: cui-console-banner takes data-color "error" or "info"`,
			},
		},
		{
			name: "output for splits whitespace while label for and form stay literal",
			html: `<html><body><input id="a"><output for="a b"></output><label for="a b"></label><button form="a b"></button><a href="#">top</a><a href="#c">go</a></body></html>`,
			want: []string{
				`for="a b" on <output>: this page has no id "b"`,
				`for="a b" on <label>: this page has no id "a b"`,
				`form="a b" on <button>: this page has no id "a b"`,
				`href="#c" on <a>: this page has no id "c"`,
			},
		},
		{
			name: "non-cui element skips data and aria value checks",
			html: `<div data-size="invalid" aria-expanded="bogus">plain</div>`,
			want: nil,
		},
		{
			name: "defaulted class includes none-for-its-default and anyValue fallback clause",
			html: `<button class="cui-btn" data-size="xl"></button><div class="cui-console-box" data-color="error"></div>`,
			want: []string{
				`data-size="xl" on <button class="cui-btn">: cui-btn takes data-size "lg" or "sm", or none for its default`,
				`data-color="error" on <div class="cui-console-box">: none of its classes takes data-color; cui-console-box takes data-flag; cui-console-box takes data-mode "compact"`,
			},
		},
		{
			name: "aria and popover id references report missing targets",
			html: `<html><body><div id="ok"></div><button aria-labelledby="ok m1" aria-describedby="m2" aria-controls="m3" popovertarget="m4" commandfor="m5"></button></body></html>`,
			want: []string{
				`aria-labelledby="ok m1" on <button>: this page has no id "m1"`,
				`aria-describedby="m2" on <button>: this page has no id "m2"`,
				`aria-controls="m3" on <button>: this page has no id "m3"`,
				`popovertarget="m4" on <button>: this page has no id "m4"`,
				`commandfor="m5" on <button>: this page has no id "m5"`,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			for range 10 {
				if got := checkMarkup(synthetic, tc.html); !slices.Equal(got, tc.want) {
					t.Errorf("checkMarkup(%q) = %q, want %q", tc.html, got, tc.want)
					break
				}
			}
		})
	}
}
