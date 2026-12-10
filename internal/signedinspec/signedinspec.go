// Package signedinspec lives under internal/, which exempts probe literals from ciderui check's exhaustive-field rule.
package signedinspec

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// Probe's JSON is the page's probe reader's argument and what a probes record's probesDigest is of: a changed tag,
// or a field moved, fails every stored record's check.
type Probe struct {
	Name   string   `json:"name"`
	Shadow string   `json:"shadow,omitempty"`
	Select string   `json:"select"`
	Text   string   `json:"text,omitempty"`
	Nth    int      `json:"nth,omitempty"`
	Up     int      `json:"up,omitempty"`
	Unseen bool     `json:"unseen,omitempty"`
	Pseudo string   `json:"pseudo,omitempty"`
	Props  []string `json:"props"`
	Box    bool     `json:"box,omitempty"`
}

// Exclude holds regular expressions, the page's.
type Tokens struct {
	Prefixes []string `json:"prefixes"`
	Exclude  []string `json:"exclude"`
}

// Path's <app> and <team> are filled from ids.json. A spec reads Probes or Tokens, exactly one, and names Width, its
// window's width in CSS pixels, read at 2 device pixels (Refused).
type Spec struct {
	Path   string
	Width  int
	Click  string
	Hover  string
	Probes []Probe
	Tokens *Tokens
}

// Refused names each spec that does not read exactly one of probes and tokens: of a spec reading both the readers
// would read the tokens alone, and nothing would say its probes were never read; a spec reading neither would pass
// its check having read nothing.
func Refused(specs map[string]Spec) error {
	var errs []error
	for _, name := range slices.Sorted(maps.Keys(specs)) {
		switch spec := specs[name]; {
		case len(spec.Probes) > 0 && spec.Tokens != nil:
			errs = append(errs, fmt.Errorf("%s: a spec reads probes or tokens, not both", name))
		case len(spec.Probes) == 0 && spec.Tokens == nil:
			errs = append(errs, fmt.Errorf("%s: a spec reads probes or tokens, not neither", name))
		}
		if specs[name].Width <= 0 {
			errs = append(errs, fmt.Errorf("%s: a spec names the width of the window it reads in (Width: 1920 a desktop's)", name))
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
	Page = slices.Concat(Type, []string{"background-color", "-webkit-font-smoothing", "font-synthesis", "text-rendering"})
	Text = []string{"display", "text-align", "white-space", "text-decoration-line", "cursor", "vertical-align", "opacity"}
	Flex = []string{"display", "flex-direction", "flex-wrap", "align-items", "justify-content", "row-gap", "column-gap"}
)
