package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// The pointer still, its script hides the controls 4s on (`video-player-scrim--hidden`). At 1600px alone: a
// resize, and the time it takes, would move both.
func tvPlayerPlaying() pagespec.Page {
	shown := slices.Concat([]string{"opacity", "visibility", "pointer-events"}, motionProps)
	return pagespec.Page{
		URL:     tvPlayerURL,
		Browser: "chrome",
		Wait:    2000,
		Widths:  []int{1600},
		Probes: append(tvPlayerOpen(), []pagespec.Probe{
			{Name: "pause", Select: "button.playback-play__pause", Props: slices.Concat(shown, []string{"color", "width", "height"}), Box: true},
			{Name: "pause.icon", Select: "button.playback-play__pause amp-icon[slot=\"pause\"]", Props: []string{"color", "width", "height"}, Box: true},
			{Name: "play.hidden", Select: "button.playback-play__play", Props: shown},
			{Name: "hidden", Select: ".scrim__gradient", Props: shown, Box: true, HoverAt: pagespec.At(1599, 200), Hovered: pagespec.For(6000)},
			{Name: "hidden.scrim", Select: ".video-player-scrim", Props: slices.Concat(shown, []string{"cursor"}), Matches: []string{".video-player-scrim--hidden"}},
			{Name: "hidden.header", Select: ".scrim__header", Props: slices.Concat(shown, []string{"transform"})},
			{Name: "hidden.body", Select: ".scrim__body", Props: slices.Concat(shown, []string{"transform"})},
			{Name: "hidden.footer", Select: ".scrim__footer", Props: slices.Concat(shown, []string{"transform"})},
		}...),
	}
}
