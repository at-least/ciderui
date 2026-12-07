package ciderui

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// @external: ARIA's allowed values for stateful aria-* attributes, since invalid values fail silently in assistive technology.
var ariaValues = map[string][]string{
	"aria-checked":  {"false", "mixed", "true"},
	"aria-current":  {"date", "false", "location", "page", "step", "time", "true"},
	"aria-disabled": {"false", "true"},
	"aria-expanded": {"false", "true"},
	"aria-invalid":  {"false", "grammar", "spelling", "true"},
	"aria-pressed":  {"false", "mixed", "true"},
	"aria-selected": {"false", "true"},
	"aria-sort":     {"ascending", "descending", "none", "other"},
}

// @trap: cannot be inferred from stylesheets because these classes lack a default look without their data-* attribute (decision 51).
var requiredDataAttr = map[string]string{
	"cui-console-banner": "data-color",
	"cui-console-empty":  "data-size",
}

// CheckMarkup returns a line for each problem in html, nil when there is none.
// A cui-* class the stylesheet the page links does not hold, either set's for a
// fragment (a misspelt one, or the other set's, styles nothing). A class with no
// default written without its data-* attribute (cui-console-banner with no
// data-color). A color written by its slot (text-(--cui-c-…)) that the set
// names by a utility. On an element with a cui-* class:
// a value of a data-* attribute some rule selects that no
// rule selects for that element's classes (it renders the default, silently),
// and a value of a stateful aria-* attribute ARIA holds none of (wrong for
// assistive technology, drawn by nothing). On any element, an attribute written
// twice (the browser keeps the first, silently). On a whole page, an id written
// on two elements (a reference reaches only the first) and a reference to an id
// the page lacks (a skip link to no #main moves nothing); a fragment's may name
// the page around it. A data-* or an aria-* no rule selects and every
// other aria-* are the page's own. For a site's tests, on each page it renders;
// site.Page and console.ConsolePage check themselves under go test.
func CheckMarkup(html string) []string {
	sheets := embeddedKit()
	tags := scanHTML(html)
	return checkMarkup(sheets, detectSet(sheets, tags), isPage(tags), tags)
}

func checkMarkup(sheets facts, set sheetSet, page bool, tags []startTag) []string {
	active := &sheets.sets[set]
	var problems []string
	for _, tag := range tags {
		problems = append(problems, elementProblems(active, tag)...)
	}
	if page {
		problems = append(problems, pageIDProblems(tags)...)
	}
	return problems
}

func detectSet(sheets facts, tags []startTag) sheetSet {
	for _, tag := range tags {
		if tag.lower != "link" {
			continue
		}
		switch tag.firstAttr("href") {
		case sheets.siteHref:
			return setSite
		case sheets.consoleHref:
			return setConsole
		}
	}
	return setBoth
}

func isPage(tags []startTag) bool {
	return slices.ContainsFunc(tags, func(tag startTag) bool { return tag.lower == "html" })
}

func elementProblems(active *vocab, tag startTag) []string {
	element := tag.formatElement()
	var problems []string
	var cuiClasses []string
	for _, token := range strings.Fields(tag.firstAttr("class")) {
		if strings.HasPrefix(token, "cui-") {
			cuiClasses = append(cuiClasses, token)
			continue
		}
		if utility, ok := slotUtility(token, active.slotUtilities); ok {
			problems = append(problems, fmt.Sprintf("class %q on %s: write %s, the set's name for this color", token, element, utility))
		}
	}
	for _, class := range cuiClasses {
		switch {
		case active.classSet[class]:
			needed, needsOne := requiredDataAttr[class]
			if needsOne && !slices.ContainsFunc(tag.attrs, func(a htmlAttr) bool { return a.lower == needed }) {
				if spec, ok := findDataSpec(active.classData[class], needed); ok && spec.orQuoted != "" {
					problems = append(problems, fmt.Sprintf("class %q on %s: write %s %s; it has no default", class, element, needed, spec.orQuoted))
				}
			}
		case active.otherClasses[class]:
			problems = append(problems, fmt.Sprintf("class %q on %s: %s", class, element, active.crossSetRefusal))
		default:
			hint := cmp.Or(nearestClass(class, active.sortedClasses), partClassesHint(class, active.sortedClasses))
			problems = append(problems, fmt.Sprintf("class %q on %s: %s has no such class%s", class, element, active.sheetLabel, hint))
		}
	}
	var seen []string
	for _, attr := range tag.attrs {
		if slices.Contains(seen, attr.lower) {
			problems = append(problems, fmt.Sprintf("%s on %s: written twice, and the browser keeps the first", attr.name, element))
			continue
		}
		seen = append(seen, attr.lower)
	}
	if len(cuiClasses) == 0 {
		return problems
	}
	problems = append(problems, dataAttrProblems(active, tag, cuiClasses)...)
	for _, attr := range tag.attrs {
		legal, isStateful := ariaValues[attr.lower]
		if !isStateful || slices.Contains(legal, attr.value) {
			continue
		}
		quoted := make([]string, len(legal))
		for i, val := range legal {
			quoted[i] = strconv.Quote(val)
		}
		problems = append(problems, fmt.Sprintf("%s on %s: not a value of %s (%s)", attr, element, attr.lower, joinWords(quoted, "or")))
	}
	return problems
}

func slotUtility(class string, utilities map[slotKey]string) (string, bool) {
	open := strings.Index(class, "-(--cui-c-")
	if open < 0 {
		return "", false
	}
	end := strings.IndexByte(class[open:], ')')
	if end < 0 {
		return "", false
	}
	variants, prefix := "", class[:open]
	if colon := strings.LastIndexByte(prefix, ':'); colon >= 0 {
		variants, prefix = prefix[:colon+1], prefix[colon+1:]
	}
	slot := class[open+2 : open+end]
	if name := utilities[slotKey{prefix: prefix, slot: slot}]; name != "" {
		return variants + name + class[open+end+1:], true
	}
	return "", false
}

// @invariant: beyond 2 byte-edits, an unknown cui-* token is a page's own name
// more often than a typo of the kit's (decision 50).
const maxTypoDistance = 2

func nearestClass(class string, sortedClasses []string) string {
	best, bestDist := "", maxTypoDistance+1
	for _, candidate := range sortedClasses {
		diff := len(class) - len(candidate)
		if diff < -maxTypoDistance || diff > maxTypoDistance {
			continue
		}
		// @invariant: sortedClasses is strictly ascending, so strict '<' keeps the
		// lexicographically first candidate on equal edit distances.
		if dist := editDistance(class, candidate); dist < bestDist {
			best, bestDist = candidate, dist
		}
	}
	if best == "" {
		return ""
	}
	return "; did you mean " + best
}

func editDistance(source, target string) int {
	prev := make([]int, len(target)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(source); i++ {
		diag := prev[0]
		prev[0] = i
		for j := 1; j <= len(target); j++ {
			cost := 1
			if source[i-1] == target[j-1] {
				cost = 0
			}
			up := prev[j]
			prev[j] = min(up+1, prev[j-1]+1, diag+cost)
			diag = up
		}
	}
	return prev[len(target)]
}

func partClassesHint(class string, sortedClasses []string) string {
	rest := strings.TrimPrefix(class, "cui-")
	prefix := "cui-"
	if after, ok := strings.CutPrefix(rest, "console-"); ok {
		prefix, rest = "cui-console-", after
	}
	head, _, _ := strings.Cut(rest, "-")
	block := prefix + head
	blockPrefix := block + "-"
	var matches []string
	for _, candidate := range sortedClasses {
		if candidate == block || strings.HasPrefix(candidate, blockPrefix) {
			matches = append(matches, candidate)
		}
	}
	switch len(matches) {
	case 0:
		return ""
	case 1:
		return fmt.Sprintf("; the only %s class is %s", block, matches[0])
	default:
		return fmt.Sprintf("; the %s classes are %s", block, joinWords(matches, "and"))
	}
}

func joinWords(items []string, conjunction string) string {
	last := items[len(items)-1]
	if len(items) == 1 {
		return last
	}
	return strings.Join(items[:len(items)-1], ", ") + " " + conjunction + " " + last
}

func findDataSpec(specs []dataSpec, attr string) (dataSpec, bool) {
	for _, spec := range specs {
		if spec.attr == attr {
			return spec, true
		}
	}
	return dataSpec{attr: "", anyValue: false, values: nil, orQuoted: "", noDefault: false}, false
}

func dataAttrProblems(active *vocab, tag startTag, cuiClasses []string) []string {
	var problems []string
	for _, attr := range tag.attrs {
		if !active.controlledDataAttrs[attr.lower] {
			continue
		}
		accepted := slices.ContainsFunc(cuiClasses, func(class string) bool {
			spec, ok := findDataSpec(active.classData[class], attr.lower)
			return ok && (spec.anyValue || slices.Contains(spec.values, attr.value))
		})
		if accepted {
			continue
		}
		var takes []string
		for _, class := range cuiClasses {
			spec, ok := findDataSpec(active.classData[class], attr.lower)
			if !ok || spec.anyValue {
				continue
			}
			clause := fmt.Sprintf("%s takes %s %s", class, attr.lower, spec.orQuoted)
			if !spec.noDefault {
				clause += ", or none for its default"
			}
			takes = append(takes, clause)
		}
		allowed := strings.Join(takes, "; ")
		if len(takes) == 0 {
			allowed = "none of its classes takes " + attr.lower + classFallbackClauses(active, cuiClasses)
		}
		problems = append(problems, fmt.Sprintf("%s on %s: %s", attr, tag.formatElement(), allowed))
	}
	return problems
}

func classFallbackClauses(active *vocab, cuiClasses []string) string {
	var clauses []string
	for _, class := range cuiClasses {
		for _, spec := range active.classData[class] {
			if spec.anyValue {
				clauses = append(clauses, fmt.Sprintf("%s takes %s", class, spec.attr))
			} else {
				clauses = append(clauses, fmt.Sprintf("%s takes %s %s", class, spec.attr, spec.orQuoted))
			}
		}
	}
	if len(clauses) == 0 {
		return ""
	}
	return "; " + strings.Join(clauses, "; ")
}

func pageIDProblems(tags []startTag) []string {
	var problems []string
	owners := map[string]string{}
	for _, tag := range tags {
		for _, attr := range tag.attrs {
			if attr.lower != "id" {
				continue
			}
			if attr.value != "" {
				if firstOwner, exists := owners[attr.value]; exists {
					problems = append(problems, fmt.Sprintf("%s on %s: already on %s", attr, tag.formatElement(), firstOwner))
				} else {
					owners[attr.value] = tag.formatElement()
				}
			}
			// @external: browsers ignore a second id attribute on the same element, which the duplicate-attribute check already reports.
			break
		}
	}
	for _, tag := range tags {
		for _, attr := range tag.attrs {
			var targets []string
			switch attr.lower {
			case "popovertarget", "commandfor", "form":
				targets = []string{attr.value}
			case "aria-labelledby", "aria-describedby", "aria-controls":
				targets = strings.Fields(attr.value)
			case "for":
				// @external: HTML5 defines <output for> as a space-separated token list of IDs,
				// whereas <label for> names a single ID.
				if tag.lower == "output" {
					targets = strings.Fields(attr.value)
				} else {
					targets = []string{attr.value}
				}
			case "href":
				if fragment, ok := strings.CutPrefix(attr.value, "#"); ok && fragment != "" {
					targets = []string{fragment}
				}
			}
			for _, target := range targets {
				if owners[target] == "" {
					problems = append(problems, fmt.Sprintf("%s on %s: this page has no id %q", attr, tag.formatElement(), target))
				}
			}
		}
	}
	return problems
}

// @external: HTML matches attribute names ASCII case-insensitively while diagnostics
// keep the page's written casing and distinguish bare attributes from empty ="..." values.
type htmlAttr struct {
	name     string
	lower    string
	value    string
	hasValue bool
}

func (a htmlAttr) String() string {
	if !a.hasValue {
		return a.name
	}
	return fmt.Sprintf("%s=%q", a.name, a.value)
}

type startTag struct {
	name  string
	lower string
	attrs []htmlAttr
}

func (t startTag) formatElement() string {
	if class := t.firstAttr("class"); class != "" {
		return fmt.Sprintf("<%s class=%q>", t.name, class)
	}
	return "<" + t.name + ">"
}

func (t startTag) firstAttr(lowerName string) string {
	for _, attr := range t.attrs {
		if attr.lower == lowerName {
			return attr.value
		}
	}
	return ""
}

// @trap: golang.org/x/net/html lowercases tag/attribute names in place, erases bare vs =""
// distinction, decodes entities, drops truncated EOF tags, and skips RCDATA beyond script/style.
func scanHTML(html string) []startTag {
	var tags []startTag
	rest := html
	for {
		lt := strings.IndexByte(rest, '<')
		if lt < 0 {
			return tags
		}
		rest = rest[lt+1:]
		if after, ok := strings.CutPrefix(rest, "!--"); ok {
			_, rest, _ = strings.Cut(after, "-->")
			continue
		}
		if rest == "" || !isASCIILetter(rest[0]) {
			continue
		}
		end := scanUntil(rest, func(ch byte) bool { return isASCIISpace(ch) || ch == '>' || ch == '/' })
		rawName := rest[:end]
		tag := startTag{name: rawName, lower: asciiLower(rawName), attrs: nil}
		rest = rest[end:]
		for {
			rest = rest[scanUntil(rest, func(ch byte) bool { return !isASCIISpace(ch) && ch != '/' }):]
			if rest == "" {
				break
			}
			if rest[0] == '>' {
				rest = rest[1:]
				break
			}
			attrEnd := scanUntil(rest, func(ch byte) bool { return isASCIISpace(ch) || ch == '=' || ch == '>' || ch == '/' })
			if attrEnd == 0 {
				rest = rest[1:]
				continue
			}
			rawAttr := rest[:attrEnd]
			attr := htmlAttr{name: rawAttr, lower: asciiLower(rawAttr), value: "", hasValue: false}
			rest = rest[attrEnd:]
			if after, ok := strings.CutPrefix(rest, "="); ok {
				attr.hasValue = true
				if after != "" && (after[0] == '"' || after[0] == '\'') {
					attr.value, rest, _ = strings.Cut(after[1:], after[:1])
				} else {
					valEnd := scanUntil(after, func(ch byte) bool { return isASCIISpace(ch) || ch == '>' })
					attr.value, rest = after[:valEnd], after[valEnd:]
				}
			}
			tag.attrs = append(tag.attrs, attr)
		}
		tags = append(tags, tag)
		// @external: HTML raw-text elements skip everything up to an ASCII case-insensitive
		// </script or </style closing prefix (decision 52).
		if tag.lower == "script" || tag.lower == "style" {
			closeTag := "</" + tag.lower
			closeIdx := strings.Index(asciiLower(rest), closeTag)
			if closeIdx < 0 {
				return tags
			}
			rest = rest[closeIdx+len(closeTag):]
		}
	}
}

func scanUntil(text string, stop func(byte) bool) int {
	for i := 0; i < len(text); i++ {
		if stop(text[i]) {
			return i
		}
	}
	return len(text)
}

func isASCIILetter(ch byte) bool {
	return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z'
}

func isASCIISpace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\f'
}

// @trap: strings.ToLower and strings.EqualFold fold Unicode 'ſ' and 'K' to ASCII 's' and 'k',
// whereas HTML5 tag and attribute matching is strictly ASCII case-insensitive.
func asciiLower(text string) string {
	for i := 0; i < len(text); i++ {
		if text[i] >= 'A' && text[i] <= 'Z' {
			buf := []byte(text)
			for j := i; j < len(buf); j++ {
				if buf[j] >= 'A' && buf[j] <= 'Z' {
					buf[j] += 'a' - 'A'
				}
			}
			return string(buf)
		}
	}
	return text
}
