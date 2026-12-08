package pages

import (
	"strings"

	"github.com/at-least/ciderui/internal/pagespec"
)

func storeTw() pagespec.Page {
	var probes []pagespec.Probe
	for _, p := range store().Probes {
		if p.Name == "page.body" || strings.HasPrefix(p.Name, "type.t-") {
			probes = append(probes, p)
		}
	}
	return pagespec.Page{URL: "https://www.apple.com/tw/store", Probes: probes}
}
