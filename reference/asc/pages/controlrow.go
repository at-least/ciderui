package pages

import "github.com/at-least/ciderui/internal/signedinspec"

// Read off the root as the page computes it: tokens.go names no ControlRow.
var controlrow = func() signedinspec.Spec {
	var props []string
	for _, s := range []string{"sm", "md", "lg", "xl"} {
		props = append(props,
			"--tb-component-ControlRow-anatomy-Button-variant-controlSize-"+s+"-marginRight",
			"--tb-component-ControlRow-anatomy-Button-variant-controlSize-"+s+"-plainBackedMarginRight",
			"--tb-component-ControlRow-anatomy-Section-variant-controlSize-"+s+"-marginRight",
		)
	}
	return signedinspec.Spec{
		Path:   "/apps/<app>/analytics/overview",
		Width:  1920,
		Probes: []signedinspec.Probe{{Name: "root", Select: "html", Props: props}},
	}
}()
