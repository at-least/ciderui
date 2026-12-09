package ciderui

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/newlix/thtml"
)

// ARIA's allowed values for stateful aria-* attributes, since invalid values fail silently in assistive technology.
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

// cannot be inferred from stylesheets because these classes lack a default look without their data-* attribute (decision 51).
var requiredDataAttr = map[string]string{
	"cui-console-banner": "data-color",
	"cui-console-empty":  "data-size",
}

// CheckMarkup returns a line for each problem in html, nil when there is none: for a site's tests, on each
// page it renders (site.Page and console.ConsolePage check themselves under go test). The kit's rules (its
// classes, the data-* and aria-* values they read, and on a console page one h1, its content's title) come first,
// then thtml.CheckPage's refusals, each line the element's start tag and the problem. A data-* no rule selects and
// an aria-* that holds no state are the page's own.
func CheckMarkup(html string) []string {
	sheets := embeddedKit()
	tags := scanHTML(html)
	problems := checkMarkup(sheets, detectSet(sheets, tags), tags)
	for _, refusal := range thtml.CheckPage(html) {
		problems = append(problems, refusal.String())
	}
	return problems
}

func checkMarkup(sheets facts, set sheetSet, tags []startTag) []string {
	active := &sheets.sets[set]
	var problems []string
	h1s := 0
	for _, tag := range tags {
		problems = append(problems, elementProblems(active, tag)...)
		if set == setConsole && tag.name == "h1" {
			if h1s++; h1s > 1 {
				problems = append(problems, tag.element()+": a console page has one h1, its ConsoleContent's Title: write this title as a console.ConsoleSection's, whose heading is an h2")
			}
		}
	}
	return problems
}

func detectSet(sheets facts, tags []startTag) sheetSet {
	for _, tag := range tags {
		if tag.name != "link" {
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

func elementProblems(active *vocab, tag startTag) []string {
	element := tag.element()
	var problems []string
	var cuiClasses []string
	for _, token := range strings.Fields(tag.firstAttr("class")) {
		if strings.HasPrefix(token, "cui-") {
			cuiClasses = append(cuiClasses, token)
			continue
		}
		if utility, ok := slotUtility(token, active.slotUtilities); ok {
			problems = append(problems, fmt.Sprintf("%s: class %q: write %s, the set's name for this color", element, token, utility))
		}
	}
	for _, class := range cuiClasses {
		switch {
		case active.classSet[class]:
			needed, needsOne := requiredDataAttr[class]
			if needsOne && !slices.ContainsFunc(tag.attrs, func(a htmlAttr) bool { return a.name == needed }) {
				if spec, ok := findDataSpec(active.classData[class], needed); ok && spec.orQuoted != "" {
					problems = append(problems, fmt.Sprintf("%s: class %q: write %s %s; it has no default", element, class, needed, spec.orQuoted))
				}
			}
		case active.otherClasses[class]:
			problems = append(problems, fmt.Sprintf("%s: class %q: %s", element, class, active.crossSetRefusal))
		default:
			hint := cmp.Or(nearestClass(class, active.sortedClasses), partClassesHint(class, active.sortedClasses))
			problems = append(problems, fmt.Sprintf("%s: class %q: %s has no such class%s", element, class, active.sheetLabel, hint))
		}
	}
	if len(cuiClasses) == 0 {
		return problems
	}
	problems = append(problems, dataAttrProblems(active, tag, cuiClasses)...)
	for _, attr := range tag.attrs {
		legal, isStateful := ariaValues[attr.name]
		if !isStateful || slices.Contains(legal, attr.value) {
			continue
		}
		quoted := make([]string, len(legal))
		for i, val := range legal {
			quoted[i] = strconv.Quote(val)
		}
		problems = append(problems, fmt.Sprintf("%s: %s is not a value of %s (%s)", element, attr, attr.name, joinWords(quoted, "or")))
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

// beyond 2 byte-edits, an unknown cui-* token is a page's own name
// more often than a typo of the kit's (decision 50).
const maxTypoDistance = 2

func nearestClass(class string, sortedClasses []string) string {
	best, bestDist := "", maxTypoDistance+1
	for _, candidate := range sortedClasses {
		diff := len(class) - len(candidate)
		if diff < -maxTypoDistance || diff > maxTypoDistance {
			continue
		}
		// sortedClasses is strictly ascending, so strict '<' keeps the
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
		if !active.controlledDataAttrs[attr.name] {
			continue
		}
		accepted := slices.ContainsFunc(cuiClasses, func(class string) bool {
			spec, ok := findDataSpec(active.classData[class], attr.name)
			return ok && (spec.anyValue || slices.Contains(spec.values, attr.value))
		})
		if accepted {
			continue
		}
		var takes []string
		for _, class := range cuiClasses {
			spec, ok := findDataSpec(active.classData[class], attr.name)
			if !ok || spec.anyValue {
				continue
			}
			clause := fmt.Sprintf("%s takes %s %s", class, attr.name, spec.orQuoted)
			if !spec.noDefault {
				clause += ", or none for its default"
			}
			takes = append(takes, clause)
		}
		allowed := strings.Join(takes, "; ")
		if len(takes) == 0 {
			allowed = "none of its classes takes " + attr.name + classFallbackClauses(active, cuiClasses)
		}
		problems = append(problems, fmt.Sprintf("%s: %s: %s", tag.element(), attr, allowed))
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

// an attribute as HTML matches it, its name ASCII-lowercased; a diagnostic tells a bare attribute from an empty ="..."
type htmlAttr struct {
	name     string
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
	name  string // ASCII-lowercased
	attrs []htmlAttr
}

// element is the start tag as thtml.Refusal names it, so CheckMarkup's lines have one shape: its name, with its id
// or else its class
func (t startTag) element() string {
	for _, name := range []string{"id", "class"} {
		if v := t.firstAttr(name); v != "" {
			return fmt.Sprintf("<%s %s=%q>", t.name, name, v)
		}
	}
	return "<" + t.name + ">"
}

func (t startTag) firstAttr(lowerName string) string {
	for _, attr := range t.attrs {
		if attr.name == lowerName {
			return attr.value
		}
	}
	return ""
}

// golang.org/x/net/html lowercases tag/attribute names in place, erases bare vs =""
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
		tag := startTag{name: asciiLower(rawName), attrs: nil}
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
			attr := htmlAttr{name: asciiLower(rawAttr), value: "", hasValue: false}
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
		// HTML raw-text elements skip everything up to an ASCII case-insensitive
		// </script or </style closing prefix (decision 52).
		if tag.name == "script" || tag.name == "style" {
			closeTag := "</" + tag.name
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

// strings.ToLower and strings.EqualFold fold Unicode 'ſ' and 'K' to ASCII 's' and 'k',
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
