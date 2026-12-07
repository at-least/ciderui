// Package report formats offline probe summaries and cross-width diffs over apple.com records.
package report

import (
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/reference"
)

// JavaScript's \s: the ASCII spaces and Unicode's, which Go's \s leaves out
var space = regexp.MustCompile(`[\t\n\v\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]+`)

// Lines is the report of the page: its header, then each probe whose name begins with prefix, its head and a
// line per value that is read across the widths. A prefix no probe's name begins with is an error.
func Lines(page reference.Page, prefix string) ([]string, error) {
	var names []string
	for _, width := range page.Widths {
		for _, probe := range width.Probes {
			if strings.HasPrefix(probe.Name, prefix) && !slices.Contains(names, probe.Name) {
				names = append(names, probe.Name)
			}
		}
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("%s: no probe's name begins with %q", page.Name, prefix)
	}
	lines := []string{fmt.Sprintf("%s: %s %s %s", page.Name, page.FinalURL, page.Browser, page.Date)}
	for _, name := range names {
		lines = append(lines, "")
		if readsAsTypeNone(page, name) {
			lines = append(lines, fmt.Sprintf("%s  NOT DEFINED HERE: reads as type.none at every width", name))
			continue
		}
		head := "null"
		if probe, read := probeAt(page.Widths[0], name); read {
			head = probe.HTML
		}
		lines = append(lines, fmt.Sprintf("%s  %s", name, utf16Prefix(space.ReplaceAllString(head, " "), 150)))
		for _, key := range valueKeys(page, name) {
			line, err := valueLine(page, name, key)
			if err != nil {
				return nil, err
			}
			lines = append(lines, fmt.Sprintf("  %-28s %s", key, line))
		}
	}
	return lines, nil
}

// probeAt is the probe of the width that is named, read where the page had
// something where it was looked for
func probeAt(width reference.Width, name string) (reference.Probe, bool) {
	for _, probe := range width.Probes {
		if probe.Name == name && !probe.Missing {
			return probe, true
		}
	}
	return reference.Probe{}, false
}

// a typography class that reads as the unclassed paragraph at every width is
// one the page does not define
func readsAsTypeNone(page reference.Page, name string) bool {
	if !strings.HasPrefix(name, "type.") || name == "type.none" {
		return false
	}
	for _, width := range page.Widths {
		none, noneRead := probeAt(width, "type.none")
		mine, mineRead := probeAt(width, name)
		if !noneRead || !mineRead || !slices.EqualFunc(mine.Styles, none.Styles, sameStyle) {
			return false
		}
	}
	return true
}

func sameStyle(left, right reference.Style) bool {
	return left.Name == right.Name && styleValue(left) == styleValue(right)
}

// valueKeys is each value of the probe the report reads, in the order the widths
// name them: its styles, its box, and a state's value only where it differs
// from rest, and never its transition (the harness turns transitions off
// while it forces a state)
func valueKeys(page reference.Page, name string) []string {
	var keys []string
	add := func(key string) {
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	for _, width := range page.Widths {
		probe, read := probeAt(width, name)
		if !read {
			continue
		}
		for _, style := range probe.Styles {
			add(style.Name)
		}
		if probe.Box != nil {
			add("box.width")
			add("box.height")
		}
		for _, state := range probe.States {
			for _, style := range state.Styles {
				if strings.HasPrefix(style.Name, "transition") {
					continue
				}
				for _, other := range page.Widths {
					otherProbe, otherRead := probeAt(other, name)
					if !otherRead {
						continue
					}
					if differs(stateStyles(otherProbe, state.Name), otherProbe.Styles, style.Name) {
						add(":" + state.Name + " " + style.Name)
						break
					}
				}
			}
		}
	}
	return keys
}

// valueLine is the line for one value of the probe: what each width read, or `all` where each read the same
func valueLine(page reference.Page, name, key string) (string, error) {
	values := make([]string, len(page.Widths))
	for i, width := range page.Widths {
		probe, read := probeAt(width, name)
		switch {
		case !read:
			values[i] = "null"
		case strings.HasPrefix(key, "box."):
			if probe.Box == nil {
				return "", fmt.Errorf("%s at %d: no box to read %s", name, width.Width, key)
			}
			if key == "box.width" {
				values[i] = toFixed3(probe.Box.Width)
			} else {
				values[i] = toFixed3(probe.Box.Height)
			}
		case strings.HasPrefix(key, ":"):
			state, prop, _ := strings.Cut(key[1:], " ")
			values[i] = styleOr(stateStyles(probe, state), prop, "-")
		default:
			values[i] = styleOr(probe.Styles, key, "undefined")
		}
	}
	same := true
	for _, value := range values[1:] {
		same = same && value == values[0]
	}
	if same {
		return "all " + values[0], nil
	}
	var parts []string
	for i, width := range page.Widths {
		parts = append(parts, strconv.Itoa(width.Width)+":"+values[i])
	}
	return strings.Join(parts, "  "), nil
}

// the styles of the probe's state named state; none where it has no such state
func stateStyles(probe reference.Probe, state string) []reference.Style {
	for _, forced := range probe.States {
		if forced.Name == state {
			return forced.Styles
		}
	}
	return nil
}

// the value the styles hold for prop, or absent where they hold none
func styleOr(styles []reference.Style, prop, absent string) string {
	for _, style := range styles {
		if style.Name == prop {
			return styleValue(style)
		}
	}
	return absent
}

// a style's value as the Node report printed it: its text, or what an image draws
func styleValue(style reference.Style) string {
	if style.Image == nil {
		return style.Text
	}
	shapes := ojson.Array{}
	for _, shape := range style.Image.Shapes {
		shapes = append(shapes, ojson.Object{{Key: "shape", Value: ojson.String(shape.Shape)}, {Key: "fill", Value: ojson.String(shape.Fill)}, {Key: "stroke", Value: ojson.String(shape.Stroke)}})
	}
	return string(ojson.MarshalCompact(ojson.Object{{Key: "viewBox", Value: ojson.String(style.Image.ViewBox)}, {Key: "shapes", Value: shapes}}))
}

// JavaScript's left !== right on the value each styles holds for prop, either undefined where none is
// named: an image, an object, is never === another
func differs(left, right []reference.Style, prop string) bool {
	leftStyle, leftRead := styleNamed(left, prop)
	rightStyle, rightRead := styleNamed(right, prop)
	if leftRead != rightRead {
		return true
	}
	return leftStyle.Image != nil || rightStyle.Image != nil || leftStyle.Text != rightStyle.Text
}

func styleNamed(styles []reference.Style, prop string) (reference.Style, bool) {
	for _, style := range styles {
		if style.Name == prop {
			return style, true
		}
	}
	return reference.Style{}, false
}

// String(+x.toFixed(3)): the integer nearest x·1000, a tie the larger in
// magnitude (Go's FormatFloat rounds a tie to even), then the shortest number
func toFixed3(x float64) string {
	rat := new(big.Rat).SetFloat64(x)
	negative := rat.Sign() < 0
	rat.Abs(rat)
	rat.Mul(rat, big.NewRat(1000, 1))
	rat.Add(rat, big.NewRat(1, 2))
	rounded := new(big.Int).Quo(rat.Num(), rat.Denom())
	roundedFloat, _ := new(big.Rat).SetFrac(rounded, big.NewInt(1000)).Float64()
	if negative {
		roundedFloat = -roundedFloat
	}
	return string(ojson.Float(roundedFloat))
}

// String.prototype.slice's prefix: maxUnits UTF-16 code units, not runes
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
