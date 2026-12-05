// Package report formats offline probe summaries and cross-width diffs over apple.com records.
package report

import (
	"fmt"
	"io"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/reference"
	"github.com/at-least/ciderui/internal/refgen"
)

// @external: JavaScript's \s: the ASCII spaces and Unicode's, which Go's \s leaves out
var space = regexp.MustCompile(`[\t\n\v\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]+`)

// @invariant: a value as the Node report printed it: a string as itself, undefined and an
// object as JavaScript's template literal writes them, an object never === another
type shown struct {
	text   string
	object bool
}

var undefined = shown{text: "undefined", object: false}

// Run writes to out, for the page name, each probe whose name begins with prefix: its values
// across the widths of its record.
func Run(out io.Writer, pages map[string]reference.Page, name, prefix string) error {
	page, ok := pages[name]
	if !ok {
		return fmt.Errorf("results/ holds no record %s", name)
	}
	record := refgen.PageJSON(page)
	widthsObj, ok := record.Get("widths").(ojson.Object)
	if !ok {
		return fmt.Errorf("%s: widths gave %T", name, record.Get("widths"))
	}
	var widths []string
	byWidth := map[string]ojson.Object{}
	for _, member := range widthsObj {
		widthObj, isObj := member.Value.(ojson.Object)
		if !isObj {
			return fmt.Errorf("%s: width %s gave %T", name, member.Key, member.Value)
		}
		widths = append(widths, member.Key)
		byWidth[member.Key] = widthObj
	}
	if _, err := fmt.Fprintf(out, "%s: %s %s %s\n", name, page.FinalURL, page.Browser, page.Date); err != nil {
		return err
	}
	var probes []string
	seen := map[string]bool{}
	for _, width := range widths {
		for _, member := range byWidth[width] {
			if !seen[member.Key] && strings.HasPrefix(member.Key, prefix) {
				seen[member.Key] = true
				probes = append(probes, member.Key)
			}
		}
	}
	entry := func(width, probeName string) (ojson.Object, bool) {
		obj, isObj := byWidth[width].Get(probeName).(ojson.Object)
		return obj, isObj
	}
	// @external: a typography class that reads as the unclassed paragraph at every width is
	// one the page does not define
	control := func(probeName string) bool {
		if !strings.HasPrefix(probeName, "type.") || probeName == "type.none" {
			return false
		}
		for _, width := range widths {
			none, measured := entry(width, "type.none")
			if !measured {
				return false
			}
			mine, measured := entry(width, probeName)
			if !measured || compact(mine.Get("styles")) != compact(none.Get("styles")) {
				return false
			}
		}
		return true
	}
	for _, probeName := range probes {
		if control(probeName) {
			if _, err := fmt.Fprintf(out, "\n%s  NOT DEFINED HERE: reads as type.none at every width\n", probeName); err != nil {
				return err
			}
			continue
		}
		head := "null"
		if first, measured := entry(widths[0], probeName); measured {
			if html, ok := first.Get("html").(ojson.String); ok {
				head = string(html)
			}
		}
		if _, err := fmt.Fprintf(out, "\n%s  %s\n", probeName, utf16Prefix(space.ReplaceAllString(head, " "), 150)); err != nil {
			return err
		}
		var keys []string
		has := map[string]bool{}
		add := func(key string) {
			if !has[key] {
				has[key] = true
				keys = append(keys, key)
			}
		}
		for _, width := range widths {
			probe, measured := entry(width, probeName)
			if !measured {
				continue
			}
			styles, _ := probe.Get("styles").(ojson.Object)
			for _, member := range styles {
				add(member.Key)
			}
			if probe.Get("box") != nil {
				add("box.width")
				add("box.height")
			}
			// @external: a state's value only where it differs from rest, and never its transition
			// (the harness turns transitions off while it forces a state)
			states, _ := probe.Get("states").(ojson.Object)
			for _, stateMember := range states {
				stateStyles, _ := stateMember.Value.(ojson.Object)
				for _, propMember := range stateStyles {
					propKey := propMember.Key
					if strings.HasPrefix(propKey, "transition") {
						continue
					}
					for _, otherWidth := range widths {
						other, otherMeasured := entry(otherWidth, probeName)
						if !otherMeasured {
							continue
						}
						otherStates, _ := other.Get("states").(ojson.Object)
						otherStateStyles, _ := otherStates.Get(stateMember.Key).(ojson.Object)
						otherBaseStyles, _ := other.Get("styles").(ojson.Object)
						if strictlyDiffer(otherStateStyles.Get(propKey), otherBaseStyles.Get(propKey)) {
							add(":" + stateMember.Key + " " + propKey)
							break
						}
					}
				}
			}
		}
		for _, key := range keys {
			vals := make([]shown, len(widths))
			for i, width := range widths {
				probe, measured := entry(width, probeName)
				switch {
				case !measured:
					vals[i] = shown{text: "null", object: false}
				case strings.HasPrefix(key, "box."):
					box, ok := probe.Get("box").(ojson.Object)
					if !ok {
						return fmt.Errorf("%s at %s: no box to read %s", probeName, width, key)
					}
					number, ok := box.Get(key[4:]).(ojson.Number)
					if !ok {
						return fmt.Errorf("%s at %s: %s is no number", probeName, width, key)
					}
					formatted, err := toFixed3(string(number))
					if err != nil {
						return err
					}
					vals[i] = shown{text: formatted, object: false}
				case strings.HasPrefix(key, ":"):
					state, prop, _ := strings.Cut(key[1:], " ")
					states, _ := probe.Get("states").(ojson.Object)
					stateStyles, _ := states.Get(state).(ojson.Object)
					vals[i] = templatedOr(stateStyles.Get(prop), "-")
				default:
					styles, _ := probe.Get("styles").(ojson.Object)
					// @invariant: a picture read as what it draws (`image`) prints as that
					switch styleVal := styles.Get(key).(type) {
					case nil:
						vals[i] = undefined
					case ojson.Object, ojson.Array, ojson.Null:
						vals[i] = shown{text: compact(styleVal), object: false}
					default:
						vals[i] = templated(styleVal)
					}
				}
			}
			same := true
			for i, val := range vals {
				if i > 0 && (val.object || vals[0].object || val.text != vals[0].text) {
					same = false
				}
			}
			line := ""
			if same {
				line = "all " + vals[0].text
			} else {
				parts := make([]string, 0, len(widths))
				for i, width := range widths {
					parts = append(parts, width+":"+vals[i].text)
				}
				line = strings.Join(parts, "  ")
			}
			if _, err := fmt.Fprintf(out, "  %-28s %s\n", key, line); err != nil {
				return err
			}
		}
	}
	return nil
}

func templated(val ojson.Value) shown {
	switch typed := val.(type) {
	case nil:
		return undefined
	case ojson.Null:
		return shown{text: "null", object: false}
	case ojson.String:
		return shown{text: string(typed), object: false}
	case ojson.Number:
		return shown{text: string(typed), object: false}
	case ojson.Bool:
		return shown{text: strconv.FormatBool(bool(typed)), object: false}
	}
	return shown{text: "[object Object]", object: true}
}

func templatedOr(val ojson.Value, fallback string) shown {
	switch val.(type) {
	case nil, ojson.Null:
		return shown{text: fallback, object: false}
	default:
		return templated(val)
	}
}

// @invariant: JavaScript's left !== right on two parsed JSON values: an object or array
// is never === another
func strictlyDiffer(left, right ojson.Value) bool {
	switch leftVal := left.(type) {
	case nil:
		return right != nil
	case ojson.Null:
		_, same := right.(ojson.Null)
		return !same
	case ojson.String:
		rightVal, ok := right.(ojson.String)
		return !ok || leftVal != rightVal
	case ojson.Bool:
		rightVal, ok := right.(ojson.Bool)
		return !ok || leftVal != rightVal
	case ojson.Number:
		rightVal, ok := right.(ojson.Number)
		if !ok {
			return true
		}
		leftFloat, leftErr := strconv.ParseFloat(string(leftVal), 64)
		rightFloat, rightErr := strconv.ParseFloat(string(rightVal), 64)
		return leftErr != nil || rightErr != nil || leftFloat != rightFloat
	}
	return true
}

// @external: String(+x.toFixed(3)): the integer nearest x·1000, a tie the larger in
// magnitude (Go's FormatFloat rounds a tie to even), then the shortest number
func toFixed3(literal string) (string, error) {
	parsed, err := strconv.ParseFloat(literal, 64)
	if err != nil {
		return "", err
	}
	rat := new(big.Rat).SetFloat64(parsed)
	negative := rat.Sign() < 0
	rat.Abs(rat)
	rat.Mul(rat, big.NewRat(1000, 1))
	rat.Add(rat, big.NewRat(1, 2))
	rounded := new(big.Int).Quo(rat.Num(), rat.Denom())
	roundedFloat, _ := new(big.Rat).SetFrac(rounded, big.NewInt(1000)).Float64()
	if negative {
		roundedFloat = -roundedFloat
	}
	return string(ojson.Float(roundedFloat)), nil
}

// @external: String.prototype.slice's prefix: maxUnits UTF-16 code units, not runes
func utf16Prefix(text string, maxUnits int) string {
	units := 0
	for i, r := range text {
		units += len(utf16.Encode([]rune{r}))
		if units > maxUnits {
			return text[:i]
		}
	}
	return text
}

func compact(val ojson.Value) string {
	if val == nil {
		return "undefined"
	}
	return string(ojson.MarshalCompact(val))
}
