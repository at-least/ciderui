package reference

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
