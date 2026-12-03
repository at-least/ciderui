package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// @external: The store's sign-in, Apple Account's widget in its iframe (idmsa.apple.com):
// the title, a text field and its floating label at rest (the page focuses
// the field on load: blurred first) and focused, the checkbox (its parts,
// checked and focused on a copy the probe adds), the continue button, a link.
func signin() pagespec.Page {
	frame := "idmsa.apple.com"
	CHECKED := "<div class=\"form-checkbox\"><input type=\"checkbox\" id=\"cui-checked\" class=\"form-checkbox-input\" checked><label for=\"cui-checked\" class=\"form-label\"><span class=\"form-checkbox-indicator\" aria-hidden=\"true\"></span>Remember me</label></div>"
	return pagespec.Page{
		URL:  "https://secure.store.apple.com/shop/account/home",
		Wait: 5000,
		Probes: []pagespec.Probe{
			{Name: "title", Frame: frame, Select: ".si-container-title", Props: typeProps},
			{Name: "field", Frame: frame, Select: ".form-textbox", Props: slices.Concat(boxProps, []string{"width", "height", "position"}), Box: true},
			{Name: "field.input", Frame: frame, Blur: true, Select: "#account_name_text_field", Props: slices.Concat(typeProps, boxProps, []string{"height"}, focusProps, motionProps), Box: true, States: []string{"focus", "focus-visible", "hover"}},
			{Name: "field.label", Frame: frame, Blur: true, Select: "#apple_id_field_label", StateOn: "#account_name_text_field", Props: slices.Concat(typeProps, []string{"position", "top", "left", "transform", "transform-origin"}, motionProps), States: []string{"focus"}},
			{Name: "checkbox", Frame: frame, Select: ".form-checkbox-indicator", Props: slices.Concat(boxProps, []string{"width", "height", "position", "top", "left", "display"}, motionProps), Box: true},
			{Name: "checkbox.label", Frame: frame, Select: "#remember-me-label", Props: slices.Concat(typeProps, []string{"padding-top", "padding-left", "position", "display"})},
			{Name: "checkbox.box", Frame: frame, Select: ".form-checkbox", Props: []string{"position", "margin-bottom"}, Box: true},
			{Name: "checkbox.input", Frame: frame, Select: "#remember-me", Props: []string{"position", "top", "left", "width", "height", "opacity", "margin-top", "margin-left"}},
			// @external: checked, and focused from the keyboard: apple.com's classes on a copy the
			// probe adds beside the widget's own (which is not checked until clicked)
			{Name: "checkbox.checked", Frame: frame, Inject: CHECKED, Into: ":has(> .form-checkbox)", Select: ".form-checkbox-indicator", StateOn: "#cui-checked", Props: slices.Concat(boxProps, []string{"color"}, focusProps), States: []string{"focus-visible", "hover"}},
			{Name: "checkbox.check", Frame: frame, Inject: CHECKED, Into: ":has(> .form-checkbox)", Select: ".form-checkbox-indicator", Pseudo: "::after", Props: []string{"content", "font-family", "font-size", "line-height", "position", "top", "left", "width", "height", "color"}},
			{Name: "checkbox.unchecked-focus", Frame: frame, Select: ".form-checkbox-indicator", StateOn: "#remember-me", Props: focusProps, States: []string{"focus-visible"}},
			{Name: "continue", Frame: frame, Blur: true, Select: "#sign-in", Props: slices.Concat(typeProps, boxProps, []string{"width", "height", "opacity"}, focusProps), Box: true, States: []string{"hover", "focus-visible"}},
			{Name: "link", Frame: frame, Select: "#iforgot-link", Props: slices.Concat(typeProps, linkProps), States: []string{"hover"}},
		},
	}
}
