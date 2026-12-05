package ciderui

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type cssRule struct {
	inBaseLayer bool
	selector    string
	body        string
}

type cssDecl struct{ name, value string }

// @invariant: reads the flat CSS Tailwind builds and theme.css, and returns an error for any other form:
// a form taken for something it is not would drop a class or a value from CheckMarkup in silence
func cssRules(css string) ([]cssRule, error) {
	clean, err := withoutCSSComments(css)
	if err != nil {
		return nil, err
	}
	return appendCSSRules(nil, clean, false)
}

func appendCSSRules(rules []cssRule, css string, inBaseLayer bool) ([]cssRule, error) {
	start := 0
	for i := 0; i < len(css); i++ {
		switch css[i] {
		case '"', '\'':
			end, err := cssStringEnd(css, i)
			if err != nil {
				return nil, err
			}
			i = end - 1
		case ';':
			if statement := strings.TrimSpace(css[start:i]); !strings.HasPrefix(statement, "@") {
				return nil, fmt.Errorf("a declaration outside a rule: %s", clip(statement))
			}
			start = i + 1
		case '}':
			return nil, errors.New("a } that closes no block")
		case '{':
			prelude := strings.TrimSpace(css[start:i])
			end, nested, err := cssBlockEnd(css, i)
			if err != nil {
				return nil, err
			}
			block := css[i+1 : end]
			atRule, _, _ := strings.Cut(prelude, " ")
			switch atRule {
			case "@layer", "@media", "@supports", "@starting-style", "@container":
				rules, err = appendCSSRules(rules, block, inBaseLayer || prelude == "@layer base")
				if err != nil {
					return nil, err
				}
			case "@font-face", "@keyframes", "@property":
			default:
				if strings.HasPrefix(prelude, "@") && atRule != "@theme" {
					return nil, unread("the at-rule " + clip(prelude))
				}
				if nested {
					return nil, unread("a rule nested in the rule of " + clip(prelude))
				}
				rules = append(rules, cssRule{inBaseLayer: inBaseLayer, selector: prelude, body: block})
			}
			i, start = end, end+1
		}
	}
	if rest := strings.TrimSpace(css[start:]); rest != "" {
		return nil, fmt.Errorf("text after the last rule: %s", clip(rest))
	}
	return rules, nil
}

func withoutCSSComments(css string) (string, error) {
	var out strings.Builder
	for i := 0; i < len(css); {
		switch {
		case strings.HasPrefix(css[i:], "/*"):
			length := strings.Index(css[i+2:], "*/")
			if length < 0 {
				return "", fmt.Errorf("a comment that never closes: %s", clip(css[i:]))
			}
			i += length + 4
		case css[i] == '"' || css[i] == '\'':
			end, err := cssStringEnd(css, i)
			if err != nil {
				return "", err
			}
			out.WriteString(css[i:end])
			i = end
		default:
			out.WriteByte(css[i])
			i++
		}
	}
	return out.String(), nil
}

func cssStringEnd(css string, open int) (int, error) {
	for i := open + 1; i < len(css); i++ {
		switch css[i] {
		case '\\':
			i++
		case css[open]:
			return i + 1, nil
		}
	}
	return 0, fmt.Errorf("a string that never closes: %s", clip(css[open:]))
}

func cssBlockEnd(css string, open int) (end int, nested bool, err error) {
	depth := 0
	for i := open; i < len(css); i++ {
		switch css[i] {
		case '"', '\'':
			after, stringErr := cssStringEnd(css, i)
			if stringErr != nil {
				return 0, false, stringErr
			}
			i = after - 1
		case '{':
			depth++
			nested = nested || depth > 1
		case '}':
			depth--
			if depth == 0 {
				return i, nested, nil
			}
		}
	}
	return 0, false, fmt.Errorf("a block that never closes: %s", clip(css[open:]))
}

func splitCSS(text string, separator byte) ([]string, error) {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(text); i++ {
		switch ch := text[i]; {
		case ch == '\\':
			i++
		case ch == '"' || ch == '\'':
			end, err := cssStringEnd(text, i)
			if err != nil {
				return nil, err
			}
			i = end - 1
		case ch == '(' || ch == '[':
			depth++
		case ch == ')' || ch == ']':
			depth--
		case ch == separator && depth == 0:
			parts = append(parts, strings.TrimSpace(text[start:i]))
			start = i + 1
		}
	}
	if depth != 0 {
		return nil, fmt.Errorf("brackets that do not pair: %s", clip(text))
	}
	return append(parts, strings.TrimSpace(text[start:])), nil
}

func cssDeclarations(body string) ([]cssDecl, error) {
	parts, err := splitCSS(body, ';')
	if err != nil {
		return nil, err
	}
	var decls []cssDecl
	for _, part := range parts {
		if name, value, ok := strings.Cut(part, ":"); ok {
			decls = append(decls, cssDecl{name: strings.TrimSpace(name), value: strings.TrimSpace(value)})
		}
	}
	return decls, nil
}

func varTarget(value string) (string, bool) {
	inside, isVar := strings.CutPrefix(value, "var(")
	target, closed := strings.CutSuffix(inside, ")")
	return target, isVar && closed && target != "" && identPrefix(target) == target
}

type taking struct {
	class, attr, value string
	anyValue           bool
}

type selectedElement struct {
	kitClasses     []string
	data           []taking
	hasNegatedData bool
}

type selectorReader struct {
	named         []string
	takes         []taking
	dataSelectors int
}

func readSelector(list string) (named []string, takes []taking, err error) {
	reader := selectorReader{named: nil, takes: nil, dataSelectors: 0}
	subjects, err := reader.subjects(list)
	if err == nil {
		err = reader.keep(subjects)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("the selector %s: %w", clip(list), err)
	}
	return reader.named, reader.takes, nil
}

func (r *selectorReader) subjects(list string) ([]selectedElement, error) {
	selectors, err := splitCSS(list, ',')
	if err != nil {
		return nil, err
	}
	var subjects []selectedElement
	for _, selector := range selectors {
		ways, err := r.subject(selector)
		if err != nil {
			return nil, err
		}
		subjects = append(subjects, ways...)
	}
	return subjects, nil
}

func (r *selectorReader) subject(selector string) ([]selectedElement, error) {
	if selector == "" {
		return nil, errors.New("an empty selector")
	}
	ways := []selectedElement{{kitClasses: nil, data: nil, hasNegatedData: false}}
	for i := 0; i < len(selector); {
		switch ch := selector[i]; {
		case isASCIISpace(ch) || ch == '>' || ch == '+' || ch == '~':
			if err := r.keep(ways); err != nil {
				return nil, err
			}
			ways = []selectedElement{{kitClasses: nil, data: nil, hasNegatedData: false}}
			i++
		case ch == '*':
			i++
		case isASCIILetter(ch):
			i += len(identPrefix(selector[i:]))
		case ch == '.':
			name := cssName(selector[i+1:])
			if name == "" {
				return nil, fmt.Errorf("a . with no class name at %s", clip(selector[i:]))
			}
			if isKitClass(name) {
				r.named = append(r.named, name)
				for w := range ways {
					ways[w].kitClasses = append(ways[w].kitClasses, name)
				}
			}
			i += 1 + len(name)
		case ch == '[':
			end, err := cssGroupEnd(selector, i, ']')
			if err != nil {
				return nil, err
			}
			if inside := strings.TrimSpace(selector[i+1 : end]); strings.HasPrefix(inside, "data-") {
				selected, err := dataSelector(inside)
				if err != nil {
					return nil, err
				}
				r.dataSelectors++
				for w := range ways {
					ways[w].data = append(ways[w].data, selected)
				}
			}
			i = end + 1
		case ch == ':':
			colons := len(selector[i:]) - len(strings.TrimLeft(selector[i:], ":"))
			pseudo := identPrefix(strings.TrimLeft(selector[i:], ":"))
			if pseudo == "" {
				return nil, fmt.Errorf("a : with no name at %s", clip(selector[i:]))
			}
			i += strings.Index(selector[i:], pseudo) + len(pseudo)
			if i == len(selector) || selector[i] != '(' {
				continue
			}
			end, err := cssGroupEnd(selector, i, ')')
			if err != nil {
				return nil, err
			}
			// @external: a pseudo-element's arguments are another tree's elements, which the rule's own element is not (::slotted(.x) is the shadow tree's)
			if colons == 2 {
				i = end + 1
				continue
			}
			ways, err = r.functionalPseudo(ways, pseudo, selector[i+1:end])
			if err != nil {
				return nil, err
			}
			i = end + 1
		default:
			return nil, unread("the form at " + clip(selector[i:]))
		}
	}
	return ways, nil
}

func (r *selectorReader) functionalPseudo(ways []selectedElement, pseudo, arguments string) ([]selectedElement, error) {
	switch pseudo {
	case "is", "where":
		inside, err := r.subjects(arguments)
		if err != nil {
			return nil, err
		}
		joined := make([]selectedElement, 0, len(ways)*len(inside))
		for _, way := range ways {
			for _, alternative := range inside {
				joined = append(joined, selectedElement{
					kitClasses:     slices.Concat(way.kitClasses, alternative.kitClasses),
					data:           slices.Concat(way.data, alternative.data),
					hasNegatedData: way.hasNegatedData || alternative.hasNegatedData,
				})
			}
		}
		return joined, nil
	case "not", "has":
		aside := selectorReader{named: nil, takes: nil, dataSelectors: 0}
		inside, err := aside.subjects(arguments)
		if err != nil {
			return nil, err
		}
		r.named = append(r.named, aside.named...)
		r.dataSelectors += aside.dataSelectors
		if pseudo == "has" {
			// @invariant: a class :has() names is never the element the rule is on, yet the rule tells a value that class takes
			if err := aside.keep(inside); err != nil {
				return nil, err
			}
			r.takes = append(r.takes, aside.takes...)
			return ways, nil
		}
		if aside.dataSelectors > 0 {
			for w := range ways {
				ways[w].hasNegatedData = true
			}
		}
		return ways, nil
	case "lang", "dir", "nth-child", "nth-last-child":
		return ways, nil
	}
	return nil, unread("the pseudo-class :" + pseudo + "()")
}

func (r *selectorReader) keep(ways []selectedElement) error {
	for _, way := range ways {
		if way.hasNegatedData && len(way.kitClasses) > 0 {
			return fmt.Errorf("a data-* selector inside :not() on an element with the class %s", way.kitClasses[0])
		}
		for _, class := range way.kitClasses {
			for _, selected := range way.data {
				selected.class = class
				r.takes = append(r.takes, selected)
			}
		}
	}
	return nil
}

// @external: Tailwind's build unquotes a value, escaping what an unquoted one cannot hold ([data-x="v w"] is built [data-x=v\ w])
func dataSelector(inside string) (taking, error) {
	attr := identPrefix(inside)
	value, hasValue := strings.CutPrefix(inside[len(attr):], "=")
	if inside == attr {
		return taking{attr: attr, anyValue: true}, nil
	}
	plain, read := "", false
	switch {
	case !hasValue || value == "":
	case value[0] == '"' && len(value) >= 2 && strings.IndexAny(value[1:], `"\`) == len(value)-2:
		plain, read = value[1:len(value)-1], true
	case value[0] != '"' && value[0] != '\'' && unescaped(value) != "":
		plain, read = unescaped(value), true
	}
	if !read {
		return taking{}, unread(fmt.Sprintf("the attribute selector [%s]: the checker reads [data-x], [data-x=value] and [data-x=\"value\"] as Tailwind builds them", inside))
	}
	return taking{attr: attr, value: plain}, nil
}

// @invariant: value with each escape dropped, "" where it holds one the checker cannot read: an unquoted space, a quote or a closing escape
func unescaped(value string) string {
	var out strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] == '\\' {
			i++
			if i == len(value) {
				return ""
			}
		} else if strings.ContainsAny(value[i:i+1], `"'`) || isASCIISpace(value[i]) {
			return ""
		}
		out.WriteByte(value[i])
	}
	return out.String()
}

// @invariant: a form css.go has no reading of is refused, never passed over: a rule taken for what it is not would drop a
// class or a value from CheckMarkup in silence
func unread(what string) error {
	return fmt.Errorf("%s, which the checker does not read: write it in a form css.go reads, or teach css.go to read it", what)
}

func cssGroupEnd(text string, open int, closer byte) (int, error) {
	depth := 0
	for i := open; i < len(text); i++ {
		switch ch := text[i]; {
		case ch == '\\':
			i++
		case ch == '"' || ch == '\'':
			end, err := cssStringEnd(text, i)
			if err != nil {
				return 0, err
			}
			i = end - 1
		case ch == text[open]:
			depth++
		case ch == closer:
			depth--
			if depth == 0 {
				return i, nil
			}
		}
	}
	return 0, fmt.Errorf("a %c that never closes: %s", text[open], clip(text[open:]))
}

// @external: Tailwind writes a utility's punctuation escaped (.max-w-\[460px\]); the escape and its byte
// are part of the name, so a name is never cut short into one that looks like the kit's
func cssName(text string) string {
	for i := 0; i < len(text); i++ {
		switch {
		case text[i] == '\\':
			i++
		case !isNameByte(text[i]) && text[i] != '_':
			return text[:i]
		}
	}
	return text
}

func isKitClass(name string) bool {
	return strings.HasPrefix(name, "cui-") && identPrefix(name) == name
}

func identPrefix(text string) string {
	return text[:scanUntil(text, func(ch byte) bool { return !isNameByte(ch) })]
}

func isNameByte(ch byte) bool {
	return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '-'
}

func clip(text string) string {
	const shown = 120
	if len(text) <= shown {
		return text
	}
	return text[:shown] + "…"
}
