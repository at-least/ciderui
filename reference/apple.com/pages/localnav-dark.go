package pages

import "github.com/at-least/ciderui/internal/pagespec"

func localnavDark() pagespec.Page {
	return pagespec.Page{URL: "https://www.apple.com/macbook-pro/", Widths: []int{1600, 1200, 900, 834, 833, 390}, Probes: localnavProbes()}
}
