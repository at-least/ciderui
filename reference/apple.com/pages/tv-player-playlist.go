package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

func tvPlayerPlaylist() pagespec.Page {
	item := "#playlist-tab-pane .shelf-grid__list-item:first-child"
	return pagespec.Page{
		URL:     tvPlayerURL,
		Browser: "chrome",
		Wait:    2000,
		Widths:  []int{1600, 1200},
		Probes: append(tvPlayerOpen(), []pagespec.Probe{
			{Name: "tab", Select: "#playlist-tab-trigger", Props: slices.Concat(typeProps, boxProps, []string{"height", "cursor"}, focusProps), Box: true, States: []string{"hover", "focus-visible"}},
			{Name: "paused", Click: "button.playback-play__pause", AfterClick: pagespec.For(1500), Pointer: pagespec.At(800, 200), Select: "button.playback-play__play", Props: []string{"opacity"}},
			{Name: "tab.chosen", Click: "#playlist-tab-trigger", AfterClick: pagespec.For(1500), Pointer: pagespec.At(800, 200), Select: "#playlist-tab-trigger", Props: slices.Concat(typeProps, boxProps, []string{"height", "cursor", "aria-selected"}), Box: true, Position: true, States: []string{"hover"}},
			{Name: "pane", Select: "#playlist-tab-pane", Props: slices.Concat(boxProps, motionProps, []string{"opacity"}), Box: true, Position: true},
			{Name: "row", Select: "#playlist-tab-pane .shelf-grid__list", Props: slices.Concat(flexProps, boxProps, []string{"grid-auto-flow", "grid-auto-columns", "grid-template-columns", "overflow-x", "scroll-snap-type", "scroll-padding-left", "padding-left", "padding-right"}), Box: true, Position: true},
			{Name: "item", Select: item, Props: slices.Concat(boxProps, []string{"padding-left", "padding-right", "scroll-snap-align"}), Box: true, Position: true},
			{Name: "lockup", Select: item + " .lockup", Props: slices.Concat(boxProps, []string{"overflow-x", "cursor", "aspect-ratio"}, focusProps, motionProps, []string{"transform"}), Vars: []string{"--lockup-aspect-ratio", "--lockup-border-radius"}, Box: true, Position: true, States: []string{"hover", "focus-visible"}},
			{Name: "lockup.after", Select: item + " .lockup", Pseudo: "::after", Props: slices.Concat(boxProps, []string{"content", "position", "inset", "opacity"})},
			{Name: "lockup.grid", Select: item + " .lockup .grid", Props: slices.Concat(boxProps, []string{"overflow-x"}), Box: true, Position: true},
			{Name: "artwork", Select: item + " .artwork", Props: slices.Concat(boxProps, []string{"overflow-x"}), Box: true},
			{Name: "title", Select: item + " .metadata .title", Props: slices.Concat(typeProps, []string{"padding-left", "padding-right"}), Box: true, Position: true},
			{Name: "line", Select: item + " .progress-and-attribution", Props: typeProps, Box: true, Position: true},
			{Name: "gradient", Select: item + " .legibility-gradient", Props: []string{"background-image", "opacity"}, Box: true, Position: true},
			{Name: "paddle", Select: "#playlist-tab-pane .shelf-grid-nav__arrow--right", Props: slices.Concat(boxProps, []string{"color", "opacity", "width", "height"}), Box: true, Position: true, States: []string{"hover"}},
		}...),
	}
}
