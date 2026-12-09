package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// The page is read with its locale banner above the nav (135px), which the opened menu covers.
func flyoutPhone() pagespec.Page {
	fly := "#globalnav-submenu-link-mac"
	elevated := fly + " .globalnav-submenu-group-elevated"
	group := fly + " .globalnav-submenu-group:nth-child(2)"
	row := "#globalnav .globalnav-link-mac"
	back := "#globalnav .globalnav-menuback"
	space := []string{"padding-top", "padding-right", "padding-bottom", "padding-left", "margin-top", "margin-right", "margin-bottom", "margin-left"}
	shown := []string{"opacity", "visibility", "transform"}

	return pagespec.Page{
		URL:    "https://www.apple.com/",
		Widths: []int{390},
		Wait:   2500,
		Probes: []pagespec.Probe{
			{Name: "menu", Click: "#globalnav .globalnav-menutrigger-button", Select: "#globalnav .globalnav-content", Props: []string{"background-color", "height"}, Box: true},
			{Name: "row.chevron", Hover: row, Hovered: pagespec.For(900), Animations: "#globalnav .globalnav-item-mac", Select: row + " .globalnav-link-chevron", Props: slices.Concat([]string{"display", "width", "height"}, space, []string{"color"}, shown, animationProps, motionProps), Keyframes: true, Box: true, Position: true},
			{Name: "row.chevron-image", Select: row + " .globalnav-link-chevron svg", Props: []string{"width", "height", "transform"}, Box: true, Position: true},
			{Name: "row.text", Select: row + " .globalnav-link-text", Props: slices.Concat([]string{"color"}, shown), Box: true, Position: true},
			{Name: "row.other-chevron", Select: "#globalnav .globalnav-link-ipad .globalnav-link-chevron", Props: slices.Concat(shown, animationProps), Keyframes: true},
			{Name: "flyout", Click: row, Animations: "#globalnav", Select: fly, Props: slices.Concat([]string{"position", "top", "left", "height", "background-color", "overflow-y", "z-index"}, shown, animationProps), Keyframes: true, Box: true, Position: true},
			{Name: "flyout.scroll", Select: fly + " .globalnav-flyout-scroll-container", Props: slices.Concat([]string{"height", "overflow-y"}, space), Box: true, Position: true},
			{Name: "flyout.content", Select: fly + " .globalnav-flyout-content", Props: slices.Concat(space, []string{"display", "flex-direction"}), Box: true, Position: true},
			{Name: "content", Select: "#globalnav .globalnav-content", Props: []string{"background-color", "overflow-y", "height"}, Box: true},
			{Name: "group.elevated", Select: elevated, Props: slices.Concat(space, []string{"max-width"}), Box: true, Position: true},
			{Name: "group", Select: group, Props: slices.Concat(space, []string{"max-width"}), Box: true, Position: true},
			{Name: "header.elevated", Select: elevated + " .globalnav-submenu-header", Props: []string{"display"}},
			{Name: "header", Select: group + " .globalnav-submenu-header", Props: slices.Concat(typeProps, space, shown), Box: true, Position: true},
			{Name: "item.elevated", Select: elevated + " .globalnav-submenu-list-item-elevated", Props: slices.Concat(typeProps, space, shown, []string{"transition-delay"}), Box: true, Position: true},
			{Name: "item.elevated2", Select: elevated + " .globalnav-submenu-list-item-elevated:nth-child(2)", Props: space, Box: true, Position: true},
			{Name: "item.after", Select: elevated + " .globalnav-submenu-list-item", Props: slices.Concat(typeProps, space), Box: true, Position: true},
			{Name: "item", Select: group + " .globalnav-submenu-list-item", Props: slices.Concat(typeProps, space), Box: true, Position: true},
			{Name: "item2", Select: group + " .globalnav-submenu-list-item:nth-child(2)", Props: space, Box: true, Position: true},
			{Name: "link.elevated", Select: elevated + " .globalnav-submenu-list-item-elevated .globalnav-submenu-link", Props: slices.Concat(typeProps, space, []string{"display", "max-width"}, focusProps, motionProps), Box: true, Position: true, States: []string{"hover", "focus-visible"}},
			{Name: "link", Select: group + " .globalnav-submenu-link", Props: slices.Concat(typeProps, space, []string{"display", "max-width"}, motionProps), Box: true, Position: true, States: []string{"hover"}},
			{Name: "back", Select: back, Props: slices.Concat([]string{"position", "top", "left", "right", "width", "height", "z-index"}, shown, []string{"transition-delay"}, motionProps), Box: true, Position: true},
			{Name: "back.button", Select: back + "-button", Props: slices.Concat([]string{"width", "height"}, space, []string{"color", "opacity", "background-color", "cursor"}, focusProps, motionProps), Box: true, Position: true, States: []string{"hover", "focus-visible"}},
			{Name: "back.image", Select: back + "-button svg", Props: []string{"width", "height", "transform"}, Box: true, Position: true},
			{Name: "close", Select: "#globalnav .globalnav-menutrigger-button", Props: []string{"color", "opacity"}, Box: true, Position: true},
			{Name: "row.away", Select: row + " .globalnav-link-text", Props: shown, Box: true, Position: true},
			{Name: "back.clicked", Click: back + "-button", Animations: "#globalnav", Select: fly, Props: slices.Concat(shown, animationProps), Box: true, Position: true},
			{Name: "back.row", Select: row + " .globalnav-link-text", Props: shown, Box: true, Position: true},
			{Name: "back.gone", Select: back, Props: shown},
			// an element naming the slides' keyframes, so the rules of the page's stylesheet are read
			{Name: "keyframes", Inject: "<div style=\"animation-name: globalnav-flyout-slide-forward-previous, globalnav-flyout-slide-forward-next, globalnav-flyout-slide-back-previous, globalnav-flyout-slide-back-next\"></div>", Into: "#globalnav", Props: []string{"animation-name"}, Keyframes: true},
		},
	}
}
