package pages

import "github.com/at-least/ciderui/internal/pagespec"

// Tapped by the DevTools protocol's touch events (`tap`), not a forced :hover: what the tap leaves hovered is
// held against bag-accordion:compact.open (opened by a click, the pointer gone: #86868b) and
// compact.icon-hover (its button's hover forced: #6e6e73). Read only.
func tapBag() pagespec.Page {
	OUTER := ".rc-accordion-item > h2 .rc-accordion-button"
	FIRST := ".rc-accordion-compact > .rc-accordion-item:first-child"

	return pagespec.Page{
		URL:    bagAccordion().URL,
		Wait:   bagAccordion().Wait,
		Touch:  true,
		Widths: []int{390},
		Probes: []pagespec.Probe{
			{Name: "accordion", Tap: OUTER, Select: OUTER, Props: []string{"cursor"}, Matches: []string{":hover", ":focus-visible"}},
			{Name: "compact", Tap: FIRST + " .rc-accordion-button", Select: FIRST + " .rc-accordion-button", Props: []string{"cursor"}, Matches: []string{":hover", ":active", ":focus", ":focus-visible"}},
			{Name: "compact.icon", Select: FIRST + " .rc-accordion-chevrondown", Props: []string{"color"}},
			{Name: "compact.panel", Select: FIRST + " > div", Props: []string{"height"}, Box: true},
		},
	}
}
