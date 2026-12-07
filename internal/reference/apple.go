package reference

import (
	"fmt"
)

// Page holds measured apple.com probe results from reference/apple.com/results/<Name>.go.
type Page struct {
	Name, URL, FinalURL, Browser, Date string
	Widths                             []Width
}

type Width struct {
	Width  int
	Probes []Probe
}

type Probe struct {
	Name       string
	Missing    bool
	HTML       string
	Styles     []Style
	States     []State
	Box        *Box
	Keyframes  []Keyframes
	Animations []Animation
	Matches    []Match
	Sections   []Section
}

type Style struct {
	Name, Text string
	Image      *Image
}

type Image struct {
	ViewBox string
	Shapes  []Shape
}

type Shape struct {
	Shape, Fill, Stroke string
}

type State struct {
	Name   string
	Styles []Style
}

type Box struct {
	Width, Height float64
	At            *Position
}

type Position struct {
	Top, Left float64
}

type Keyframes struct {
	Name   string
	Frames []Keyframe
}

type Keyframe struct {
	At, Style string
}

type Animation struct {
	Kind, What, On   string
	Duration, Delay  float64
	Easing, From, To string
	Observed         *Observed
}

type Observed struct {
	Direction string
	Seen      int
}

type Match struct {
	Selector string
	Matches  bool
}

type Section struct {
	Name string
	Rows int
}

func (p Page) probe(name string, width int) (Probe, error) {
	for _, w := range p.Widths {
		if w.Width != width {
			continue
		}
		for _, pr := range w.Probes {
			if pr.Name == name {
				return pr, nil
			}
		}
		return Probe{}, fmt.Errorf("reference %s:%s has nothing at %dpx", p.Name, name, width)
	}
	return Probe{}, fmt.Errorf("reference %s has no width %d", p.Name, width)
}

// Value is apple.com's measured value of prop on the page's probe at width, at rest.
func (p Page) Value(name string, width int, prop string) (string, error) {
	return p.value(name, width, prop, "")
}

// StateValue is apple.com's measured value of prop on the page's probe at width with state
// forced. A box is recorded at rest only, so a box property is an error here.
func (p Page) StateValue(name string, width int, state, prop string) (string, error) {
	return p.value(name, width, prop, state)
}

func (p Page) value(name string, width int, prop, state string) (string, error) {
	found, err := p.probe(name, width)
	if err != nil {
		return "", err
	}
	// the probe recorded the box at rest only
	switch prop {
	case "box-height", "box-width", "box-top", "box-left", "box-right":
		s := ""
		if state != "" {
			s = state + " "
		}
		none := fmt.Errorf("reference %s:%s has no %s%s at %dpx", p.Name, name, s, prop, width)
		if state != "" || found.Box == nil {
			return "", none
		}
		box := found.Box
		switch prop {
		case "box-height":
			return px(box.Height), nil
		case "box-width":
			return px(box.Width), nil
		}
		if box.At == nil {
			return "", none
		}
		switch prop {
		case "box-top":
			return px(box.At.Top), nil
		case "box-left":
			return px(box.At.Left), nil
		}
		return px(box.At.Left + box.Width), nil
	}
	styles := found.Styles
	where := ""
	if state != "" {
		styles = nil
		where = ":" + state
		for _, st := range found.States {
			if st.Name == state {
				styles = st.Styles
			}
		}
	}
	for _, st := range styles {
		if st.Name != prop {
			continue
		}
		if st.Image != nil {
			return "", fmt.Errorf("reference %s:%s%s's %s at %dpx is a picture, not text", p.Name, name, where, prop, width)
		}
		return st.Text, nil
	}
	return "", fmt.Errorf("reference %s:%s%s has no %s at %dpx", p.Name, name, where, prop, width)
}
