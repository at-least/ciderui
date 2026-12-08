package pages

import (
	"github.com/at-least/ciderui/internal/pagespec"
)

// One key at a time (`type`), nothing sent: "i" (one character: the quick links), "p" (its service asked: one
// section), "h" (two sections), "o"; Backspace back to the field empty; "x" and "q" (two characters no name
// of its starts with); the clear button. An animation first seen within 20ms of the key is still held from a
// step before, a filled one staying among the document's. At 1600px alone: the rules of this motion have no
// width of their own (globalheader.css), its slide's distance aside. Read only.
func searchTyped() pagespec.Page {
	FLY := "#globalnav-submenu-search"
	STEPS := []pagespec.Probe{
		{Name: "i", Type: []string{"i"}},
		{Name: "ip", Type: []string{"p"}},
		{Name: "iph", Type: []string{"h"}},
		{Name: "ipho", Type: []string{"o"}},
		{Name: "iph.back", Type: []string{"Backspace"}},
		{Name: "ip.back", Type: []string{"Backspace"}},
		{Name: "i.back", Type: []string{"Backspace"}},
		{Name: "empty", Type: []string{"Backspace"}},
		{Name: "x", Type: []string{"x"}},
		{Name: "xq", Type: []string{"q"}},
		{Name: "cleared", Click: FLY + " .globalnav-searchfield-reset", Pointer: pagespec.At(200, 430)},
	}
	page := search()
	page.Widths = []int{1600}
	probes := pick(page.Probes, "nav")
	for _, act := range STEPS {
		name := act.Name
		step := act
		step.Animations, step.Select, step.Props = "#globalnav", "#globalnav .globalnav-search", []string{"display"}
		probes = append(probes, step,
			pagespec.Probe{Name: name + ".flyout", Select: FLY, Props: []string{"height"}, Vars: []string{"--r-globalnav-flyout-height", "--r-globalnav-suggested-links-height"}, Box: true},
			pagespec.Probe{Name: name + ".results", Select: FLY + " .globalnav-searchresults", Props: []string{"height"}, Sections: []string{".globalnav-searchresults-container", "data-analytics-region", ".globalnav-searchresults-list-item"}, Box: true},
		)
		// no row to read where nothing may be suggested
		if name != "xq" {
			probes = append(probes, pagespec.Probe{Name: name + ".row", Select: FLY + " .globalnav-searchresults-current .globalnav-searchresults-list-item", Props: []string{"opacity", "transform", "animation-name"}, Keyframes: true})
		}
	}
	page.Probes = probes
	return page
}
