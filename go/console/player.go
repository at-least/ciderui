package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

// ConsolePlayerIntro is what the player shows over its picture before it
// first plays, in place of its controls: the title, a line of detail and a
// sentence, a button that plays and a smaller one that starts over. The page's
// script labels the buttons (a saved position: "Resume from 3:12", and the
// smaller one shown) and drops the player's data-intro as it plays, the
// layer fading out.
type ConsolePlayerIntro struct {
	Title string
	// Detail: the length ("8 min 33 s").
	Detail string
	// Body: a sentence of what it is about.
	Body       string
	StartLabel string
	// RestartLabel is the smaller button's words, hidden until the page's
	// script shows it.
	RestartLabel string
}

// ConsolePlayerEnd is what the player shows over its last picture once it
// has played to the end, in place of its controls: a title, the page's own
// next step under it, and a smaller button that plays it again. The page's
// script sets the player's data-end as the video ends and drops it as it
// plays again, the layer fading in and out. The next step's element,
// cui-console-player-end-body, is written empty: the page's script fills it
// (its words, buttons and links, one under another) as the video ends, and
// an empty one keeps no room.
type ConsolePlayerEnd struct {
	Title       string
	ReplayLabel string
}

// ConsolePlayer is a video's controls over it, tv.apple.com's player's,
// written at rest: paused, the controls shown, not muted, the volume full,
// nothing played, no cue or heading, not full screen, not ended. The page's
// script plays the video and keeps the markup current: data-state="playing"
// (and the centre button's aria-label), data-controls="hidden" (while playing
// and the pointer is still), data-muted (the mute button's glyph),
// data-full-screen (while it fills the screen: the bar's FullScreenControls
// show and the full-screen button shows its exit glyph), data-end (the End
// layer), each range's value, max and --cui-console-player-value, the times,
// the cue and its lang, the heading (the shot on screen, at the header's
// start). It finds each control by its data-control
// (TestPlayerMarksEachControl holds the names). The scrubber's preview stays
// hidden until the page fills its picture and line and shows it over the
// time under the pointer.
type ConsolePlayer struct {
	// Video is the picture, the player's first child: the page's <video>
	// (its source and tracks; no controls attribute), or an element the
	// page draws its stills in, which the player sizes as it would a video.
	Video             g.Node
	PlayAriaLabel     string
	VolumeAriaLabel   string
	MuteAriaLabel     string
	ScrubberAriaLabel string
	// SubtitlesMenu is the popover the subtitles button opens, its columns
	// such as the voices and the subtitles side by side, written
	// inside the player, so the controls stay while the focus is in it, its
	// AriaLabel the button's; nil writes no subtitles button.
	SubtitlesMenu       *ConsoleChoiceMenu
	FullScreenAriaLabel string
	// FullScreenControls are the page's own controls the bar shows before
	// its buttons while the player fills the screen (data-full-screen), and
	// hides otherwise.
	FullScreenControls g.Node
	// Intro: the layer before it first plays (data-intro).
	Intro *ConsolePlayerIntro
	// End: the layer once it has played to the end (data-end, the page's
	// script's to set).
	End *ConsolePlayerEnd
	// Popovers are the page's own (cui-console-popover, a field its
	// FullScreenControls open), written inside the player after its menus,
	// so they open over it in full screen and are placed as its menus are.
	Popovers g.Node
}

func (p ConsolePlayer) Render(w io.Writer) error {
	if p.Video == nil {
		panic("console.ConsolePlayer needs a Video")
	}
	need.Field("console.ConsolePlayer", "a PlayAriaLabel", p.PlayAriaLabel)
	need.Field("console.ConsolePlayer", "a VolumeAriaLabel", p.VolumeAriaLabel)
	need.Field("console.ConsolePlayer", "a MuteAriaLabel", p.MuteAriaLabel)
	need.Field("console.ConsolePlayer", "a ScrubberAriaLabel", p.ScrubberAriaLabel)
	need.Field("console.ConsolePlayer", "a FullScreenAriaLabel", p.FullScreenAriaLabel)
	var subtitlesMenu g.Node
	if p.SubtitlesMenu != nil {
		need.Field("console.ConsolePlayer.SubtitlesMenu", "an AriaLabel", p.SubtitlesMenu.AriaLabel)
		subtitlesMenu = p.SubtitlesMenu.node()
	}
	if p.Intro != nil {
		need.Field("console.ConsolePlayer.Intro", "a Title", p.Intro.Title)
		need.Field("console.ConsolePlayer.Intro", "a StartLabel", p.Intro.StartLabel)
		need.Field("console.ConsolePlayer.Intro", "a RestartLabel", p.Intro.RestartLabel)
	}
	if p.End != nil {
		need.Field("console.ConsolePlayer.End", "a Title", p.End.Title)
		need.Field("console.ConsolePlayer.End", "a ReplayLabel", p.End.ReplayLabel)
	}
	button := func(control, ariaLabel string, glyph g.Node, attrs ...g.Node) g.Node {
		return h.Button(h.Class("cui-console-player-btn"), h.Type("button"), h.Data("control", control), h.Aria("label", ariaLabel), g.Group(attrs), glyph)
	}
	return h.Div(h.Class("cui-console-player"), g.If(p.Intro != nil, g.Attr("data-intro")),
		p.Video,
		h.Div(h.Class("cui-console-player-overlay"),
			h.Div(h.Class("cui-console-player-header"),
				h.P(h.Class("cui-console-player-heading"), h.Data("control", "heading")),
				// @invariant: the range opens beside its button while the pointer is over either
				h.Div(h.Class("cui-console-player-volume"),
					rangeInput(playerRange{control: "volume", max: "100", ariaLabel: p.VolumeAriaLabel, valueText: "", percent: "100%"}),
					button("mute", p.MuteAriaLabel, g.Group{lucide.Volume2.Class("cui-console-player-glyph-volume"), lucide.VolumeX.Class("cui-console-player-glyph-muted")}),
				),
			),
			h.Button(h.Class("cui-console-player-play"), h.Type("button"), h.Data("control", "play"), h.Aria("label", p.PlayAriaLabel),
				lucide.Play.Class("cui-console-player-glyph-play"), lucide.Pause.Class("cui-console-player-glyph-pause")),
			h.Div(h.Class("cui-console-player-subtitles"),
				h.P(h.Span(h.Class("cui-console-player-cue"))),
			),
			h.Div(h.Class("cui-console-player-footer"),
				h.Div(h.Class("cui-console-player-buttons"),
					g.If(p.FullScreenControls != nil, h.Div(h.Class("cui-console-player-full-screen-controls"), p.FullScreenControls)),
					g.Iff(p.SubtitlesMenu != nil, func() g.Node {
						return button("subtitles", p.SubtitlesMenu.AriaLabel, lucide.Captions, h.PopoverTarget(ConsoleSubtitlesMenuID))
					}),
					button("full-screen", p.FullScreenAriaLabel, g.Group{lucide.Maximize2.Class("cui-console-player-glyph-full-screen"), lucide.Minimize2.Class("cui-console-player-glyph-exit-full-screen")}),
				),
				h.Div(h.Class("cui-console-player-progress"),
					rangeInput(playerRange{control: "scrubber", max: "0", ariaLabel: p.ScrubberAriaLabel, valueText: "0:00", percent: "0%"}),
					// @invariant: the range's aria-valuetext says the time: the preview is for the eye
					h.Div(h.Class("cui-console-player-preview"), h.Data("control", "preview"), h.Aria("hidden", "true"), g.Attr("hidden"),
						h.Img(h.Class("cui-console-player-preview-picture"), h.Alt("")),
						h.P(h.Class("cui-console-player-preview-label")),
					),
					h.Time(h.Class("cui-console-player-time"), h.Data("control", "elapsed"), g.Text("0:00")),
					h.Time(h.Class("cui-console-player-time"), h.Data("control", "remaining"), g.Text("-0:00")),
				),
			),
		),
		g.Iff(p.Intro != nil, func() g.Node { return intro(*p.Intro) }),
		g.Iff(p.End != nil, func() g.Node {
			return h.Div(h.Class("cui-console-player-end"),
				h.P(h.Class("cui-console-player-end-title"), g.Text(p.End.Title)),
				h.Div(h.Class("cui-console-player-end-body")),
				h.Button(h.Class("cui-console-player-text-btn"), h.Type("button"), h.Data("control", "replay"), g.Text(p.End.ReplayLabel)),
			)
		}),
		subtitlesMenu,
		p.Popovers,
	).Render(w)
}

func intro(layer ConsolePlayerIntro) g.Node {
	return h.Div(h.Class("cui-console-player-intro"),
		h.P(h.Class("cui-console-player-intro-title"), g.Text(layer.Title)),
		optionalText(h.P, "cui-console-player-intro-detail", layer.Detail),
		optionalText(h.P, "cui-console-player-intro-body", layer.Body),
		h.Div(h.Class("cui-console-player-intro-actions"),
			h.Button(h.Class("cui-console-player-intro-play"), h.Type("button"), h.Data("control", "start"), lucide.Play, h.Span(g.Text(layer.StartLabel))),
			h.Button(h.Class("cui-console-player-text-btn"), h.Type("button"), h.Data("control", "restart"), g.Attr("hidden"), g.Text(layer.RestartLabel)),
		),
	)
}

type playerRange struct {
	control   string
	max       string
	ariaLabel string
	valueText string
	percent   string
}

// @invariant: at rest each range is at its max: the volume full, the scrubber 0 of 0
func rangeInput(input playerRange) g.Node {
	return h.Input(h.Class("cui-console-player-range"), h.Type("range"), h.Data("control", input.control), h.Min("0"), h.Max(input.max), h.Value(input.max),
		h.Aria("label", input.ariaLabel), attr.Optional("aria-valuetext", input.valueText),
		h.Style("--cui-console-player-value: "+input.percent))
}
