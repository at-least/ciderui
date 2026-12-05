// Package pagespec defines live-page probe specs; living under internal/ exempts probe literals from ciderui check's exhaustive-field rule.
package pagespec

import (
	"encoding/json"
	"fmt"
	"slices"
)

type Page struct {
	URL         string `json:"url"`
	Browser     string `json:"browser,omitempty"`
	ColorScheme string `json:"colorScheme,omitempty"`
	Touch       bool   `json:"touch,omitempty"`
	// Widths defaults to [1600 1200 900 390].
	Widths []int `json:"widths,omitempty"`
	Wait   int   `json:"wait,omitempty"`
	// Settle is ms waited after each resize.
	Settle int     `json:"settle,omitempty"`
	Probes []Probe `json:"probes"`
}

// @external: one width inside each of apple.com's bands
var defaultWidths = []int{1600, 1200, 900, 390}

// Resolved returns p with each empty field holding its default: Widths
// [1600 1200 900 390], Browser chromium, Settle 800ms, and each probe's
// Hovered 1500ms and Typed 2500ms. It writes none of p's slices.
func (p Page) Resolved() Page {
	if len(p.Widths) == 0 {
		p.Widths = slices.Clone(defaultWidths)
	}
	if p.Browser == "" {
		p.Browser = "chromium"
	}
	if p.Settle == 0 {
		p.Settle = 800
	}
	p.Probes = slices.Clone(p.Probes)
	for i, probe := range p.Probes {
		if probe.Hovered == 0 {
			probe.Hovered = 1500
		}
		if probe.Typed == 0 {
			probe.Typed = 2500
		}
		p.Probes[i] = probe
	}
	return p
}

type Probe struct {
	Name string `json:"name"`
	// Select supports " >>> " to step into a shadow root.
	Select string `json:"select,omitempty"`
	// Inject appends markup to Into (or body) before Select runs.
	Inject    string   `json:"inject,omitempty"`
	Into      string   `json:"into,omitempty"`
	StateOn   string   `json:"stateOn,omitempty"`
	Frame     string   `json:"frame,omitempty"`
	Pseudo    string   `json:"pseudo,omitempty"`
	Props     []string `json:"props,omitempty"`
	Vars      []string `json:"vars,omitempty"`
	Image     []string `json:"image,omitempty"`
	Keyframes bool     `json:"keyframes,omitempty"`
	// Sections is [section, attribute, row]: each section's attribute and row count.
	Sections []string `json:"sections,omitempty"`
	Matches  []string `json:"matches,omitempty"`
	Box      bool     `json:"box,omitempty"`
	Position bool     `json:"position,omitempty"`
	// States forces pseudo-classes one at a time; "focus+focus-visible" forces both.
	States  []string `json:"states,omitempty"`
	Scroll  int      `json:"scroll,omitempty"`
	Blur    bool     `json:"blur,omitempty"`
	Set     []Set    `json:"set,omitempty"`
	Hover   string   `json:"hover,omitempty"`
	HoverAt Point    `json:"-"`
	// Hovered is ms waited after hover.
	Hovered int      `json:"hovered,omitempty"`
	Pointer Point    `json:"-"`
	Tap     string   `json:"tap,omitempty"`
	Type    []string `json:"type,omitempty"`
	// Typed is ms waited after typing.
	Typed   int    `json:"typed,omitempty"`
	Click   string `json:"click,omitempty"`
	ClickAt Point  `json:"-"`
	// Clicked is ms waited after click; 0 defaults to two frames and 900ms.
	Clicked    int    `json:"clicked,omitempty"`
	Animations string `json:"animations,omitempty"`
	Widths     []int  `json:"widths,omitempty"`
}

type Point func(width int) [2]float64

func At(x, y float64) Point { return func(int) [2]float64 { return [2]float64{x, y} } }

type setKind string

const (
	setAttr     setKind = "attr"
	setNoAttr   setKind = "noAttr"
	setValue    setKind = "value"
	setAddClass setKind = "addClass"
)

type Set struct {
	kind     setKind
	selector string
	name     string
	value    string
}

func Attr(selector, name, value string) Set {
	return Set{kind: setAttr, selector: selector, name: name, value: value}
}

func NoAttr(selector, name string) Set {
	return Set{kind: setNoAttr, selector: selector, name: name}
}

func SetValue(selector, value string) Set {
	return Set{kind: setValue, selector: selector, value: value}
}

func AddClass(selector, class string) Set {
	return Set{kind: setAddClass, selector: selector, value: class}
}

type setJSON struct {
	Kind     setKind `json:"kind"`
	Selector string  `json:"selector"`
	Name     string  `json:"name,omitempty"`
	Value    *string `json:"value,omitempty"`
}

func (s Set) MarshalJSON() ([]byte, error) {
	wire := setJSON{
		Kind:     s.kind,
		Selector: s.selector,
	}
	switch s.kind {
	case setAttr:
		wire.Name = s.name
		wire.Value = &s.value
	case setNoAttr:
		wire.Name = s.name
	case setValue, setAddClass:
		wire.Value = &s.value
	default:
		return nil, fmt.Errorf("pagespec: unknown Set kind %q", s.kind)
	}
	return json.Marshal(wire)
}
