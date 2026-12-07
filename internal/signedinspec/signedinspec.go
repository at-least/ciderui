// Package signedinspec defines signed-in reference page probe and token specs; living under internal/ exempts probe literals from ciderui check's exhaustive-field rule.
package signedinspec

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// Probe is one element a spec reads; its JSON (the page's argument, and what the
// probes digest is of) has the members set, in this order.
type Probe struct {
	Name   string
	Shadow string
	Select string
	Text   string
	Nth    int
	Up     int
	Unseen bool
	Pseudo string
	Props  []string
	Box    bool
}

// Tokens names the tokens a spec reads: those beginning with one of Prefixes and
// matching none of Exclude (regular expressions, the page's).
type Tokens struct {
	Prefixes []string
	Exclude  []string
}

// Spec is one page's read: Path (its <app> and <team> filled from ids.json), and
// either Probes (read by the probe reader) or Tokens (read by the tokens reader).
// Wait is the milliseconds after the page's text appears, where the spec waits
// other than WaitMs's default.
type Spec struct {
	Path   string
	Wait   int
	Click  string
	Hover  string
	Probes []Probe
	Tokens *Tokens
}

// WaitMs is the milliseconds waited after the page's text appears: Wait, or 3000
// where the spec names none.
func (s Spec) WaitMs() int {
	if s.Wait == 0 {
		return 3000
	}
	return s.Wait
}

// Refused names, by name and in order, each spec that reads both probes and tokens:
// the readers would read its tokens alone, and nothing would say its probes were
// never read.
func Refused(specs map[string]Spec) error {
	var errs []error
	for _, name := range slices.Sorted(maps.Keys(specs)) {
		if spec := specs[name]; len(spec.Probes) > 0 && spec.Tokens != nil {
			errs = append(errs, fmt.Errorf("%s: a spec reads probes or tokens, not both", name))
		}
	}
	return errors.Join(errs...)
}

// The property lists the specs read, apple.com's specs' own.
var (
	Type = []string{"font-family", "font-size", "line-height", "font-weight", "letter-spacing", "color"}
	Box  = []string{
		"padding-top", "padding-right", "padding-bottom", "padding-left", "margin-top", "margin-bottom",
		"border-top-width", "border-top-style", "border-top-color", "border-bottom-width", "border-bottom-style", "border-bottom-color",
		"border-top-left-radius", "background-color", "box-shadow", "min-width", "min-height", "max-width",
	}
	Link = []string{"text-decoration-line", "text-decoration-color", "text-underline-offset"}
	// Page is the page's own: its text, its ground, how its text is drawn.
	Page = slices.Concat(Type, []string{"background-color", "-webkit-font-smoothing", "font-synthesis", "text-rendering"})
	// Text is a control's text: how it sits, wraps and shows a link.
	Text = []string{"display", "text-align", "white-space", "text-decoration-line", "cursor", "vertical-align", "opacity"}
	// Flex is a flex or grid box's own layout.
	Flex = []string{"display", "flex-direction", "flex-wrap", "align-items", "justify-content", "row-gap", "column-gap"}
)
