package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// The pointer reaches a link in steps (`hover`): apple.com's script opens its flyout 120ms on. It then moves
// into the flyout's room at the window's right edge, where it hovers nothing. To 833px the links are the
// menu's (flyout-phone). The page is read with its locale banner above the nav (70px), so a box's top is the
// nav's top plus its own.
func flyout() pagespec.Page {
	fly := "#globalnav-submenu-link-mac"
	elevated := fly + " .globalnav-submenu-group-elevated"
	group := fly + " .globalnav-submenu-group:nth-child(2)"
	last := fly + " .globalnav-submenu-group:nth-child(3)"
	trigger := "#globalnav-menubutton-link-mac"
	space := []string{"padding-top", "padding-right", "padding-bottom", "padding-left", "margin-top", "margin-right", "margin-bottom", "margin-left"}
	item := slices.Concat([]string{"opacity", "transform", "transition-delay"}, motionProps)
	size := []string{"flex-grow", "flex-shrink", "flex-basis", "max-width", "width"}
	motions := "#globalnav, #globalnav-curtain"
	room := pagespec.Point(func(w int) [2]float64 { return [2]float64{float64(w) - 10, 400} })

	return pagespec.Page{
		URL:    "https://www.apple.com/",
		Widths: []int{1600, 1200, 900, 834},
		Wait:   2500,
		Probes: []pagespec.Probe{
			{Name: "nav", Hover: "#globalnav .globalnav-link-mac", Pointer: room, Animations: motions, Select: "#globalnav", Props: slices.Concat([]string{"height", "position", "background-color"}, blurProps, []string{"z-index"}), Vars: []string{"--globalnav-background", "--globalnav-backdrop-filter"}, Box: true, Position: true},
			{Name: "nav.content", Select: "#globalnav .globalnav-content", Props: slices.Concat([]string{"position", "z-index", "background-color"}, blurProps), Box: true, Position: true},
			{Name: "link.open", Select: "#globalnav .globalnav-link-mac", Props: slices.Concat([]string{"color", "opacity"}, motionProps)},
			{Name: "link.other", Select: "#globalnav .globalnav-link-ipad", Props: []string{"color", "opacity"}},
			{Name: "link.search", Select: "#globalnav .globalnav-link-search", Props: []string{"color", "opacity"}},
			{Name: "flyout", Select: fly, Props: slices.Concat([]string{"position", "top", "left", "right", "height", "max-height"}, space, []string{"background-color"}, blurProps, []string{"color", "overflow-y", "z-index", "visibility"}, motionProps), Vars: []string{"--r-globalnav-flyout-height", "--r-globalnav-flyout-rate"}, Box: true, Position: true},
			{Name: "flyout.scroll", Select: fly + " .globalnav-flyout-scroll-container", Props: slices.Concat([]string{"height", "max-height", "overflow-y"}, space), Box: true, Position: true},
			{Name: "flyout.content", Select: fly + " .globalnav-flyout-content", Props: slices.Concat([]string{"max-width"}, space, flexProps, []string{"box-sizing"}), Box: true, Position: true},
			{Name: "group.elevated", Select: elevated, Props: slices.Concat(size, space, []string{"display"}), Box: true, Position: true},
			{Name: "group", Select: group, Props: slices.Concat(size, space, []string{"display"}), Box: true, Position: true},
			{Name: "group.last", Select: last, Props: slices.Concat(size, space), Box: true, Position: true},
			{Name: "header.elevated", Select: elevated + " .globalnav-submenu-header", Props: slices.Concat(typeProps, space, []string{"display"}, item), Box: true, Position: true},
			{Name: "header", Select: group + " .globalnav-submenu-header", Props: slices.Concat(typeProps, space, item), Box: true, Position: true},
			{Name: "header.last", Select: last + " .globalnav-submenu-header", Props: item},
			{Name: "list", Select: group + " .globalnav-submenu-list", Props: slices.Concat(space, []string{"list-style-type", "display"}), Box: true, Position: true},
			{Name: "item.elevated", Select: elevated + " .globalnav-submenu-list-item-elevated", Props: slices.Concat(typeProps, space, []string{"display"}, item), Box: true, Position: true},
			{Name: "item.elevated2", Select: elevated + " .globalnav-submenu-list-item-elevated:nth-child(2)", Props: slices.Concat(space, item), Box: true, Position: true},
			{Name: "item.after", Select: elevated + " .globalnav-submenu-list-item", Props: slices.Concat(typeProps, space, item), Box: true, Position: true},
			{Name: "item.after2", Select: elevated + " .globalnav-submenu-list-item ~ .globalnav-submenu-list-item", Props: slices.Concat(space, item), Box: true, Position: true},
			{Name: "item", Select: group + " .globalnav-submenu-list-item", Props: slices.Concat(typeProps, space, item), Box: true, Position: true},
			{Name: "item2", Select: group + " .globalnav-submenu-list-item:nth-child(2)", Props: slices.Concat(space, item), Box: true, Position: true},
			{Name: "item.last", Select: last + " .globalnav-submenu-list-item", Props: item},
			{Name: "link.elevated", Select: elevated + " .globalnav-submenu-list-item-elevated .globalnav-submenu-link", Props: slices.Concat(typeProps, space, []string{"display", "text-decoration-line", "background-color", "border-top-left-radius"}, focusProps, motionProps), Box: true, Position: true, States: []string{"hover", "focus-visible"}},
			{Name: "link.after", Select: elevated + " .globalnav-submenu-list-item .globalnav-submenu-link", Props: slices.Concat(typeProps, space, []string{"display"}, motionProps), Box: true, Position: true, States: []string{"hover"}},
			{Name: "link", Select: group + " .globalnav-submenu-link", Props: slices.Concat(typeProps, space, []string{"display", "text-decoration-line", "background-color"}, focusProps, motionProps), Box: true, Position: true, States: []string{"hover", "focus-visible"}},
			{Name: "curtain", Select: "#globalnav-curtain", Props: slices.Concat([]string{"position", "top", "z-index", "background-color"}, blurProps, []string{"opacity", "visibility", "pointer-events", "transition-delay"}, motionProps), Box: true, Position: true},
			{Name: "trigger", Select: trigger, Props: slices.Concat([]string{"position", "top", "left", "right", "width", "height"}, boxProps, []string{"color", "opacity", "cursor"}, flexProps, focusProps, motionProps), Box: true, Position: true, States: []string{"focus-visible", "hover"}},
			{Name: "trigger.icon", Select: trigger + " .globalnav-image-regular", StateOn: trigger, Props: slices.Concat([]string{"display", "width", "height"}, space, []string{"opacity", "color"}, motionProps), Box: true, Position: true, States: []string{"focus-visible", "hover"}},
			{Name: "trigger.compact", Select: trigger + " .globalnav-image-compact", Props: []string{"display"}},
			{Name: "trigger.group", Select: "#globalnav .globalnav-item-mac .globalnav-submenu-trigger-group", Props: slices.Concat([]string{"position", "display", "width", "height"}, space, []string{"list-style-type"}), Box: true, Position: true},
			{Name: "trigger.item", Select: "#globalnav .globalnav-item-mac .globalnav-submenu-trigger-item", Props: []string{"display", "position"}, Box: true, Position: true},
			{Name: "change", Hover: "#globalnav .globalnav-link-ipad", Pointer: room, Animations: motions, Select: "#globalnav-submenu-link-ipad", Props: slices.Concat([]string{"height", "background-color", "visibility"}, motionProps), Vars: []string{"--r-globalnav-flyout-height", "--r-globalnav-flyout-rate"}, Box: true},
			{Name: "change.previous", Select: fly, Props: []string{"height", "visibility"}, Box: true},
			{Name: "change.link", Select: "#globalnav .globalnav-link-mac", Props: []string{"color"}},
			{Name: "close", HoverAt: func(w int) [2]float64 { return [2]float64{float64(w) / 2, 890} }, Hovered: pagespec.For(1200), Animations: motions, Select: "#globalnav-submenu-link-ipad", Props: []string{"height", "visibility", "background-color"}, Box: true},
			{Name: "close.curtain", Select: "#globalnav-curtain", Props: []string{"opacity", "visibility"}},
			{Name: "close.nav", Select: "#globalnav", Props: slices.Concat([]string{"background-color"}, blurProps)},
		},
	}
}
