package console_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
)

func TestEachPartWritesThePagesClass(t *testing.T) {
	const page = example.PageClass
	example.PagesClass(t, ".", []example.ClassRow{
		{Root: "cui-console-btn", Node: console.ConsoleBtn{Href: "", Label: "x", Submit: false, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false, Attrs: nil, Class: page}},
	})
}

func TestEachPartWritesThePagesWords(t *testing.T) {
	intro := intro()
	intro.Intro = &console.ConsolePlayerIntro{Title: "The Feast", Detail: "2 min", Body: "A short one.", StartLabel: "Watch", RestartLabel: "From the Top"}
	end := end()
	end.End = &console.ConsolePlayerEnd{Title: "All Done", ReplayLabel: "Watch Again"}
	tip := validStrip()
	tip.Groups[0].Items[0].Tip = "Hello there."
	player := pausedPlayer()
	player.PlayAriaLabel, player.VolumeAriaLabel, player.MuteAriaLabel, player.ScrubberAriaLabel = "Go", "Loudness", "Silence", "Position"
	player.SubtitlesMenu.AriaLabel, player.FullScreenAriaLabel = "Captions", "Fill Screen"
	sidebar := console.ConsoleSidebar{AriaLabel: "Main", Home: "/home", Wordmark: "Muse", SkipLabel: "Jump to Main", OpenAriaLabel: "Show Menu", CloseAriaLabel: "Hide", Top: nil, Footer: nil, Current: "", Sections: []console.ConsoleMenuSection{
		{Title: "Stories", Items: []console.ConsoleMenuItem{{Href: "/feast", Label: "The Feast", Icon: lucide.Icon{}, Children: nil}}},
	}}
	for _, item := range []struct {
		part  string
		node  g.Node
		words []string
	}{
		{"ConsoleArtwork", console.ConsoleArtwork{Src: "/cover.png", Label: "The cover"}, []string{`src="/cover.png" alt="The cover"`}},
		{"ConsoleArtwork", console.ConsoleArtwork{Src: "", Label: "No Picture Yet"}, []string{">No Picture Yet<"}},
		{
			"ConsoleChart",
			console.ConsoleChart{AriaLabel: "Events: 9", Scale: &console.ConsoleChartScale{Peak: "peak 9", Half: "4.5"}, Empty: "Nothing yet", Axis: console.ConsoleChartAxis{Start: "Nov 1", End: "Nov 7"}, Children: nil},
			[]string{`aria-label="Events: 9"`, ">peak 9<", ">4.5<", ">Nothing yet<", ">Nov 1<", ">Nov 7<"},
		},
		{"ConsoleField", console.ConsoleField{ID: "name", Label: "Name", Error: "Too short.", Control: input()}, []string{">Name<", ">Too short.<"}},
		{"ConsolePlayer", player, []string{
			`data-control="play" aria-label="Go"`, `data-control="volume" min="0" max="100" value="100" aria-label="Loudness"`, `data-control="mute" aria-label="Silence"`,
			`data-control="scrubber" min="0" max="0" value="0" aria-label="Position"`, `data-control="subtitles" aria-label="Captions"`, `data-control="full-screen" aria-label="Fill Screen"`,
		}},
		{"ConsolePlayButton", console.ConsolePlayButton{Attrs: nil, AriaLabel: "Listen", Label: "", PlayingLabel: ""}, []string{`aria-label="Listen"`}},
		{"ConsolePlayButton", console.ConsolePlayButton{Attrs: nil, AriaLabel: "", Label: "Hear It", PlayingLabel: "Halt"}, []string{">Hear It<", ">Halt<"}},
		{
			"ConsoleContent",
			console.ConsoleContent{Sidebar: &sidebar, Back: &console.ConsoleContentBack{Href: "/up", Label: "Up"}, Title: "Takes", Detail: "Every take.", Actions: nil, Children: nil},
			[]string{`aria-label="Show Menu"`, `href="/up"`, ">Up<", ">Takes<", ">Every take.<"},
		},
		{"ConsolePlayerIntro", intro, []string{">The Feast<", ">2 min<", ">A short one.<", ">Watch<", ">From the Top<"}},
		{"ConsolePlayerEnd", end, []string{">All Done<", ">Watch Again<"}},
		{"ConsoleSidebar", sidebar, []string{`aria-label="Main"`, `href="/home"`, ">Muse<", ">Jump to Main<", `aria-label="Hide"`, ">Stories<", `href="/feast"`, ">The Feast<"}},
		{"ConsoleStatus", console.ConsoleStatus{Label: "Down", Detail: "500 · 2 s"}, []string{">Down<", ">500 · 2 s<"}},
		{"ConsoleStrip", tip, []string{">Hello there.<"}},
		{"ConsoleSegmentedControl", console.ConsoleSegmentedControl{AriaLabel: "Show", Name: "show", Segments: segmentedControl().Segments, Value: "picture"}, []string{`role="group" aria-label="Show"`, `name="show"`}},
		{"ConsoleViewer", console.ConsoleViewer{AriaLabel: "Artwork", CloseAriaLabel: "Shut", Src: "", Label: "", Children: nil}, []string{`aria-label="Artwork"`, `aria-label="Shut"`}},
	} {
		got := example.Render(item.node)
		for _, word := range item.words {
			if !strings.Contains(got, word) {
				t.Errorf("%s rendered %s, want %s", item.part, got, word)
			}
		}
	}
}

func TestEachPartWritesThePagesAttrs(t *testing.T) {
	hook := g.Attr("data-hook", "on")
	for _, item := range []struct {
		part string
		node g.Node
	}{
		{"ConsoleDisclosure", console.ConsoleDisclosure{Summary: "x", Attrs: hook, Children: nil}},
		{"ConsoleEmpty", console.ConsoleEmpty{Size: console.ConsoleEmptySizeSmall, Title: "x", Body: "", Attrs: hook}},
		{"ConsolePlayButton", console.ConsolePlayButton{AriaLabel: "x", Label: "", PlayingLabel: "", Attrs: hook}},
		{"ConsoleSection", console.ConsoleSection{Title: "x", Detail: "", Attrs: hook, Children: nil}},
	} {
		got := example.Render(item.node)
		root, _, _ := strings.Cut(got, ">")
		if !strings.Contains(root, ` data-hook="on"`) {
			t.Errorf("%s rendered %s, want data-hook=\"on\" on its root", item.part, got)
		}
	}
}
