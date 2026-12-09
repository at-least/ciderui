// Package pagespec lives under internal/, which exempts probe literals from ciderui check's exhaustive-field rule.
package pagespec

import (
	"encoding/json"
	"fmt"
	"slices"
)

type Page struct {
	URL         string
	Browser     string
	ColorScheme string
	Touch       bool
	Widths      []int
	// Wait is ms waited once the page loads; 0 waits no time.
	Wait int
	// Settle is waited after each resize; unnamed, 800 ms.
	Settle Wait
	Probes []Probe
}

// one width inside each of apple.com's bands
var defaultWidths = []int{1600, 1200, 900, 390}

// Resolved is a Page with each default written in, what a reading reads: no wait in it is left unnamed.
type Resolved struct {
	URL         string
	Browser     string
	ColorScheme string
	Touch       bool
	Widths      []int
	// Wait is ms waited once the page loads.
	Wait int
	// Settle is ms waited after each resize.
	Settle int
	Probes []ResolvedProbe
}

// ResolvedProbe is a Probe with its waits in ms; its JSON is the Probe's, as the page reads it.
type ResolvedProbe struct {
	Probe
	// Hovered is ms waited after hover, Typed after typing.
	Hovered int `json:"-"`
	Typed   int `json:"-"`
}

func (p Page) Resolved() Resolved {
	widths := p.Widths
	if len(widths) == 0 {
		widths = slices.Clone(defaultWidths)
	}
	browser := p.Browser
	if browser == "" {
		browser = "chromium"
	}
	probes := make([]ResolvedProbe, len(p.Probes))
	for i, probe := range p.Probes {
		probes[i] = ResolvedProbe{Probe: probe, Hovered: probe.Hovered.or(1500), Typed: probe.Typed.or(2500)}
	}
	return Resolved{
		URL:         p.URL,
		Browser:     browser,
		ColorScheme: p.ColorScheme,
		Touch:       p.Touch,
		Widths:      widths,
		Wait:        p.Wait,
		Settle:      p.Settle.or(800),
		Probes:      probes,
	}
}

type Probe struct {
	Name string `json:"name"`
	// Select supports " >>> " to step into a shadow root.
	Select string `json:"select,omitempty"`
	// Inject appends markup to Into (or body) before Select runs.
	Inject    string   `json:"inject,omitempty"`
	Into      string   `json:"into,omitempty"`
	StateOn   string   `json:"stateOn,omitempty"`
	Frame     string   `json:"-"`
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
	States  []string `json:"-"`
	Scroll  int      `json:"scroll,omitempty"`
	Blur    bool     `json:"blur,omitempty"`
	Set     []Set    `json:"set,omitempty"`
	Hover   string   `json:"-"`
	HoverAt Point    `json:"-"`
	// Hovered is waited after hover; unnamed, 1500 ms.
	Hovered Wait     `json:"-"`
	Pointer Point    `json:"-"`
	Tap     string   `json:"-"`
	Type    []string `json:"-"`
	// Typed is waited after typing; unnamed, 2500 ms.
	Typed   Wait   `json:"-"`
	Click   string `json:"-"`
	ClickAt Point  `json:"-"`
	// AfterClick is waited after a click; unnamed, the page settles instead.
	AfterClick Wait   `json:"-"`
	Animations string `json:"-"`
	Widths     []int  `json:"-"`
}

// Wait is a wait a page names, or the zero value for the field's default: For(0) waits no time.
type Wait struct {
	ms    int
	named bool
}

func For(ms int) Wait { return Wait{ms: ms, named: true} }

// Settles reports whether the wait was left unnamed, which after a click means the page settles instead.
func (w Wait) Settles() bool { return !w.named }

func (w Wait) Ms() int { return w.ms }

// or is the wait's ms, or ms where it was left unnamed
func (w Wait) or(ms int) int {
	if w.named {
		return w.ms
	}
	return ms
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
