package pages

import "github.com/at-least/ciderui/internal/pagespec"

// apple.com's stylesheet sets user-select: none on #globalnav and on #globalnav .globalnav-list
// (globalheader.css), nowhere else in the nav, its search's field not excepted: read as each element computes
// it. At 1600px "ma" is typed into the field (nothing sent): its placeholder is gone if the field took the
// keys.
func navSelect() pagespec.Page {
	userSelect := []string{"user-select"}
	field := "#globalnav-submenu-search .globalnav-searchfield-input"

	return pagespec.Page{
		URL:    "https://www.apple.com/",
		Widths: []int{1600, 390},
		Wait:   2500,
		Probes: []pagespec.Probe{
			{Name: "nav", Select: "#globalnav", Props: userSelect},
			{Name: "list", Select: "#globalnav .globalnav-list", Props: userSelect},
			{Name: "logo", Select: "#globalnav .globalnav-link-apple", Props: userSelect},
			{Name: "link", Select: "#globalnav .globalnav-item-mac .globalnav-link", Props: userSelect},
			{Name: "link-text", Select: "#globalnav .globalnav-item-mac .globalnav-link-text", Props: userSelect},
			{Name: "bag", Select: "#globalnav .globalnav-link-bag", Props: userSelect},
			{Name: "menutrigger", Select: "#globalnav .globalnav-menutrigger-button", Props: userSelect, Widths: []int{390}},
			{Name: "flyout", Select: "#globalnav-submenu-link-mac", Props: userSelect},
			{Name: "page", Select: "main", Props: userSelect},
			{Name: "footer", Select: "#ac-globalfooter", Props: userSelect},
			{Name: "search.field", Click: "#globalnav-menubutton-link-search", Pointer: pagespec.At(200, 430), Select: field, Props: userSelect, Widths: []int{1600}},
			{Name: "search.typed", Type: []string{"m", "a"}, Typed: pagespec.For(1500), Select: field, Props: userSelect, Matches: []string{":placeholder-shown"}, Widths: []int{1600}},
			{Name: "search.field-phone", Click: "#globalnav-menubutton-link-search", Pointer: pagespec.At(200, 850), Select: field, Props: userSelect, Widths: []int{390}},
		},
	}
}
