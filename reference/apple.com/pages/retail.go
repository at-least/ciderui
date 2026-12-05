package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

type (
	retailField    struct{ id, labelClass, inputClass string }
	retailArea     struct{ class, box, label string }
	retailDropdown struct{ class, attrs string }
)

func retailProbes() []pagespec.Probe {
	field := func(f retailField) string {
		return `<div class="form-textbox"><input type="text" class="form-textbox-input` + f.inputClass + `" id="` + f.id + `" required value=""><label class="form-textbox-label` + f.labelClass + `" for="` + f.id + `">Email</label></div>`
	}
	// @external: a field in error, as the gift card's page marks an empty required one the
	// focus has left (giftcard:error*): its classes, its message and its icon
	errorMarkup := "<div class=\"form-textbox is-error\"><input type=\"text\" class=\"form-textbox-input\" id=\"cui-error\" aria-invalid=\"true\" value=\"\"><label class=\"form-textbox-label\" for=\"cui-error\">Email</label><div><div class=\"is-error\"><div class=\"form-message-wrapper\" id=\"cui-error-message\"><span class=\"form-message\">Please enter a valid email.</span></div></div></div></div>"
	disabledMarkup := "<div class=\"form-textbox\"><input type=\"text\" class=\"form-textbox-input\" id=\"cui-disabled\" disabled value=\"\"><label class=\"form-textbox-label\" for=\"cui-disabled\">Email</label></div>"
	// @external: the multi-line field, the feedback form's markup (feedback:textarea*: a
	// bordered box, its textarea in it, its label after it), with the store's
	// stylesheet here: at rest, focused and in error (the classes apple.com's
	// script sets: the box's focused, the label's eyebrow, the field's is-error)
	area := func(a retailArea) string {
		return `<div class="form-textbox` + a.class + `"><div class="form-textarea` + a.box + `"><textarea id="cui-area" aria-labelledby="cui-area-label"></textarea></div><span class="form-textbox-label` + a.label + `" id="cui-area-label">Comments</span></div>`
	}
	// @external: the store's dropdown (tradein:dropdown*), in error and disabled: the
	// trade-in's markup, nothing chosen, with the class apple.com's script sets
	// (is-error, as the feedback form's empty required dropdowns get it)
	dropdown := func(d retailDropdown) string {
		return `<div class="form-dropdown` + d.class + `"><label class="form-dropdown-label form-dropdown-label-placeholder" for="cui-dd">Choose your model</label><select id="cui-dd" class="form-dropdown-select form-dropdown-selectnone"` + d.attrs + `><option value="">Select</option></select><span class="form-dropdown-chevron" aria-hidden="true"></span></div>`
	}
	plainField := field(retailField{id: "cui-field", labelClass: "", inputClass: ""})
	floatedField := field(retailField{id: "cui-field", labelClass: " form-textbox-eyebrow-label", inputClass: " form-textbox-entered"})
	plainArea := area(retailArea{class: "", box: "", label: ""})
	focusedArea := area(retailArea{class: "", box: " focused", label: " form-textbox-eyebrow-label"})
	errorArea := area(retailArea{class: " is-error", box: "", label: ""})
	disabledArea := area(retailArea{class: "", box: " disabled", label: ""})
	errorDropdown := dropdown(retailDropdown{class: " is-error", attrs: ""})
	disabledDropdown := dropdown(retailDropdown{class: "", attrs: " disabled"})
	return []pagespec.Probe{
		{Name: "field.search", Select: "#store-search-input", Props: []string{"padding-top", "padding-right", "padding-bottom", "padding-left", "height"}, Box: true},
		{Name: "field", Inject: plainField, Into: "main", Props: []string{"position", "height"}, Box: true},
		{Name: "field.input", Inject: plainField, Into: "main", Select: "input", Props: slices.Concat(typeProps, boxProps, []string{"height", "box-sizing"}, focusProps, motionProps), Box: true, States: []string{"hover", "focus", "focus-visible", "focus+focus-visible"}},
		{Name: "field.label", Inject: plainField, Into: "main", Select: "label", Props: slices.Concat(typeProps, []string{"position", "top", "left", "transform", "pointer-events", "white-space"}, motionProps)},
		{Name: "field.label-floated", Inject: floatedField, Into: "main", Select: "label", Props: slices.Concat(typeProps, []string{"position", "top", "left"})},
		{Name: "field.error", Inject: errorMarkup, Into: "main", Select: "input", Props: []string{"color", "background-color", "border-top-color", "border-top-width"}},
		{Name: "field.error-label", Inject: errorMarkup, Into: "main", Select: "label", Props: []string{"color"}},
		{Name: "field.error-message", Inject: errorMarkup, Into: "main", Select: ".form-message", Props: typeProps},
		{Name: "field.error-icon", Inject: errorMarkup, Into: "main", Select: ".form-message-wrapper", Pseudo: "::before", Props: []string{"content", "font-family", "font-size", "line-height", "color", "padding-right", "display"}},
		{Name: "field.disabled", Inject: disabledMarkup, Into: "main", Select: "input", Props: []string{"color", "background-color", "border-top-color", "opacity", "cursor"}},
		{Name: "field.disabled-label", Inject: disabledMarkup, Into: "main", Select: "label", Props: []string{"color", "opacity"}},
		{Name: "textarea", Inject: plainArea, Into: "main", Select: ".form-textarea", Props: slices.Concat(typeProps, boxProps, []string{"height", "box-sizing", "display", "border-top-width", "border-top-style", "border-top-color", "border-top-left-radius", "outline-style"}, motionProps), Box: true},
		{Name: "textarea.input", Inject: plainArea, Into: "main", Select: "textarea", Props: slices.Concat(typeProps, boxProps, []string{"height", "min-height", "box-sizing", "resize", "outline-style", "border-top-width", "border-top-style"}), Box: true},
		{Name: "textarea.label", Inject: plainArea, Into: "main", Select: ".form-textbox-label", Props: slices.Concat(typeProps, []string{"position", "top", "left", "pointer-events", "white-space"}, motionProps)},
		{Name: "textarea.focused", Inject: focusedArea, Into: "main", Select: ".form-textarea", Props: slices.Concat(boxProps, []string{"height", "border-top-width", "border-top-color", "outline-style"}), Box: true},
		{Name: "textarea.label-floated", Inject: focusedArea, Into: "main", Select: ".form-textbox-label", Props: slices.Concat(typeProps, []string{"top", "left"})},
		{Name: "textarea.error", Inject: errorArea, Into: "main", Select: ".form-textarea", Props: []string{"color", "background-color", "border-top-color", "border-top-width"}},
		{Name: "textarea.error-label", Inject: errorArea, Into: "main", Select: ".form-textbox-label", Props: []string{"color"}},
		{Name: "textarea.disabled", Inject: disabledArea, Into: "main", Select: ".form-textarea", Props: []string{"color", "background-color", "border-top-color"}},
		{Name: "textarea.disabled-input", Inject: disabledArea, Into: "main", Select: "textarea", Props: []string{"color", "-webkit-text-fill-color"}},
		{Name: "dropdown.error", Inject: errorDropdown, Into: "main", Select: "select", Props: []string{"background-color", "border-top-color", "border-top-width", "cursor"}, States: []string{"focus"}},
		{Name: "dropdown.error-label", Inject: errorDropdown, Into: "main", Select: "label", Props: []string{"color"}},
		{Name: "dropdown.disabled", Inject: disabledDropdown, Into: "main", Select: "select", Props: []string{"color", "background-color", "border-top-color", "cursor", "opacity"}},
		{Name: "dropdown.disabled-label", Inject: disabledDropdown, Into: "main", Select: "label", Props: []string{"color"}},
		{Name: "dropdown.disabled-chevron", Inject: disabledDropdown, Into: "main", Select: ".form-dropdown-chevron", Props: []string{"opacity"}},
		{Name: "field.input-filled", Inject: floatedField, Into: "main", Select: "input", Props: slices.Concat(typeProps, boxProps)},
	}
}

// @external: The retail page, for apple.com's own text field (its form-textbox, the
// store's forms' field): the page's store search (with its icons) and a
// plain field the probe adds with apple.com's classes, at rest, hovered,
// focused; its label floated (the class apple.com's script sets on it as the
// field is focused or filled, on a copy the probe adds) and the field
// filled (form-textbox-entered).
func retail() pagespec.Page {
	return pagespec.Page{
		URL:    "https://www.apple.com/retail/",
		Probes: retailProbes(),
	}
}
