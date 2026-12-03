package pages

import (
	"fmt"
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// @invariant: The property lists the page specs read. A list built from others is
// slices.Concat's fresh slice, never an append onto a shared one.
var (
	typeProps   = []string{"font-family", "font-size", "line-height", "font-weight", "letter-spacing", "color"}
	boxProps    = []string{"padding-top", "padding-right", "padding-bottom", "padding-left", "margin-top", "margin-bottom", "border-top-width", "border-top-style", "border-top-color", "border-bottom-width", "border-bottom-style", "border-bottom-color", "border-top-left-radius", "background-color", "box-shadow", "min-width", "min-height", "max-width"}
	motionProps = []string{"transition-property", "transition-duration", "transition-timing-function"}
	blurProps   = []string{"backdrop-filter", "-webkit-backdrop-filter"}
	linkProps   = []string{"text-decoration-line", "text-decoration-color", "text-underline-offset"}
	focusProps  = []string{"outline-style", "outline-color", "outline-width", "outline-offset"}
	// @invariant: the page's own: its text, its ground, how its text is drawn
	pageProps = slices.Concat(typeProps, []string{"background-color", "-webkit-font-smoothing", "font-synthesis", "text-rendering"})
	// @invariant: a control's text: how it sits, wraps and shows a link
	textProps = []string{"display", "text-align", "white-space", "text-decoration-line", "cursor", "vertical-align", "opacity"}
	// @invariant: a flex or grid box's own layout
	flexProps      = []string{"display", "flex-direction", "flex-wrap", "align-items", "justify-content", "row-gap", "column-gap"}
	animationProps = []string{"animation-name", "animation-duration", "animation-delay", "animation-timing-function", "animation-fill-mode", "animation-iteration-count"}
)

// @invariant: a spec read again on a touch screen (`touch`): its probes of these names,
// in its order (a probe that clicks is named with the ones after it), each
// with states forcing these alone.
func touched(spec pagespec.Page, names []string, states []string) pagespec.Page {
	if len(states) == 0 {
		panic(fmt.Sprintf("touched(%s): empty states", spec.URL))
	}
	var probes []pagespec.Probe
	for _, probe := range spec.Probes {
		if !slices.Contains(names, probe.Name) {
			continue
		}
		if len(probe.States) > 0 {
			kept := []string{}
			for _, state := range probe.States {
				if slices.Contains(states, state) {
					kept = append(kept, state)
				}
			}
			probe.States = kept
		}
		probes = append(probes, probe)
	}
	var missing []string
	for _, name := range names {
		if !slices.ContainsFunc(probes, func(probe pagespec.Probe) bool { return probe.Name == name }) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		panic(fmt.Sprintf("no probe %v in %s's spec", missing, spec.URL))
	}
	spec.Touch = true
	spec.Probes = probes
	return spec
}

// @invariant: the probes of these names, in the probes' order, not the names'
// (probes.filter(p => names.includes(p.name)))
func pick(probes []pagespec.Probe, names ...string) []pagespec.Probe {
	var out []pagespec.Probe
	for _, probe := range probes {
		if slices.Contains(names, probe.Name) {
			out = append(out, probe)
		}
	}
	var missing []string
	for _, name := range names {
		if !slices.ContainsFunc(out, func(probe pagespec.Probe) bool { return probe.Name == name }) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		panic(fmt.Sprintf("pick: no probe %v", missing))
	}
	return out
}
