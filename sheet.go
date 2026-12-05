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

// @invariant: immutable once returned by deriveFacts; safe for concurrent readers without locks.
type facts struct {
	siteHref    string
	consoleHref string
	sets        [3]vocab
}

// @trap: the built stylesheets, not the parts' sources: the bytes Assets serves are flat CSS, and a class,
// a value or a color read from them cannot differ from what the page draws
type kitSources struct {
	siteHref, consoleHref         string
	siteCSS, consoleCSS, themeCSS string
}

var embeddedKit = sync.OnceValue(loadFacts)

func loadFacts() facts {
	siteSheet, consoleSheet := site(), console()
	derived, err := deriveFacts(kitSources{
		siteHref:    siteSheet.url,
		consoleHref: consoleSheet.url,
		siteCSS:     string(siteSheet.plain),
		consoleCSS:  string(consoleSheet.plain),
		themeCSS:    css("theme.css"),
	})
	if err != nil {
		panic(err)
	}
	return derived
}

func deriveFacts(src kitSources) (facts, error) {
	siteSheet, err := readBuiltSheet(src.siteCSS)
	if err != nil {
		return facts{}, fmt.Errorf("the site stylesheet: %w", err)
	}
	consoleSheet, err := readBuiltSheet(src.consoleCSS)
	if err != nil {
		return facts{}, fmt.Errorf("the console stylesheet: %w", err)
	}
	colors, err := themeColors(src.themeCSS)
	if err != nil {
		return facts{}, fmt.Errorf("theme.css: %w", err)
	}
	siteSlots, err := slotUtilities(colors, siteSheet.slots)
	if err != nil {
		return facts{}, fmt.Errorf("the site stylesheet: %w", err)
	}
	consoleSlots, err := slotUtilities(colors, consoleSheet.slots)
	if err != nil {
		return facts{}, fmt.Errorf("the console stylesheet: %w", err)
	}
	bothSlots, err := slotUtilities(colors, siteSheet.slots, consoleSheet.slots)
	if err != nil {
		return facts{}, fmt.Errorf("the two stylesheets together: %w", err)
	}

	siteAlone := classesOfOneSet(siteSheet.namedOutsideBase, consoleSheet.namedOutsideBase)
	consoleAlone := classesOfOneSet(consoleSheet.namedOutsideBase, siteSheet.namedOutsideBase)
	bothClasses := maps.Clone(siteSheet.namedOutsideBase)
	maps.Copy(bothClasses, consoleSheet.namedOutsideBase)
	derived := facts{
		siteHref:    src.siteHref,
		consoleHref: src.consoleHref,
		sets: [3]vocab{
			setBoth: newVocab(vocabSources{
				sheetLabel:      "ciderui",
				crossSetRefusal: "",
				named:           bothClasses,
				otherClasses:    nil,
				slots:           bothSlots,
				takes:           slices.Concat(siteSheet.takes, consoleSheet.takes),
			}),
			setSite: newVocab(vocabSources{
				sheetLabel:      "the site stylesheet this page links",
				crossSetRefusal: "a console class; this page links the site stylesheet",
				named:           siteSheet.namedOutsideBase,
				otherClasses:    consoleAlone,
				slots:           siteSlots,
				takes:           siteSheet.takes,
			}),
			setConsole: newVocab(vocabSources{
				sheetLabel:      "the console stylesheet this page links",
				crossSetRefusal: "a site class; this page links the console stylesheet",
				named:           consoleSheet.namedOutsideBase,
				otherClasses:    siteAlone,
				slots:           consoleSlots,
				takes:           consoleSheet.takes,
			}),
		},
	}
	if err := requireDataAttrs(derived.sets[setBoth]); err != nil {
		return facts{}, err
	}
	return derived, nil
}

// @invariant: CheckMarkup says what to write on a class with no default (markup.go's requiredDataAttr) by the
// values the kit's rules select, so a required attribute no rule selects a value for would leave that message unsaid
func requireDataAttrs(both vocab) error {
	var problems []string
	for class, needed := range requiredDataAttr {
		if spec, ok := findDataSpec(both.classData[class], needed); !ok || len(spec.values) == 0 {
			problems = append(problems, fmt.Sprintf("%s's %s", class, needed))
		}
	}
	if len(problems) == 0 {
		return nil
	}
	slices.Sort(problems)
	return fmt.Errorf("a part's class names a required attribute that no rule of the kit's stylesheets selects a value on: %s (requiredDataAttr in markup.go): write a rule that selects one, .<class>[<attribute>=\"…\"], or take the class out of requiredDataAttr", strings.Join(problems, ", "))
}

type builtSheet struct {
	namedOutsideBase map[string]bool
	takes            []taking
	slots            map[string]string
}

func readBuiltSheet(cssText string) (builtSheet, error) {
	sheet := builtSheet{namedOutsideBase: map[string]bool{}, takes: nil, slots: map[string]string{}}
	rules, err := cssRules(cssText)
	if err != nil {
		return sheet, err
	}
	for _, rule := range rules {
		named, takes, err := readSelector(rule.selector)
		if err != nil {
			return sheet, err
		}
		for _, class := range named {
			sheet.namedOutsideBase[class] = sheet.namedOutsideBase[class] || !rule.inBaseLayer
		}
		sheet.takes = append(sheet.takes, takes...)
		decls, err := cssDeclarations(rule.body)
		if err != nil {
			return sheet, err
		}
		for _, decl := range decls {
			slot, isVar := varTarget(decl.value)
			if !isVar || !strings.HasPrefix(decl.name, "--cui-set-") || !strings.HasPrefix(slot, "--cui-c-") {
				continue
			}
			if other, bound := sheet.slots[decl.name]; bound && other != slot {
				return sheet, fmt.Errorf("%s is bound to two slots, %s and %s", decl.name, other, slot)
			}
			sheet.slots[decl.name] = slot
		}
	}
	return sheet, nil
}

// @trap: base.css's coarse-pointer touch target names classes of both sets in both built stylesheets, inside
// @layer base, so a class both name is the set's whose own rules name it outside that layer
func classesOfOneSet(named, otherNamed map[string]bool) map[string]bool {
	alone := map[string]bool{}
	for class, outsideBase := range named {
		if otherOutsideBase, inOther := otherNamed[class]; !inOther || outsideBase && !otherOutsideBase {
			alone[class] = true
		}
	}
	return alone
}

type vocabSources struct {
	sheetLabel, crossSetRefusal string
	named, otherClasses         map[string]bool
	slots                       map[slotKey]string
	takes                       []taking
}

func newVocab(src vocabSources) vocab {
	classSet := map[string]bool{}
	for class := range src.named {
		if !src.otherClasses[class] {
			classSet[class] = true
		}
	}

	type classAttrKey struct{ class, attr string }
	type rawEntry struct {
		anyValue bool
		values   []string
	}
	entries := map[classAttrKey]*rawEntry{}
	for _, taken := range src.takes {
		if !classSet[taken.class] {
			continue
		}
		key := classAttrKey{class: taken.class, attr: taken.attr}
		entry := entries[key]
		if entry == nil {
			entry = &rawEntry{anyValue: false, values: nil}
			entries[key] = entry
		}
		if taken.anyValue {
			entry.anyValue = true
		} else {
			entry.values = append(entry.values, taken.value)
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

type themeColor struct{ themeVar, utility, prefix, setVar string }

func themeColors(themeCSS string) ([]themeColor, error) {
	rules, err := cssRules(themeCSS)
	if err != nil {
		return nil, err
	}
	var colors []themeColor
	for _, rule := range rules {
		if !strings.HasPrefix(rule.selector, "@theme") {
			continue
		}
		decls, err := cssDeclarations(rule.body)
		if err != nil {
			return nil, err
		}
		for _, decl := range decls {
			setVar, isVar := varTarget(decl.value)
			if !isVar || !strings.HasPrefix(setVar, "--cui-set-") {
				continue
			}
			for _, namespace := range themeUtilities {
				if name, ok := strings.CutPrefix(decl.name, namespace.variablePrefix); ok && name != "" {
					for _, prefix := range namespace.prefixes {
						colors = append(colors, themeColor{themeVar: decl.name, utility: prefix + "-" + name, prefix: prefix, setVar: setVar})
					}
				}
			}
		}
	}
	return colors, nil
}

func slotUtilities(colors []themeColor, bindings ...map[string]string) (map[slotKey]string, error) {
	utilities := map[slotKey]string{}
	for _, slots := range bindings {
		for _, color := range colors {
			slot, bound := slots[color.setVar]
			if !bound {
				return nil, fmt.Errorf("it binds no --cui-c-* slot to %s, which theme.css's %s reads: bind one in that stylesheet, or take the variable out of theme.css", color.setVar, color.themeVar)
			}
			key := slotKey{prefix: color.prefix, slot: slot}
			if other, named := utilities[key]; named && other != color.utility {
				return nil, fmt.Errorf("%s-(%s) has two utilities, %s and %s: give the two variables different slots", color.prefix, slot, other, color.utility)
			}
			utilities[key] = color.utility
		}
	}
	return utilities, nil
}
