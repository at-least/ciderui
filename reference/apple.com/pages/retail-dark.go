package pages

import "github.com/at-least/ciderui/internal/pagespec"

func retailDark() pagespec.Page {
	return pagespec.Page{
		URL:         "https://www.apple.com/retail/",
		ColorScheme: "dark",
		Probes:      pick(retailProbes(), "field.input", "field.label", "field.error", "field.error-label", "field.error-message", "field.error-icon", "field.disabled", "field.disabled-label", "textarea", "textarea.label", "textarea.error", "dropdown.error", "dropdown.disabled"),
	}
}
