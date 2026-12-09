package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// At 1600px alone: a resize closes the menu.
func tvPlayerMenu() pagespec.Page {
	menu := "amp-contextual-menu .contextual-menu--subtitles"
	item := slices.Concat(typeProps, boxProps, flexProps, []string{"height", "cursor"})
	return pagespec.Page{
		URL:     tvPlayerURL,
		Browser: "chrome",
		Wait:    2000,
		Widths:  []int{1600},
		Probes: append(tvPlayerOpen(), []pagespec.Probe{
			{Name: "paused", Click: "button.playback-play__pause", AfterClick: pagespec.For(1500), Pointer: pagespec.At(800, 200), Select: "button.playback-play__play", Props: []string{"opacity"}},
			{Name: "menu", Click: "button[aria-label=\"Subtitles\"]", AfterClick: pagespec.For(1000), Pointer: pagespec.At(800, 200), Select: menu, Props: slices.Concat(boxProps, blurProps, []string{"overflow-x", "overflow-y", "width", "z-index"}), Box: true, Position: true},
			{Name: "menu.before", Select: menu, Pseudo: "::before", Props: slices.Concat(boxProps, blurProps, []string{"content", "position", "inset"})},
			{Name: "menu.overlay", Select: "amp-contextual-menu .contextual-menu__overlay", Props: slices.Concat(boxProps, blurProps, []string{"position"}), Box: true},
			{Name: "menu.list", Select: menu + " .contextual-menu__list", Props: slices.Concat(boxProps, blurProps, []string{"list-style-type"}), Box: true},
			{Name: "group", Select: menu + " .contextual-menu__group", Props: boxProps, Box: true},
			{Name: "group.next", Select: menu + " .contextual-menu__group + .contextual-menu__group", Props: boxProps, Box: true},
			{Name: "group.title", Select: menu + " .contextual-menu__group-title", Props: slices.Concat(typeProps, boxProps, []string{"text-transform"}), Box: true},
			{Name: "item", Select: menu + " .contextual-menu-item button[title=\"On\"]", Props: item, Box: true, States: []string{"hover", "focus-visible", "active"}},
			{Name: "item.row", Select: menu + " .contextual-menu-item:has(button[title=\"On\"])", Props: boxProps, Box: true, States: []string{"hover"}},
			{Name: "item.text", Select: menu + " button[title=\"On\"] .contextual-menu-item__option-text", Props: typeProps, Box: true, Position: true},
			{Name: "chosen", Select: menu + " .contextual-menu-item button[title=\"Off\"]", Props: item, Box: true},
			{Name: "chosen.check", Select: menu + " button[title=\"Off\"] .contextual-menu-item__icon-container", Props: []string{"color", "width", "height"}, Box: true, Position: true},
			{Name: "sub", Select: menu + " .contextual-menu-item--use-html-select label", Props: item, Box: true},
			{Name: "sub.subtext", Select: menu + " .contextual-menu-item__subtext", Props: typeProps, Box: true},
			{Name: "sub.chevron", Select: menu + " .contextual-menu-item--use-html-select .contextual-menu-item__icon-container", Props: []string{"color", "width", "height"}, Box: true, Position: true},
		}...),
	}
}
