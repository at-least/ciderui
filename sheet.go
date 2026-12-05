package ciderui

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
)

type sheetSet uint8

const (
	setBoth sheetSet = iota
	setSite
	setConsole
)

type slotKey struct{ prefix, slot string }

// @invariant: when anyValue is true, values is empty and orQuoted is "";
// otherwise values holds at least one distinct sorted value and orQuoted formats them with "or".
type dataSpec struct {
	attr      string
	anyValue  bool
	values    []string
	orQuoted  string
	noDefault bool
}

// @invariant: sortedClasses is strictly ascending and holds the exact keys of classSet;
// every key in classData belongs to classSet with its slice sorted by attr,
// and controlledDataAttrs is the union of spec.attr across classData.
type vocab struct {
	sheetLabel          string
	crossSetRefusal     string
	classSet            map[string]bool
	sortedClasses       []string
	otherClasses        map[string]bool
	slotUtilities       map[slotKey]string
	controlledDataAttrs map[string]bool
	classData           map[string][]dataSpec
}

// @invariant: immutable once returned by buildKit; safe for concurrent readers without locks.
type markupKit struct {
	siteHref    string
	consoleHref string
	sets        [3]vocab
}

type kitSources struct {
	siteHref, consoleHref               string
	sharedCSS, siteCSS, consoleCSS      []string
	themeCSS, siteSetCSS, consoleSetCSS string
}

var embeddedKit = sync.OnceValue(loadEmbeddedKit)

func loadEmbeddedKit() markupKit {
	var sharedCSS, siteCSS, consoleCSS []string
	for _, filePath := range cssFiles() {
		switch {
		case strings.HasPrefix(filePath, "components/site/"):
			siteCSS = append(siteCSS, css(filePath))
		case strings.HasPrefix(filePath, "components/console/"):
			consoleCSS = append(consoleCSS, css(filePath))
		default:
			sharedCSS = append(sharedCSS, css(filePath))
		}
	}
	siteSheet, consoleSheet := site(), console()
	builtKit := buildKit(kitSources{
		siteHref:      siteSheet.url,
		consoleHref:   consoleSheet.url,
		sharedCSS:     sharedCSS,
		siteCSS:       siteCSS,
		consoleCSS:    consoleCSS,
		themeCSS:      css("theme.css"),
		siteSetCSS:    string(siteSheet.plain),
		consoleSetCSS: string(consoleSheet.plain),
	})
	requireDataAttrs(builtKit.sets[setBoth])
	return builtKit
}

// @invariant: CheckMarkup says what to write on a class with no default (markup.go's requiredDataAttr) by the
// values the kit's rules select, so each required attribute needs a rule that selects a value on its class: a
// class added to the map, or a rule renamed or removed, fails here at load, naming every class at once
func requireDataAttrs(both vocab) {
	var problems []string
	for class, needed := range requiredDataAttr {
		if spec, ok := findDataSpec(both.classData[class], needed); !ok || len(spec.values) == 0 {
			problems = append(problems, fmt.Sprintf("%s's %s", class, needed))
		}
	}
	if len(problems) == 0 {
		return
	}
	slices.Sort(problems)
	panic(fmt.Sprintf("a part's class names a required attribute that no rule of the kit's stylesheets selects a value on: %s (requiredDataAttr in markup.go): write a rule that selects one, .<class>[<attribute>=\"…\"], or take the class out of requiredDataAttr", strings.Join(problems, ", ")))
}

func buildKit(src kitSources) markupKit {
	sharedClasses, sharedRules := parseCSSGroup(src.sharedCSS)
	siteClasses, siteRules := parseCSSGroup(src.siteCSS)
	consoleClasses, consoleRules := parseCSSGroup(src.consoleCSS)

	themeVars := varBindings(src.themeCSS)
	siteSlots := slotUtilitiesForSet(themeVars, src.siteSetCSS)
	consoleSlots := slotUtilitiesForSet(themeVars, src.consoleSetCSS)
	// @invariant: setBoth holds both sets' slot utilities, with site winning if both ever bound one slot.
	bothSlots := make(map[slotKey]string, len(consoleSlots)+len(siteSlots))
	maps.Copy(bothSlots, consoleSlots)
	maps.Copy(bothSlots, siteSlots)

	// @trap: base.css's coarse-pointer touch target names classes from both sets;
	// newVocab subtracts otherClasses so each set's vocabulary stays pure.
	return markupKit{
		siteHref:    src.siteHref,
		consoleHref: src.consoleHref,
		sets: [3]vocab{
			setBoth: newVocab(vocabSources{
				sheetLabel: "ciderui",
				slots:      bothSlots,
				rules:      slices.Concat(sharedRules, siteRules, consoleRules),
				classes:    []map[string]bool{sharedClasses, siteClasses, consoleClasses},
			}),
			setSite: newVocab(vocabSources{
				sheetLabel:      "the site stylesheet this page links",
				crossSetRefusal: "a console class; this page links the site stylesheet",
				otherClasses:    consoleClasses,
				slots:           siteSlots,
				rules:           slices.Concat(sharedRules, siteRules),
				classes:         []map[string]bool{sharedClasses, siteClasses},
			}),
			setConsole: newVocab(vocabSources{
				sheetLabel:      "the console stylesheet this page links",
				crossSetRefusal: "a site class; this page links the console stylesheet",
				otherClasses:    siteClasses,
				slots:           consoleSlots,
				rules:           slices.Concat(sharedRules, consoleRules),
				classes:         []map[string]bool{sharedClasses, consoleClasses},
			}),
		},
	}
}

type vocabSources struct {
	sheetLabel, crossSetRefusal string
	otherClasses                map[string]bool
	slots                       map[slotKey]string
	rules                       []selectedRule
	classes                     []map[string]bool
}

func newVocab(src vocabSources) vocab {
	classSet := map[string]bool{}
	for _, group := range src.classes {
		for class := range group {
			if !src.otherClasses[class] {
				classSet[class] = true
			}
		}
	}

	type classAttrKey struct{ class, attr string }
	type rawEntry struct {
		anyValue bool
		values   []string
	}
	entries := map[classAttrKey]*rawEntry{}
	for _, rule := range src.rules {
		if !classSet[rule.class] {
			continue
		}
		key := classAttrKey{class: rule.class, attr: rule.attr}
		entry := entries[key]
		if entry == nil {
			entry = &rawEntry{anyValue: false, values: nil}
			entries[key] = entry
		}
		if rule.anyValue {
			entry.anyValue = true
		} else {
			entry.values = append(entry.values, rule.value)
		}
	}

	keys := slices.Collect(maps.Keys(entries))
	slices.SortFunc(keys, func(a, b classAttrKey) int {
		return cmp.Or(cmp.Compare(a.class, b.class), cmp.Compare(a.attr, b.attr))
	})

	controlled := map[string]bool{}
	classData := map[string][]dataSpec{}
	for _, key := range keys {
		controlled[key.attr] = true
		entry := entries[key]
		var vals []string
		orQuoted := ""
		if !entry.anyValue {
			slices.Sort(entry.values)
			vals = slices.Compact(entry.values)
			quoted := make([]string, len(vals))
			for i, val := range vals {
				quoted[i] = strconv.Quote(val)
			}
			orQuoted = joinWords(quoted, "or")
		}
		classData[key.class] = append(classData[key.class], dataSpec{
			attr:      key.attr,
			anyValue:  entry.anyValue,
			values:    vals,
			orQuoted:  orQuoted,
			noDefault: requiredDataAttr[key.class] == key.attr,
		})
	}

	return vocab{
		sheetLabel:          src.sheetLabel,
		crossSetRefusal:     src.crossSetRefusal,
		classSet:            classSet,
		sortedClasses:       slices.Sorted(maps.Keys(classSet)),
		otherClasses:        src.otherClasses,
		slotUtilities:       src.slots,
		controlledDataAttrs: controlled,
		classData:           classData,
	}
}

// @invariant: a utility named here reads a --cui-set-* variable that each set's
// stylesheet points at one of its own --cui-c-* slots.
var themeUtilities = []struct {
	variablePrefix string
	prefixes       []string
}{
	{variablePrefix: "--text-color-", prefixes: []string{"text"}},
	{variablePrefix: "--background-color-", prefixes: []string{"bg"}},
	{variablePrefix: "--color-", prefixes: []string{"text", "bg", "border", "outline", "decoration", "fill", "stroke", "ring", "divide", "accent", "caret"}},
}

func slotUtilitiesForSet(themeVars map[string]string, setCSS string) map[slotKey]string {
	setVars := varBindings(setCSS)
	utilities := map[slotKey]string{}
	for themeVar, setVar := range themeVars {
		slot := setVars[setVar]
		if !strings.HasPrefix(setVar, "--cui-set-") || !strings.HasPrefix(slot, "--cui-c-") {
			continue
		}
		for _, ns := range themeUtilities {
			if name, ok := strings.CutPrefix(themeVar, ns.variablePrefix); ok && name != "" {
				for _, prefix := range ns.prefixes {
					utilities[slotKey{prefix: prefix, slot: slot}] = prefix + "-" + name
				}
			}
		}
	}
	return utilities
}

func varBindings(cssText string) map[string]string {
	bindings := map[string]string{}
	for _, decl := range strings.FieldsFunc(stripCSSComments(cssText), func(r rune) bool { return r == ';' || r == '{' || r == '}' }) {
		variable, value, ok := strings.Cut(strings.TrimSpace(decl), ":")
		target, isVar := strings.CutPrefix(strings.TrimSpace(value), "var(")
		if ok && isVar {
			bindings[strings.TrimSpace(variable)] = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(target), ")"))
		}
	}
	return bindings
}

type selectorPolarity uint8

const (
	positiveSelector selectorPolarity = iota
	negatedSelector
)

type selectedRule struct {
	class, attr, value string
	anyValue           bool
}

type compound struct {
	classes []string
	conds   []selectedRule
}

func parseCSSGroup(stylesheets []string) (map[string]bool, []selectedRule) {
	classes := map[string]bool{}
	var rules []selectedRule
	for _, sheet := range stylesheets {
		selectors, utilities := cssRules(sheet)
		for _, utility := range utilities {
			if strings.HasPrefix(utility, "cui-") {
				classes[utility] = true
			}
		}
		for _, selector := range selectors {
			for i := 0; i < len(selector); i++ {
				if selector[i] == '.' {
					if cls := identPrefix(selector[i+1:]); strings.HasPrefix(cls, "cui-") {
						classes[cls] = true
					}
				}
			}
			subjects, others := selectorSubjects(selector, positiveSelector)
			elems := append(subjects, others...)
			for _, elem := range elems {
				for _, cls := range elem.classes {
					if !strings.HasPrefix(cls, "cui-") {
						continue
					}
					for _, cond := range elem.conds {
						cond.class = cls
						rules = append(rules, cond)
					}
				}
			}
		}
	}
	return classes, rules
}

func stripCSSComments(cssText string) string {
	var out strings.Builder
	rest := cssText
	for {
		before, comment, found := strings.Cut(rest, "/*")
		out.WriteString(before)
		if !found {
			return out.String()
		}
		_, rest, found = strings.Cut(comment, "*/")
		if !found {
			return out.String()
		}
	}
}

func cssRules(cssText string) (selectors, utilities []string) {
	clean := stripCSSComments(cssText)
	stack := []string{""}
	var head strings.Builder
	skipDepth := 0
	for i := 0; i < len(clean); i++ {
		switch ch := clean[i]; ch {
		case '{':
			prelude := strings.TrimSpace(head.String())
			head.Reset()
			if skipDepth > 0 || strings.HasPrefix(prelude, "@keyframes") {
				skipDepth++
				continue
			}
			parent := stack[len(stack)-1]
			if strings.HasPrefix(prelude, "@") {
				if utility, ok := strings.CutPrefix(prelude, "@utility "); ok {
					utility = strings.TrimSpace(utility)
					utilities = append(utilities, utility)
					stack = append(stack, ":is(."+utility+")")
				} else {
					stack = append(stack, parent)
				}
				continue
			}
			var full []string
			for _, part := range splitSelector(prelude) {
				if part == "" {
					continue
				}
				switch {
				case parent == "":
				case strings.Contains(part, "&"):
					part = strings.ReplaceAll(part, "&", parent)
				default:
					part = parent + " " + part
				}
				full = append(full, part)
			}
			selectors = append(selectors, full...)
			next := parent
			if len(full) > 0 {
				next = ":is(" + strings.Join(full, ", ") + ")"
			}
			stack = append(stack, next)
		case '}':
			head.Reset()
			if skipDepth > 0 {
				skipDepth--
			} else if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		case ';':
			head.Reset()
		default:
			head.WriteByte(ch)
		}
	}
	return selectors, utilities
}

func selectorSubjects(selector string, polarity selectorPolarity) (subjects, others []compound) {
	for _, part := range splitSelector(selector) {
		ways := []compound{{classes: nil, conds: nil}}
		for i := 0; i < len(part); {
			switch ch := part[i]; {
			case isASCIISpace(ch) || ch == '>' || ch == '+' || ch == '~':
				for _, way := range ways {
					if len(way.classes)+len(way.conds) > 0 {
						others = append(others, way)
					}
				}
				ways = []compound{{classes: nil, conds: nil}}
				i++
			case ch == '.':
				cls := identPrefix(part[i+1:])
				for w := range ways {
					ways[w].classes = append(ways[w].classes, cls)
				}
				i += 1 + len(cls)
			case ch == '[':
				end := scanUntil(part[i:], func(b byte) bool { return b == ']' })
				inside := strings.TrimSpace(part[i+1 : i+end])
				if strings.HasPrefix(inside, "data-") {
					attr, val, hasVal := strings.Cut(inside, "=")
					cond := selectedRule{class: "", attr: strings.TrimSpace(attr), value: strings.Trim(strings.TrimSpace(val), `"'`), anyValue: !hasVal && polarity == positiveSelector}
					for w := range ways {
						ways[w].conds = append(ways[w].conds, cond)
					}
				}
				i = min(i+end+1, len(part))
			case ch == ':':
				i++
				pseudoElem := i < len(part) && part[i] == ':'
				for i < len(part) && part[i] == ':' {
					i++
				}
				pseudo := identPrefix(part[i:])
				i += len(pseudo)
				if i >= len(part) || part[i] != '(' {
					continue
				}
				end := closingParen(part, i)
				args := part[i+1 : end]
				i = min(end+1, len(part))
				if pseudoElem {
					continue
				}
				switch pseudo {
				case "is", "where":
					inside, _ := selectorSubjects(args, polarity)
					ways = mergeCompounds(ways, inside)
				case "not":
					inside, _ := selectorSubjects(args, negatedSelector)
					ways = mergeNegated(ways, inside)
				case "has":
					inside, nested := selectorSubjects(args, positiveSelector)
					others = append(others, nested...)
					others = append(others, inside...)
				}
			default:
				i++
			}
		}
		subjects = append(subjects, ways...)
	}
	return subjects, others
}

func mergeCompounds(left, right []compound) []compound {
	out := make([]compound, 0, len(left)*len(right))
	for _, lhs := range left {
		for _, rhs := range right {
			out = append(out, compound{
				classes: slices.Concat(lhs.classes, rhs.classes),
				conds:   slices.Concat(lhs.conds, rhs.conds),
			})
		}
	}
	return out
}

func mergeNegated(left, negated []compound) []compound {
	out := make([]compound, 0, len(left)*len(negated))
	for _, lhs := range left {
		for _, rhs := range negated {
			out = append(out, compound{
				classes: slices.Clone(lhs.classes),
				conds:   slices.Concat(lhs.conds, rhs.conds),
			})
		}
	}
	return out
}

func closingParen(selector string, open int) int {
	depth := 0
	for i := open; i < len(selector); i++ {
		switch selector[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return len(selector)
}

func splitSelector(selector string) []string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(selector); i++ {
		switch selector[i] {
		case '(', '[':
			depth++
		case ')', ']':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(selector[start:i]))
				start = i + 1
			}
		}
	}
	return append(parts, strings.TrimSpace(selector[start:]))
}

func identPrefix(text string) string {
	return text[:scanUntil(text, func(ch byte) bool { return !isNameByte(ch) })]
}

func isNameByte(ch byte) bool {
	return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '-'
}
