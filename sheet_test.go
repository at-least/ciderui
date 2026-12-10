package ciderui

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func refusalOf(src kitSources) string {
	if _, err := deriveFacts(src); err != nil {
		return err.Error()
	}
	return ""
}

func TestDeriveFactsRefusesACSSFormItDoesNotRead(t *testing.T) {
	t.Parallel()

	for _, row := range []struct{ name, consoleCSS, want string }{
		{"an at-rule it has no reading of", `@scope (.cui-a) to (.cui-b){color:red}`, `the console stylesheet: the at-rule @scope (.cui-a) to (.cui-b), which the checker does not read: write it in a form css.go reads, or teach css.go to read it`},
		{"a rule nested in another", `.cui-a{color:red;&:hover{color:blue}}`, `the console stylesheet: a rule nested in the rule of .cui-a, which the checker does not read: write it in a form css.go reads, or teach css.go to read it`},
		{"a nesting selector", `.cui-a>&{color:red}`, `the console stylesheet: the selector .cui-a>&: the form at &, which the checker does not read: write it in a form css.go reads, or teach css.go to read it`},
		{"an id selector", `.cui-a#b{color:red}`, `the console stylesheet: the selector .cui-a#b: the form at #b, which the checker does not read: write it in a form css.go reads, or teach css.go to read it`},
		{"a pseudo-class with arguments it has no reading of", `.cui-a:nth-col(2){color:red}`, `the console stylesheet: the selector .cui-a:nth-col(2): the pseudo-class :nth-col(), which the checker does not read: write it in a form css.go reads, or teach css.go to read it`},
		{"an unquoted value with a space in it", `.cui-a[data-x=v w]{color:red}`, `the console stylesheet: the selector .cui-a[data-x=v w]: the attribute selector [data-x=v w]: the checker reads [data-x], [data-x=value] and [data-x="value"] as Tailwind builds them, which the checker does not read: write it in a form css.go reads, or teach css.go to read it`},
		{"an operator other than = on a data-*", `.cui-a[data-x~=b]{color:red}`, `the console stylesheet: the selector .cui-a[data-x~=b]: the attribute selector [data-x~=b]: the checker reads [data-x], [data-x=value] and [data-x="value"] as Tailwind builds them, which the checker does not read: write it in a form css.go reads, or teach css.go to read it`},
		{"a case flag on a data-*", `.cui-a[data-x="b" i]{color:red}`, `the console stylesheet: the selector .cui-a[data-x="b" i]: the attribute selector [data-x="b" i]: the checker reads [data-x], [data-x=value] and [data-x="value"] as Tailwind builds them, which the checker does not read: write it in a form css.go reads, or teach css.go to read it`},
		{"a single-quoted value of a data-*", `.cui-a[data-x='b']{color:red}`, `the console stylesheet: the selector .cui-a[data-x='b']: the attribute selector [data-x='b']: the checker reads [data-x], [data-x=value] and [data-x="value"] as Tailwind builds them, which the checker does not read: write it in a form css.go reads, or teach css.go to read it`},
		{"a data-* with = and no value", `.cui-a[data-x=]{color:red}`, `the console stylesheet: the selector .cui-a[data-x=]: the attribute selector [data-x=]: the checker reads [data-x], [data-x=value] and [data-x="value"] as Tailwind builds them, which the checker does not read: write it in a form css.go reads, or teach css.go to read it`},
		{"a class selector with no name", `.cui-a .>b{color:red}`, `the console stylesheet: the selector .cui-a .>b: a . with no class name at .>b`},
		{"a pseudo-class with no name", `.cui-a::{color:red}`, `the console stylesheet: the selector .cui-a::: a : with no name at ::`},
		{"an empty selector in a list", `.cui-a,{color:red}`, `the console stylesheet: the selector .cui-a,: an empty selector`},
		{"a selector whose brackets do not pair", `.cui-a:is(.cui-b{color:red}`, `the console stylesheet: the selector .cui-a:is(.cui-b: brackets that do not pair: .cui-a:is(.cui-b`},
		{"an attribute selector closed by another bracket", `.cui-a[title){color:red}`, `the console stylesheet: the selector .cui-a[title): a [ that never closes: [title)`},
		{"a declaration outside a rule", `color:red;.cui-a{color:red}`, `the console stylesheet: a declaration outside a rule: color:red`},
		{"a declaration whose brackets do not pair", `.cui-a{width:calc(1px}`, `the console stylesheet: brackets that do not pair: width:calc(1px`},
		{"a block that never closes", `.cui-a{color:red`, `the console stylesheet: a block that never closes: {color:red`},
		{"a string that never closes", `.cui-a{content:"x}`, `the console stylesheet: a string that never closes: "x}`},
		{"a comment that never closes", `.cui-a{color:red}/* x`, `the console stylesheet: a comment that never closes: /* x`},
		{"a brace that closes no block", `.cui-a{color:red}}`, `the console stylesheet: a } that closes no block`},
		{"text after the last rule", `.cui-a{color:red}.cui-b`, `the console stylesheet: text after the last rule: .cui-b`},
		{"a form quoted at length, cut", `.cui-a` + strings.Repeat(`:hover`, 30) + `#b{color:red}`, `the console stylesheet: the selector .cui-a` + strings.Repeat(`:hover`, 19) + `…: the form at #b, which the checker does not read: write it in a form css.go reads, or teach css.go to read it`},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := refusalOf(kitSources{siteHref: "/s.css", consoleHref: "/c.css", siteCSS: "", consoleCSS: row.consoleCSS, themeCSS: ""}); got != row.want {
				t.Errorf("deriveFacts with the console stylesheet %s refuses with %q, want %q", row.consoleCSS, got, row.want)
			}
		})
	}
}

func TestDeriveFactsReadsWhatIsQuotedOrEscapedAsText(t *testing.T) {
	t.Parallel()

	for _, row := range []struct{ name, consoleCSS string }{
		{"a brace in a quoted value of a selector", `.cui-a[data-x="}"]{color:red}`},
		{"a comment's opening in a string", `.cui-a{content:"/*"}`},
		{"an escaped quote in a string", `.cui-a{content:"\""}`},
		{"an escaped bracket in a class name of a selector list", `.cui-a,.w-\({color:red}`},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := refusalOf(kitSources{siteHref: "/s.css", consoleHref: "/c.css", siteCSS: "", consoleCSS: row.consoleCSS + noDefaultRulesCSS, themeCSS: ""}); got != "" {
				t.Errorf("deriveFacts with the console stylesheet %s refuses with %q, want no refusal", row.consoleCSS, got)
			}
		})
	}
}

func TestDeriveFactsRefusesADataSelectorInsideNotOnAKitClassAndPassesItInsideHas(t *testing.T) {
	t.Parallel()

	for _, row := range []struct{ name, consoleCSS, want string }{
		{"inside :has(), on an element with no kit class", `.cui-a:has(>[data-x]){color:red}`, ``},
		{"inside a :not() inside :has(), on an element with no kit class", `.cui-a:has(td:not([data-x])){color:red}`, ``},
		{"inside :not() on a kit class", `.cui-a:not([data-x]){color:red}`, `the console stylesheet: the selector .cui-a:not([data-x]): a data-* selector inside :not() on an element with the class cui-a`},
		{"inside :not() before the kit class", `:not([data-x=b]).cui-a>p{color:red}`, `the console stylesheet: the selector :not([data-x=b]).cui-a>p: a data-* selector inside :not() on an element with the class cui-a`},
		{"inside :not() in a :where() that stands on a kit class", `.cui-a:where(td:not([data-x])){color:red}`, `the console stylesheet: the selector .cui-a:where(td:not([data-x])): a data-* selector inside :not() on an element with the class cui-a`},
		{"inside :not() on an element with no kit class, which is the page's own", `.cui-a td:not([data-x]),p:not(.cui-b){color:red}`, ``},
		{"inside a :not() within a :not() on a kit class", `.cui-a:not(:not([data-x])){color:red}`, `the console stylesheet: the selector .cui-a:not(:not([data-x])): a data-* selector inside :not() on an element with the class cui-a`},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := refusalOf(kitSources{siteHref: "/s.css", consoleHref: "/c.css", siteCSS: "", consoleCSS: row.consoleCSS + noDefaultRulesCSS, themeCSS: ""}); got != row.want {
				t.Errorf("deriveFacts with the console stylesheet %s refuses with %q, want %q", row.consoleCSS, got, row.want)
			}
		})
	}
}

// the least a stylesheet holds for deriveFacts to refuse nothing: a value on each class with no default
const noDefaultRulesCSS = `.cui-console-banner[data-color=info],.cui-console-empty[data-size=sm]{display:flex}`

// a pseudo-class whose arguments are no element of the rule, read past where the checker reads no other
func TestDeriveFactsReadsAPseudoClassOfALanguageADirectionOrAPosition(t *testing.T) {
	t.Parallel()

	for _, consoleCSS := range []string{
		`.cui-a:lang(zh){color:red}`,
		`.cui-a:dir(rtl){color:red}`,
		`.cui-a:nth-child(2n+1){color:red}`,
		`.cui-a:nth-last-child(2){color:red}`,
	} {
		if got := refusalOf(kitSources{siteHref: "/s.css", consoleHref: "/c.css", siteCSS: "", consoleCSS: consoleCSS + noDefaultRulesCSS, themeCSS: ""}); got != "" {
			t.Errorf("deriveFacts with the console stylesheet %s refuses with %q, want no refusal", consoleCSS, got)
		}
	}
}

func TestDeriveFactsRefusesAThemeColorASetDoesNotBind(t *testing.T) {
	t.Parallel()

	const theme = `@theme inline{--text-color-secondary:var(--cui-set-text-secondary);--font-sans:var(--cui-font)}`
	const binding = `:root{--cui-set-text-secondary:var(--cui-c-text-2)}`
	for _, row := range []struct{ name, siteCSS, consoleCSS, want string }{
		{"the console set binds none", binding, ``, `the console stylesheet: it binds no --cui-c-* slot to --cui-set-text-secondary, which theme.css's --text-color-secondary reads: bind one in that stylesheet, or take the variable out of theme.css`},
		{"the site set binds it to no slot", `:root{--cui-set-text-secondary:var(--mine)}`, binding, `the site stylesheet: it binds no --cui-c-* slot to --cui-set-text-secondary, which theme.css's --text-color-secondary reads: bind one in that stylesheet, or take the variable out of theme.css`},
		{"the site set binds it with a fallback", `:root{--cui-set-text-secondary:var(--cui-c-text-2, red)}`, binding, `the site stylesheet: it binds no --cui-c-* slot to --cui-set-text-secondary, which theme.css's --text-color-secondary reads: bind one in that stylesheet, or take the variable out of theme.css`},
		{"each set binds it", binding, binding, ``},
		{"each set binds it, a space before a declaration's colon", `:root{--cui-set-text-secondary :var(--cui-c-text-2)}`, binding, ``},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := refusalOf(kitSources{siteHref: "/s.css", consoleHref: "/c.css", siteCSS: row.siteCSS, consoleCSS: row.consoleCSS + noDefaultRulesCSS, themeCSS: theme}); got != row.want {
				t.Errorf("deriveFacts with the site stylesheet %s and the console's %s refuses with %q, want %q", row.siteCSS, row.consoleCSS, got, row.want)
			}
		})
	}
}

func TestDeriveFactsTakesAThemeColorFromAnAtThemeRuleNamingASetVariableAlone(t *testing.T) {
	t.Parallel()

	for _, row := range []struct{ name, theme string }{
		{"a color outside @theme", `:root{--color-a:var(--cui-set-a)}`},
		{"a color that reads no --cui-set-* variable", `@theme inline{--color-b:var(--mine)}`},
		{"a color namespace with no name after it", `@theme inline{--color-:var(--cui-set-c)}`},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := refusalOf(kitSources{siteHref: "/s.css", consoleHref: "/c.css", siteCSS: "", consoleCSS: noDefaultRulesCSS, themeCSS: row.theme}); got != "" {
				t.Errorf("deriveFacts with theme.css %s, which names no utility, refuses with %q, want no refusal", row.theme, got)
			}
		})
	}
}

func TestDeriveFactsRefusesTwoUtilitiesForOnePrefixAndSlot(t *testing.T) {
	t.Parallel()

	const theme = `@theme inline{--text-color-a:var(--cui-set-a);--color-b:var(--cui-set-b)}`
	for _, row := range []struct{ name, siteCSS, consoleCSS, want string }{
		{"in one set", `:root{--cui-set-a:var(--cui-c-x);--cui-set-b:var(--cui-c-x)}`, `:root{--cui-set-a:var(--cui-c-y);--cui-set-b:var(--cui-c-z)}`, `the site stylesheet: text-(--cui-c-x) has two utilities, text-a and text-b: give the two variables different slots`},
		{"between the two sets, which a fragment is judged against together", `:root{--cui-set-a:var(--cui-c-x);--cui-set-b:var(--cui-c-y)}`, `:root{--cui-set-a:var(--cui-c-z);--cui-set-b:var(--cui-c-x)}`, `the two stylesheets together: text-(--cui-c-x) has two utilities, text-a and text-b: give the two variables different slots`},
		{"one utility for a slot both sets bind", `:root{--cui-set-a:var(--cui-c-x);--cui-set-b:var(--cui-c-y)}`, `:root{--cui-set-a:var(--cui-c-x);--cui-set-b:var(--cui-c-z)}`, ``},
		{"one set variable bound to the same slot twice", `:root{--cui-set-a:var(--cui-c-x);--cui-set-b:var(--cui-c-y)}.cui-dark{--cui-set-a:var(--cui-c-x)}`, `:root{--cui-set-a:var(--cui-c-z);--cui-set-b:var(--cui-c-w)}`, ``},
		{"one set variable bound to two slots", `:root{--cui-set-a:var(--cui-c-x);--cui-set-b:var(--cui-c-y)}.cui-dark{--cui-set-a:var(--cui-c-z)}`, ``, `the site stylesheet: --cui-set-a is bound to two slots, --cui-c-x and --cui-c-z`},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := refusalOf(kitSources{siteHref: "/s.css", consoleHref: "/c.css", siteCSS: row.siteCSS, consoleCSS: row.consoleCSS + noDefaultRulesCSS, themeCSS: theme}); got != row.want {
				t.Errorf("deriveFacts with the site stylesheet %s and the console's %s refuses with %q, want %q", row.siteCSS, row.consoleCSS, got, row.want)
			}
		})
	}
}

func TestDeriveFactsRefusesAClassWithNoDefaultNoRuleSelectsAValueOn(t *testing.T) {
	t.Parallel()

	const head = `a part's class names a required attribute that no rule of the kit's stylesheets selects a value on: `
	const tail = ` (requiredDataAttr in markup.go): write a rule that selects one, .<class>[<attribute>="…"], or take the class out of requiredDataAttr`
	for _, row := range []struct{ name, consoleCSS, want string }{
		{"two classes without a rule, named in order", `.cui-console-card{display:flex}`, head + `cui-console-banner's data-color, cui-console-empty's data-size` + tail},
		{"a rule that selects the attribute but no value", `.cui-console-banner[data-color=info],.cui-console-empty[data-size]{display:flex}`, head + `cui-console-empty's data-size` + tail},
		{"a rule that selects a value on each", noDefaultRulesCSS, ``},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			// requiredDataAttr is a map, whose order differs between calls: one call alone names them in order half the time
			for range 20 {
				if got := refusalOf(kitSources{siteHref: "/s.css", consoleHref: "/c.css", siteCSS: "", consoleCSS: row.consoleCSS, themeCSS: ""}); got != row.want {
					t.Fatalf("deriveFacts with the console stylesheet %s refuses with %q, want %q", row.consoleCSS, got, row.want)
				}
			}
		})
	}
}

func TestDeriveFactsNamesThemeCSSWhenItRefusesItsForm(t *testing.T) {
	t.Parallel()

	got, want := refusalOf(kitSources{siteHref: "/s.css", consoleHref: "/c.css", siteCSS: "", consoleCSS: "", themeCSS: "}"}), "theme.css: a } that closes no block"
	if got != want {
		t.Errorf("deriveFacts with a theme.css it cannot read refuses with %q, want %q", got, want)
	}
}

var cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

// the stylesheets the kit is built from, by where they are, comments out: the root's, which the two
// sets import, and each set's parts'
func sourceStylesheets(t *testing.T) (root, siteParts, consoleParts string) {
	t.Helper()
	read := func(pattern string) string {
		files, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 0 {
			t.Fatalf("no stylesheet at %s", pattern)
		}
		var text strings.Builder
		for _, file := range files {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			text.WriteString(cssComment.ReplaceAllString(string(raw), ""))
		}
		return text.String()
	}
	return read("*.css"), read("components/site/*/*.css"), read("components/console/*/*.css")
}

// CheckMarkup tells a set's classes by the layers of the two built stylesheets; what a set is, is
// the folder of the parts that name a class (a class the root's stylesheets alone name is both sets')
func TestTheSetsOfClassesAreThoseOfThePartsFolders(t *testing.T) {
	t.Parallel()

	sourceClass := regexp.MustCompile(`(?:\.|@utility\s+)(cui-[a-zA-Z0-9-]+)`)
	classesNamed := func(text string) map[string]bool {
		named := map[string]bool{}
		for _, match := range sourceClass.FindAllStringSubmatch(text, -1) {
			named[match[1]] = true
		}
		return named
	}
	rootText, siteText, consoleText := sourceStylesheets(t)
	site, console := classesNamed(siteText), classesNamed(consoleText)
	shared := classesNamed(rootText)
	for class := range site {
		if console[class] {
			t.Errorf("%s is named by parts of both sets: a class is one set's, or the root's stylesheets'", class)
		}
		delete(shared, class)
	}
	for class := range console {
		delete(shared, class)
	}
	union := func(sets ...map[string]bool) map[string]bool {
		all := map[string]bool{}
		for _, set := range sets {
			maps.Copy(all, set)
		}
		return all
	}

	kit := embeddedKit()
	for _, row := range []struct {
		name      string
		got, want map[string]bool
	}{
		{"a fragment's classes", kit.sets[setBoth].classSet, union(shared, site, console)},
		{"a site page's classes", kit.sets[setSite].classSet, union(shared, site)},
		{"a console page's classes", kit.sets[setConsole].classSet, union(shared, console)},
		{"the console classes a site page refuses", kit.sets[setSite].otherClasses, console},
		{"the site classes a console page refuses", kit.sets[setConsole].otherClasses, site},
	} {
		for _, class := range slices.Sorted(maps.Keys(union(row.got, row.want))) {
			if row.got[class] != row.want[class] {
				t.Errorf("%s hold %s by the built stylesheets = %t, want %t by the folders of the source stylesheets that name it", row.name, class, row.got[class], row.want[class])
			}
		}
	}
}

// a data-* selector the built form's reader dropped would pass every value of it in silence
func TestEveryDataSelectorOfASetsStylesheetsIsAValueSomeClassOfItTakes(t *testing.T) {
	t.Parallel()

	pagesOwn := []string{"data-empty", "data-label"}
	dataSelector := regexp.MustCompile(`\[\s*(data-[a-zA-Z0-9-]+)([^\]]*)\]`)
	quotedValue := regexp.MustCompile(`^=["']([^"']*)["']$`)
	rootText, siteText, consoleText := sourceStylesheets(t)
	kit := embeddedKit()
	for _, set := range []struct {
		name  string
		text  string
		vocab vocab
	}{
		{"site", rootText + siteText, kit.sets[setSite]},
		{"console", rootText + consoleText, kit.sets[setConsole]},
	} {
		for _, attr := range pagesOwn {
			if set.vocab.controlledDataAttrs[attr] {
				t.Errorf("%s is a class's in the %s set, and this test passes it over as the page's own", attr, set.name)
			}
		}
		selectors := dataSelector.FindAllStringSubmatch(set.text, -1)
		if set.name == "console" && len(selectors) == 0 {
			t.Fatal("the console set's stylesheets hold no data-* selector")
		}
		for _, match := range selectors {
			selector, attr, rest := match[0], match[1], match[2]
			if slices.Contains(pagesOwn, attr) {
				continue
			}
			value := quotedValue.FindStringSubmatch(rest)
			if rest != "" && value == nil {
				t.Errorf("%s in the %s set's stylesheets: this test reads [data-x] and [data-x=\"value\"] alone", selector, set.name)
				continue
			}
			taken := false
			for _, specs := range set.vocab.classData {
				spec, ok := findDataSpec(specs, attr)
				taken = taken || ok && (spec.anyValue || value != nil && slices.Contains(spec.values, value[1]))
			}
			if !taken {
				t.Errorf("%s is selected in the %s set's stylesheets, and no class of the set takes it by the built stylesheet", selector, set.name)
			}
		}
	}
}
