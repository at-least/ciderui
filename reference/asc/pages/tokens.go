package pages

import "github.com/at-least/ciderui/internal/signedinspec"

// The toolkit loads on an app's analytics pages alone. The dark side of a console color is its light role's
// step of the dark palette, so the light palette names the step and the dark one gives the value. Radio and
// Alert are read for the choice and the toast, which decision 36 removed.
var tokens = func() signedinspec.Spec {
	prefixes := []string{
		"--tb-meta-",
		"--tb-typography-", "--tb-fontSize-", "--tb-fontWeight-", "--tb-fontFamily-", "--tb-lineHeights-",
		"--tb-space-", "--tb-size-", "--tb-radius-", "--tb-border-", "--tb-boxShadow-", "--tb-timingFunctions-", "--tb-breakpoint-",
		"--tb-color-role-", "--tb-color-palette-", "--tb-color-system-", "--tb-color-effect-", "--tb-color-v2-", "--tb-color-black", "--tb-color-white", "--tb-color-transparent",
	}
	for _, c := range []string{
		"Sidebar", "DisplayList", "Content", "Table", "Badge", "Banner", "Tabs", "EmptyState", "Popover", "Modal", "Button", "InfoSystemButton",
		"TextInput", "Select", "TextArea", "FileUpload", "Checkbox", "Toggle", "Label", "HelpText", "InputError", "FormField",
		"Chip", "DL", "Progress", "Text", "Link", "Radio", "Alert",
	} {
		prefixes = append(prefixes, "--tb-component-"+c+"-")
	}
	return signedinspec.Spec{
		Path:  "/apps/<app>/analytics/overview",
		Width: 1920,
		Tokens: &signedinspec.Tokens{
			Prefixes: prefixes,
			Exclude: []string{
				"^--tb-component-DisplayList-.*-(grouped|groupedGray|plain)-",
				"^--tb-component-Tabs-.*-(elevatedPlain|filledPlain|tintedPlain|grayPlain)-",
			},
		},
	}
}()
